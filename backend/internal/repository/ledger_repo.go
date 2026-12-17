package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *financeRepository) GetLedgerSummary(
	ctx context.Context,
	filter domain.LedgerFilter,
	today string,
) (*domain.LedgerSummary, error) {
	client := clientFromContext(ctx, r.client)
	var summary domain.LedgerSummary
	err := scanSingleRow(
		ctx,
		client,
		`SELECT COALESCE(SUM(balance), 0),
		        COALESCE(SUM(paid_balance), 0),
		        COALESCE(SUM(bonus_balance), 0),
		        COALESCE(SUM(frozen_balance), 0),
		        COALESCE(SUM(frozen_paid_balance), 0),
		        COALESCE(SUM(frozen_bonus_balance), 0),
		        COUNT(*) FILTER (WHERE balance < 0),
		        COALESCE(SUM(CASE WHEN balance < 0 THEN -balance ELSE 0 END), 0)
		 FROM users
		 WHERE deleted_at IS NULL`,
		nil,
		&summary.TotalBalance,
		&summary.PaidBalance,
		&summary.BonusBalance,
		&summary.FrozenBalance,
		&summary.FrozenPaidBalance,
		&summary.FrozenBonusBalance,
		&summary.DebtUsers,
		&summary.DebtAmount,
	)
	if err != nil {
		return nil, err
	}

	usageWhere, usageArgs := buildLedgerRangeClause("created_at", filter.StartAt, filter.EndAt)
	err = scanSingleRow(
		ctx,
		client,
		`SELECT COALESCE(SUM(paid_cost), 0),
		        COALESCE(SUM(bonus_cost), 0),
		        COUNT(*)
		 FROM wallet_usage`+usageWhere,
		usageArgs,
		&summary.RangePaidCost,
		&summary.RangeBonusCost,
		&summary.RangeRequests,
	)
	if err != nil {
		return nil, err
	}

	err = scanSingleRow(
		ctx,
		client,
		`SELECT COALESCE(SUM(amount), 0), COUNT(DISTINCT user_id)
		 FROM daily_checkins
		 WHERE checkin_date = $1::date`,
		[]any{today},
		&summary.TodayCheckinAmount,
		&summary.TodayCheckinUsers,
	)
	if err != nil {
		return nil, err
	}

	creditArgs := make([]any, 0, 2)
	creditClauses := []string{"(paid_delta > 0 OR bonus_delta > 0)"}
	if filter.StartAt != nil {
		creditClauses = append(creditClauses, "created_at >= "+appendLedgerArg(&creditArgs, filter.StartAt.UTC()))
	}
	if filter.EndAt != nil {
		creditClauses = append(creditClauses, "created_at <= "+appendLedgerArg(&creditArgs, filter.EndAt.UTC()))
	}
	creditQuery := `SELECT operation,
	       COALESCE(SUM(GREATEST(paid_delta, 0)), 0),
	       COALESCE(SUM(GREATEST(bonus_delta, 0)), 0),
	       COUNT(*)
	 FROM wallet_ledger
	 WHERE ` + strings.Join(creditClauses, " AND ") + `
	 GROUP BY operation
	 ORDER BY SUM(GREATEST(paid_delta, 0) + GREATEST(bonus_delta, 0)) DESC, operation ASC`
	rows, err := client.QueryContext(ctx, creditQuery, creditArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	credits := make([]domain.LedgerCreditItem, 0)
	for rows.Next() {
		var item domain.LedgerCreditItem
		if scanErr := rows.Scan(&item.Operation, &item.PaidIn, &item.BonusIn, &item.Count); scanErr != nil {
			return nil, scanErr
		}
		credits = append(credits, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	summary.Credits = credits
	return &summary, nil
}

func (r *financeRepository) ListLedgerDailyUsage(
	ctx context.Context,
	filter domain.LedgerFilter,
	page, pageSize int,
) ([]domain.LedgerDailyUsage, int64, domain.LedgerCostSummary, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildLedgerUsageFilter(filter)
	tzPlaceholder := appendLedgerArg(&args, resolveLedgerTimezone(filter.Timezone))

	countQuery := `SELECT COUNT(*) FROM (
		SELECT 1
		FROM wallet_usage wu
		JOIN users u ON u.id = wu.user_id` + where + `
		GROUP BY wu.user_id, (wu.created_at AT TIME ZONE ` + tzPlaceholder + `)::date
	) AS daily`
	var total int64
	if err := scanSingleRow(ctx, client, countQuery, args, &total); err != nil {
		return nil, 0, domain.LedgerCostSummary{}, err
	}

	summaryArgs := append([]any{}, args...)
	summaryArgs = summaryArgs[:len(summaryArgs)-1]
	var summary domain.LedgerCostSummary
	summaryQuery := `SELECT COALESCE(SUM(wu.paid_cost), 0),
	        COALESCE(SUM(wu.bonus_cost), 0),
	        COUNT(*)
	 FROM wallet_usage wu
	 JOIN users u ON u.id = wu.user_id` + where
	if err := scanSingleRow(
		ctx,
		client,
		summaryQuery,
		summaryArgs,
		&summary.PaidCost,
		&summary.BonusCost,
		&summary.Requests,
	); err != nil {
		return nil, 0, domain.LedgerCostSummary{}, err
	}

	offset := int64(page-1) * int64(pageSize)
	listArgs := append([]any{}, args...)
	limitPlaceholder := appendLedgerArg(&listArgs, pageSize)
	offsetPlaceholder := appendLedgerArg(&listArgs, offset)
	listQuery := `SELECT wu.user_id,
	        COALESCE(u.email, ''),
	        COALESCE(u.username, ''),
	        to_char((wu.created_at AT TIME ZONE ` + tzPlaceholder + `)::date, 'YYYY-MM-DD'),
	        COALESCE(SUM(wu.paid_cost), 0),
	        COALESCE(SUM(wu.bonus_cost), 0),
	        COUNT(*)
	 FROM wallet_usage wu
	 JOIN users u ON u.id = wu.user_id` + where + `
	 GROUP BY wu.user_id, u.email, u.username, (wu.created_at AT TIME ZONE ` + tzPlaceholder + `)::date
	 ORDER BY (wu.created_at AT TIME ZONE ` + tzPlaceholder + `)::date DESC, wu.user_id ASC
	 LIMIT ` + limitPlaceholder + ` OFFSET ` + offsetPlaceholder
	rows, err := client.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, domain.LedgerCostSummary{}, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]domain.LedgerDailyUsage, 0)
	for rows.Next() {
		var item domain.LedgerDailyUsage
		if scanErr := rows.Scan(
			&item.UserID,
			&item.UserEmail,
			&item.UserUsername,
			&item.Date,
			&item.PaidCost,
			&item.BonusCost,
			&item.Requests,
		); scanErr != nil {
			return nil, 0, domain.LedgerCostSummary{}, scanErr
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, domain.LedgerCostSummary{}, err
	}
	return items, total, summary, nil
}

func (r *financeRepository) ListLedgerTransactions(
	ctx context.Context,
	filter domain.LedgerFilter,
	page, pageSize int,
) ([]domain.LedgerTransaction, int64, error) {
	client := clientFromContext(ctx, r.client)
	where, args := buildLedgerTransactionFilter(filter)
	fromClause := `
	 FROM wallet_ledger wl
	 LEFT JOIN users u ON u.id = wl.user_id
	 LEFT JOIN users op ON op.id = wl.operator_id` + where
	var total int64
	if err := scanSingleRow(ctx, client, `SELECT COUNT(*)`+fromClause, args, &total); err != nil {
		return nil, 0, err
	}

	offset := int64(page-1) * int64(pageSize)
	listArgs := append([]any{}, args...)
	limitPlaceholder := appendLedgerArg(&listArgs, pageSize)
	offsetPlaceholder := appendLedgerArg(&listArgs, offset)
	query := `SELECT wl.id,
	       wl.user_id,
	       COALESCE(u.email, ''),
	       COALESCE(u.username, ''),
	       wl.operation,
	       COALESCE(wl.reference, ''),
	       wl.operator_id,
	       COALESCE(op.username, ''),
	       COALESCE(wl.reason, ''),
	       wl.paid_delta,
	       wl.bonus_delta,
	       wl.paid_after,
	       wl.bonus_after,
	       wl.frozen_paid_after,
	       wl.frozen_bonus_after,
	       wl.created_at` + fromClause + `
	 ORDER BY wl.created_at DESC, wl.id DESC
	 LIMIT ` + limitPlaceholder + ` OFFSET ` + offsetPlaceholder
	rows, err := client.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]domain.LedgerTransaction, 0)
	for rows.Next() {
		var item domain.LedgerTransaction
		var operatorID sql.NullInt64
		if scanErr := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.UserEmail,
			&item.UserUsername,
			&item.Operation,
			&item.Reference,
			&operatorID,
			&item.OperatorUsername,
			&item.Reason,
			&item.PaidDelta,
			&item.BonusDelta,
			&item.PaidAfter,
			&item.BonusAfter,
			&item.FrozenPaidAfter,
			&item.FrozenBonusAfter,
			&item.CreatedAt,
		); scanErr != nil {
			return nil, 0, scanErr
		}
		if operatorID.Valid {
			value := operatorID.Int64
			item.OperatorID = &value
		}
		item.CreatedAt = item.CreatedAt.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *financeRepository) GetUserLedgerSnapshot(
	ctx context.Context,
	userID int64,
) (*domain.UserLedgerSnapshot, error) {
	client := clientFromContext(ctx, r.client)
	var snapshot domain.UserLedgerSnapshot
	err := scanSingleRow(
		ctx,
		client,
		`SELECT balance, paid_balance, bonus_balance,
		        frozen_balance, frozen_paid_balance, frozen_bonus_balance
		 FROM users
		 WHERE id = $1 AND deleted_at IS NULL`,
		[]any{userID},
		&snapshot.Balance,
		&snapshot.PaidBalance,
		&snapshot.BonusBalance,
		&snapshot.FrozenBalance,
		&snapshot.FrozenPaidBalance,
		&snapshot.FrozenBonusBalance,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func buildLedgerRangeClause(
	column string,
	startAt, endAt *time.Time,
) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if startAt != nil {
		clauses = append(clauses, column+" >= "+appendLedgerArg(&args, startAt.UTC()))
	}
	if endAt != nil {
		clauses = append(clauses, column+" <= "+appendLedgerArg(&args, endAt.UTC()))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func buildLedgerUsageFilter(filter domain.LedgerFilter) (string, []any) {
	clauses := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if filter.UserID != nil {
		clauses = append(clauses, "wu.user_id = "+appendLedgerArg(&args, *filter.UserID))
	}
	if filter.StartAt != nil {
		clauses = append(clauses, "wu.created_at >= "+appendLedgerArg(&args, filter.StartAt.UTC()))
	}
	if filter.EndAt != nil {
		clauses = append(clauses, "wu.created_at <= "+appendLedgerArg(&args, filter.EndAt.UTC()))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + escapeFinanceLikePattern(keyword) + "%"
		placeholder := appendLedgerArg(&args, pattern)
		clauses = append(clauses, fmt.Sprintf(
			"(wu.user_id::text ILIKE %s ESCAPE '\\' OR u.email ILIKE %s ESCAPE '\\' OR u.username ILIKE %s ESCAPE '\\')",
			placeholder,
			placeholder,
			placeholder,
		))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func buildLedgerTransactionFilter(filter domain.LedgerFilter) (string, []any) {
	clauses := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if filter.UserID != nil {
		clauses = append(clauses, "wl.user_id = "+appendLedgerArg(&args, *filter.UserID))
	}
	if filter.OperatorID != nil {
		clauses = append(clauses, "wl.operator_id = "+appendLedgerArg(&args, *filter.OperatorID))
	}
	if filter.Operation != "" {
		clauses = append(clauses, "wl.operation = "+appendLedgerArg(&args, filter.Operation))
	}
	if filter.StartAt != nil {
		clauses = append(clauses, "wl.created_at >= "+appendLedgerArg(&args, filter.StartAt.UTC()))
	}
	if filter.EndAt != nil {
		clauses = append(clauses, "wl.created_at <= "+appendLedgerArg(&args, filter.EndAt.UTC()))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + escapeFinanceLikePattern(keyword) + "%"
		placeholder := appendLedgerArg(&args, pattern)
		clauses = append(clauses, fmt.Sprintf(
			"(wl.user_id::text ILIKE %s ESCAPE '\\' OR u.email ILIKE %s ESCAPE '\\' OR u.username ILIKE %s ESCAPE '\\' OR wl.operation ILIKE %s ESCAPE '\\' OR wl.reference ILIKE %s ESCAPE '\\' OR wl.reason ILIKE %s ESCAPE '\\' OR op.username ILIKE %s ESCAPE '\\')",
			placeholder,
			placeholder,
			placeholder,
			placeholder,
			placeholder,
			placeholder,
			placeholder,
		))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func appendLedgerArg(args *[]any, value any) string {
	*args = append(*args, value)
	return "$" + strconv.Itoa(len(*args))
}

func resolveLedgerTimezone(value string) string {
	timezone := strings.TrimSpace(value)
	if timezone == "" || strings.EqualFold(timezone, "local") {
		return "UTC"
	}
	return timezone
}
