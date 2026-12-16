package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

const inviteCodeViewColumns = `
	ic.id,
	ic.code,
	ic.name,
	ic.campaign_tag,
	ic.remark,
	ic.enabled,
	ic.max_claims,
	ic.claimed_count,
	ic.starts_at,
	ic.ends_at,
	ic.invitee_bonus_reward::text,
	ic.inviter_bonus_reward::text,
	ic.inviter_user_id,
	ic.created_by,
	COALESCE(creator.username, ''),
	COALESCE(inviter.username, ''),
	ic.created_at,
	ic.updated_at`

const inviteCodeFromClause = `
	FROM invite_codes ic
	LEFT JOIN users creator ON creator.id = ic.created_by
	LEFT JOIN users inviter ON inviter.id = ic.inviter_user_id`

type inviteCodeRepository struct {
	client *dbent.Client
	sql    sqlExecutor
}

var _ service.InviteCodeRepository = (*inviteCodeRepository)(nil)

func NewInviteCodeRepository(client *dbent.Client, sqlDB *sql.DB) service.InviteCodeRepository {
	var exec sqlExecutor
	if sqlDB != nil {
		exec = sqlDB
	}
	return &inviteCodeRepository{
		client: client,
		sql:    exec,
	}
}

func (r *inviteCodeRepository) executorForContext(ctx context.Context) (sqlExecutor, error) {
	if tx := dbent.TxFromContext(ctx); tx != nil {
		exec := sqlExecutorFromEntClient(tx.Client())
		if exec == nil {
			return nil, errors.New("invite code transaction sql executor is not configured")
		}
		return exec, nil
	}
	if r.sql != nil {
		return r.sql, nil
	}
	if exec := sqlExecutorFromEntClient(r.client); exec != nil {
		return exec, nil
	}
	return nil, errors.New("invite code sql executor is not configured")
}

func (r *inviteCodeRepository) withTx(ctx context.Context, fn func(context.Context, sqlExecutor) error) error {
	if dbent.TxFromContext(ctx) != nil {
		exec, err := r.executorForContext(ctx)
		if err != nil {
			return err
		}
		return fn(ctx, exec)
	}
	if r.client == nil {
		exec, err := r.executorForContext(ctx)
		if err != nil {
			return err
		}
		return fn(ctx, exec)
	}

	tx, err := r.client.Tx(ctx)
	if errors.Is(err, dbent.ErrTxStarted) {
		var exec sqlExecutor
		if clientExec := sqlExecutorFromEntClient(r.client); clientExec != nil {
			exec = clientExec
		} else {
			exec, err = r.executorForContext(ctx)
			if err != nil {
				return err
			}
		}
		return fn(ctx, exec)
	}
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	txCtx := dbent.NewTxContext(ctx, tx)
	exec, err := r.executorForContext(txCtx)
	if err != nil {
		return err
	}
	if err := fn(txCtx, exec); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *inviteCodeRepository) Create(
	ctx context.Context,
	input *domain.CreateInviteCodeInput,
	actorID int64,
) (*domain.InviteCode, error) {
	if input == nil {
		return nil, domain.ErrInviteCodeInvalid
	}
	var created *domain.InviteCode
	err := r.withTx(ctx, func(txCtx context.Context, exec sqlExecutor) error {
		const query = `
			INSERT INTO invite_codes (
				code, name, campaign_tag, remark, enabled, max_claims,
				starts_at, ends_at, invitee_bonus_reward, inviter_bonus_reward,
				inviter_user_id, created_by
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9, $10,
				$11, $12
			)
			RETURNING id`
		args := []any{
			input.Code,
			input.Name,
			input.CampaignTag,
			input.Remark,
			input.Enabled,
			input.MaxClaims,
			inviteCodeNullableTime(input.StartsAt),
			inviteCodeNullableTime(input.EndsAt),
			input.InviteeBonusReward.StringFixed(domain.InviteCodeRewardScale),
			input.InviterBonusReward.StringFixed(domain.InviteCodeRewardScale),
			inviteCodeNullableInt64(input.InviterUserID),
			actorID,
		}
		var id int64
		if err := scanSingleRow(txCtx, exec, query, args, &id); err != nil {
			if isUniqueConstraintViolation(err) {
				return domain.ErrInviteCodeExists.WithCause(err)
			}
			if isForeignKeyViolation(err) {
				return domain.ErrInviteCodeInvalid.WithCause(err)
			}
			return err
		}
		item, err := queryInviteCodeByID(txCtx, exec, id, false)
		if err != nil {
			return err
		}
		created = item
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *inviteCodeRepository) GetByID(ctx context.Context, id int64) (*domain.InviteCode, error) {
	if id <= 0 {
		return nil, domain.ErrInviteCodeNotFound
	}
	exec, err := r.executorForContext(ctx)
	if err != nil {
		return nil, err
	}
	return queryInviteCodeByID(ctx, exec, id, false)
}

func (r *inviteCodeRepository) GetByCode(ctx context.Context, code string) (*domain.InviteCode, error) {
	normalized := domain.NormalizeInviteCode(code)
	if normalized == "" {
		return nil, domain.ErrInviteCodeNotFound
	}
	exec, err := r.executorForContext(ctx)
	if err != nil {
		return nil, err
	}
	item, err := queryInviteCodeByCode(ctx, exec, normalized, false)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrInviteCodeNotFound
	}
	return item, err
}

func (r *inviteCodeRepository) List(
	ctx context.Context,
	filter domain.InviteCodeListFilter,
	params pagination.PaginationParams,
) ([]domain.InviteCode, *pagination.PaginationResult, domain.InviteCodeSummary, error) {
	exec, err := r.executorForContext(ctx)
	if err != nil {
		return nil, nil, domain.InviteCodeSummary{}, err
	}
	whereClause, filterArgs := buildInviteCodeFilter(filter)

	const summarySQL = `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE ic.enabled),
			COALESCE(SUM(ic.claimed_count), 0)::bigint,
			COUNT(*) FILTER (WHERE ic.max_claims = 0)
		FROM invite_codes ic`
	summaryQuery := summarySQL + whereClause
	var summary domain.InviteCodeSummary
	if err := scanSingleRow(
		ctx,
		exec,
		summaryQuery,
		filterArgs,
		&summary.TotalCodes,
		&summary.EnabledCount,
		&summary.TotalClaimed,
		&summary.UnlimitedCount,
	); err != nil {
		return nil, nil, domain.InviteCodeSummary{}, err
	}

	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	limitPos := len(filterArgs) + 1
	offsetPos := len(filterArgs) + 2
	listQuery := fmt.Sprintf(
		`SELECT %s %s %s ORDER BY ic.created_at DESC, ic.id DESC LIMIT $%d OFFSET $%d`,
		inviteCodeViewColumns,
		inviteCodeFromClause,
		whereClause,
		limitPos,
		offsetPos,
	)
	listArgs := append(append([]any{}, filterArgs...), pageSize, offset)
	rows, err := exec.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, nil, domain.InviteCodeSummary{}, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]domain.InviteCode, 0)
	for rows.Next() {
		item, scanErr := scanInviteCode(rows)
		if scanErr != nil {
			return nil, nil, domain.InviteCodeSummary{}, scanErr
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, domain.InviteCodeSummary{}, err
	}

	pages := int((summary.TotalCodes + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		pages = 1
	}
	result := &pagination.PaginationResult{
		Total:    summary.TotalCodes,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}
	return items, result, summary, nil
}

func (r *inviteCodeRepository) Update(
	ctx context.Context,
	id int64,
	input domain.UpdateInviteCodeInput,
) (*domain.InviteCode, error) {
	if id <= 0 {
		return nil, domain.ErrInviteCodeNotFound
	}
	var updated *domain.InviteCode
	err := r.withTx(ctx, func(txCtx context.Context, exec sqlExecutor) error {
		current, err := queryInviteCodeByID(txCtx, exec, id, true)
		if err != nil {
			return err
		}
		if input.ClaimedCountProvided {
			return domain.ErrInviteCodeClaimedCountReadOnly
		}
		if input.CodeProvided && domain.NormalizeInviteCode(input.Code) != current.Code {
			return domain.ErrInviteCodeImmutable
		}
		if input.MaxClaims > 0 && input.MaxClaims < current.ClaimedCount {
			return domain.ErrInviteCodeLimitBelowClaimed
		}

		const updateSQL = `
			UPDATE invite_codes
			SET name = $2,
				campaign_tag = $3,
				remark = $4,
				enabled = $5,
				max_claims = $6,
				starts_at = $7,
				ends_at = $8,
				invitee_bonus_reward = $9,
				inviter_bonus_reward = $10,
				inviter_user_id = $11,
				updated_at = NOW()
			WHERE id = $1`
		args := []any{
			id,
			input.Name,
			input.CampaignTag,
			input.Remark,
			input.Enabled,
			input.MaxClaims,
			inviteCodeNullableTime(input.StartsAt),
			inviteCodeNullableTime(input.EndsAt),
			input.InviteeBonusReward.StringFixed(domain.InviteCodeRewardScale),
			input.InviterBonusReward.StringFixed(domain.InviteCodeRewardScale),
			inviteCodeNullableInt64(input.InviterUserID),
		}
		result, err := exec.ExecContext(txCtx, updateSQL, args...)
		if err != nil {
			if isForeignKeyViolation(err) {
				return domain.ErrInviteCodeInvalid.WithCause(err)
			}
			if isCheckConstraintViolation(err) {
				return domain.ErrInviteCodeInvalid.WithCause(err)
			}
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return domain.ErrInviteCodeNotFound
		}
		item, err := queryInviteCodeByID(txCtx, exec, id, false)
		if err != nil {
			return err
		}
		updated = item
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *inviteCodeRepository) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrInviteCodeNotFound
	}
	return r.withTx(ctx, func(txCtx context.Context, exec sqlExecutor) error {
		var lockedID int64
		err := scanSingleRow(
			txCtx,
			exec,
			`SELECT id FROM invite_codes WHERE id = $1 FOR UPDATE`,
			[]any{id},
			&lockedID,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInviteCodeNotFound
		}
		if err != nil {
			return err
		}
		var hasClaims bool
		if err := scanSingleRow(
			txCtx,
			exec,
			`SELECT EXISTS(SELECT 1 FROM invite_code_claims WHERE invite_code_id = $1)`,
			[]any{id},
			&hasClaims,
		); err != nil {
			return err
		}
		if hasClaims {
			return domain.ErrInviteCodeHasClaims
		}
		if _, err := exec.ExecContext(txCtx, `DELETE FROM invite_codes WHERE id = $1`, id); err != nil {
			if isForeignKeyViolation(err) {
				return domain.ErrInviteCodeHasClaims.WithCause(err)
			}
			return err
		}
		return nil
	})
}

func (r *inviteCodeRepository) ListClaims(
	ctx context.Context,
	inviteCodeID int64,
	params pagination.PaginationParams,
) ([]domain.InviteCodeClaim, *pagination.PaginationResult, error) {
	if inviteCodeID <= 0 {
		return nil, nil, domain.ErrInviteCodeNotFound
	}
	exec, err := r.executorForContext(ctx)
	if err != nil {
		return nil, nil, err
	}
	var exists bool
	if err := scanSingleRow(
		ctx,
		exec,
		`SELECT EXISTS(SELECT 1 FROM invite_codes WHERE id = $1)`,
		[]any{inviteCodeID},
		&exists,
	); err != nil {
		return nil, nil, err
	}
	if !exists {
		return nil, nil, domain.ErrInviteCodeNotFound
	}

	var total int64
	if err := scanSingleRow(
		ctx,
		exec,
		`SELECT COUNT(*) FROM invite_code_claims WHERE invite_code_id = $1`,
		[]any{inviteCodeID},
		&total,
	); err != nil {
		return nil, nil, err
	}

	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	const listSQL = `
		SELECT
			c.id,
			c.invite_code_id,
			c.user_id,
			COALESCE(u.username, ''),
			COALESCE(u.email, ''),
			c.inviter_user_id,
			COALESCE(inviter.username, ''),
			c.claimed_at,
			c.reward_status,
			c.failure_reason,
			c.invitee_reward_amount::text,
			c.inviter_reward_amount::text
		FROM invite_code_claims c
		JOIN users u ON u.id = c.user_id
		LEFT JOIN users inviter ON inviter.id = c.inviter_user_id
		WHERE c.invite_code_id = $1
		ORDER BY c.claimed_at DESC, c.id DESC
		LIMIT $2 OFFSET $3`
	rows, err := exec.QueryContext(ctx, listSQL, inviteCodeID, pageSize, offset)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]domain.InviteCodeClaim, 0)
	for rows.Next() {
		item, scanErr := scanInviteCodeClaim(rows)
		if scanErr != nil {
			return nil, nil, scanErr
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	pages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		pages = 1
	}
	result := &pagination.PaginationResult{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}
	return items, result, nil
}

func (r *inviteCodeRepository) UserExists(ctx context.Context, userID int64) (bool, error) {
	if userID <= 0 {
		return false, nil
	}
	exec, err := r.executorForContext(ctx)
	if err != nil {
		return false, err
	}
	var exists bool
	err = scanSingleRow(
		ctx,
		exec,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL)`,
		[]any{userID},
		&exists,
	)
	return exists, err
}

func (r *inviteCodeRepository) ReserveForRegistration(
	ctx context.Context,
	code string,
	now time.Time,
) (*domain.InviteCode, error) {
	normalized, err := domain.ValidateInviteCode(code)
	if err != nil {
		return nil, err
	}
	var reserved *domain.InviteCode
	err = r.withTx(ctx, func(txCtx context.Context, exec sqlExecutor) error {
		item, err := queryInviteCodeByCode(txCtx, exec, normalized, true)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInviteCodeInvalid
		}
		if err != nil {
			return err
		}
		if err := item.ValidateForRegistration(now); err != nil {
			return err
		}
		var claimedCount int64
		var updatedAt time.Time
		err = scanSingleRow(
			txCtx,
			exec,
			`UPDATE invite_codes
			 SET claimed_count = claimed_count + 1,
			     updated_at = $2
			 WHERE id = $1 AND (max_claims = 0 OR claimed_count < max_claims)
			 RETURNING claimed_count, updated_at`,
			[]any{item.ID, now.UTC()},
			&claimedCount,
			&updatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInviteCodeLimitReached
		}
		if err != nil {
			return err
		}
		item.ClaimedCount = claimedCount
		item.UpdatedAt = updatedAt.UTC()
		reserved = item
		return nil
	})
	if err != nil {
		return nil, err
	}
	return reserved, nil
}

func (r *inviteCodeRepository) ApplyRegistrationClaim(
	ctx context.Context,
	code *domain.InviteCode,
	userID int64,
	sourceIP string,
	now time.Time,
) (*domain.InviteCodeClaimOutcome, error) {
	if code == nil || code.ID <= 0 || userID <= 0 {
		return nil, domain.ErrInviteCodeInvalid
	}
	var outcome domain.InviteCodeClaimOutcome
	err := r.withTx(ctx, func(txCtx context.Context, exec sqlExecutor) error {
		inviteeReward := code.InviteeBonusReward
		inviterReward := code.InviterBonusReward
		if err := domain.ValidateInviteCodeRewardAmount(inviteeReward); err != nil {
			return err
		}
		if err := domain.ValidateInviteCodeRewardAmount(inviterReward); err != nil {
			return err
		}

		var inviterID *int64
		if code.InviterUserID != nil && *code.InviterUserID > 0 {
			configuredInviterID := *code.InviterUserID
			var lockedInviterID int64
			err := scanSingleRow(
				txCtx,
				exec,
				`SELECT id FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
				[]any{configuredInviterID},
				&lockedInviterID,
			)
			if errors.Is(err, sql.ErrNoRows) {
				inviterReward = decimal.Zero
			} else if err != nil {
				return err
			} else {
				inviterID = &lockedInviterID
			}
		}
		if inviterID == nil {
			inviterReward = decimal.Zero
		}

		rewardStatus := domain.InviteCodeRewardStatusNoReward
		if inviteeReward.IsPositive() || inviterReward.IsPositive() {
			rewardStatus = domain.InviteCodeRewardStatusCredited
		}

		sourceIP = strings.TrimSpace(sourceIP)
		if len(sourceIP) > 64 {
			sourceIP = sourceIP[:64]
		}
		var claimID int64
		const insertClaimSQL = `
			INSERT INTO invite_code_claims (
				invite_code_id, user_id, inviter_user_id, claimed_at,
				reward_status, failure_reason, invitee_reward_amount,
				inviter_reward_amount, source_ip
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id`
		err := scanSingleRow(
			txCtx,
			exec,
			insertClaimSQL,
			[]any{
				code.ID,
				userID,
				inviteCodeNullableInt64(inviterID),
				now.UTC(),
				rewardStatus,
				"",
				inviteeReward.StringFixed(domain.InviteCodeRewardScale),
				inviterReward.StringFixed(domain.InviteCodeRewardScale),
				sourceIP,
			},
			&claimID,
		)
		if err != nil {
			if isUniqueConstraintViolation(err) {
				return domain.ErrInviteCodeInvalid.WithCause(err)
			}
			if isForeignKeyViolation(err) {
				return domain.ErrInviteCodeInvalid.WithCause(err)
			}
			return err
		}

		if rewardStatus == domain.InviteCodeRewardStatusCredited {
			reference := fmt.Sprintf("invite_code_claim:%d", claimID)
			if err := setInviteCodeWalletContext(txCtx, exec, reference); err != nil {
				return err
			}
			if inviteeReward.IsPositive() {
				if err := addInviteCodeReward(txCtx, exec, userID, inviteeReward); err != nil {
					return err
				}
			}
			if inviterID != nil && inviterReward.IsPositive() {
				if err := addInviteCodeReward(txCtx, exec, *inviterID, inviterReward); err != nil {
					return err
				}
			}
		}

		outcome = domain.InviteCodeClaimOutcome{
			ClaimID:             claimID,
			InviterUserID:       inviterID,
			RewardStatus:        rewardStatus,
			InviteeRewardAmount: inviteeReward,
			InviterRewardAmount: inviterReward,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &outcome, nil
}

func queryInviteCodeByID(
	ctx context.Context,
	exec sqlExecutor,
	id int64,
	forUpdate bool,
) (*domain.InviteCode, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE ic.id = $1`, inviteCodeViewColumns, inviteCodeFromClause)
	if forUpdate {
		query += ` FOR UPDATE OF ic`
	}
	rows, err := exec.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, domain.ErrInviteCodeNotFound
	}
	item, err := scanInviteCode(rows)
	if err != nil {
		return nil, err
	}
	return item, rows.Err()
}

func queryInviteCodeByCode(
	ctx context.Context,
	exec sqlExecutor,
	code string,
	forUpdate bool,
) (*domain.InviteCode, error) {
	query := fmt.Sprintf(`SELECT %s %s WHERE ic.code = $1`, inviteCodeViewColumns, inviteCodeFromClause)
	if forUpdate {
		query += ` FOR UPDATE OF ic`
	}
	rows, err := exec.QueryContext(ctx, query, code)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	item, err := scanInviteCode(rows)
	if err != nil {
		return nil, err
	}
	return item, rows.Err()
}

type inviteCodeScanner interface {
	Scan(dest ...any) error
}

func scanInviteCode(scanner inviteCodeScanner) (*domain.InviteCode, error) {
	var item domain.InviteCode
	var startsAt sql.NullTime
	var endsAt sql.NullTime
	var inviteeRewardText string
	var inviterRewardText string
	var inviterUserID sql.NullInt64
	err := scanner.Scan(
		&item.ID,
		&item.Code,
		&item.Name,
		&item.CampaignTag,
		&item.Remark,
		&item.Enabled,
		&item.MaxClaims,
		&item.ClaimedCount,
		&startsAt,
		&endsAt,
		&inviteeRewardText,
		&inviterRewardText,
		&inviterUserID,
		&item.CreatedBy,
		&item.CreatedByUsername,
		&item.InviterUsername,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	inviteeReward, err := decimal.NewFromString(inviteeRewardText)
	if err != nil {
		return nil, fmt.Errorf("parse invitee reward: %w", err)
	}
	inviterReward, err := decimal.NewFromString(inviterRewardText)
	if err != nil {
		return nil, fmt.Errorf("parse inviter reward: %w", err)
	}
	item.InviteeBonusReward = inviteeReward
	item.InviterBonusReward = inviterReward
	if startsAt.Valid {
		value := startsAt.Time.UTC()
		item.StartsAt = &value
	}
	if endsAt.Valid {
		value := endsAt.Time.UTC()
		item.EndsAt = &value
	}
	if inviterUserID.Valid {
		value := inviterUserID.Int64
		item.InviterUserID = &value
	}
	item.CreatedAt = item.CreatedAt.UTC()
	item.UpdatedAt = item.UpdatedAt.UTC()
	return &item, nil
}

func scanInviteCodeClaim(scanner inviteCodeScanner) (*domain.InviteCodeClaim, error) {
	var item domain.InviteCodeClaim
	var inviterUserID sql.NullInt64
	var inviteeRewardText string
	var inviterRewardText string
	err := scanner.Scan(
		&item.ID,
		&item.InviteCodeID,
		&item.UserID,
		&item.Username,
		&item.Email,
		&inviterUserID,
		&item.InviterUsername,
		&item.ClaimedAt,
		&item.RewardStatus,
		&item.FailureReason,
		&inviteeRewardText,
		&inviterRewardText,
	)
	if err != nil {
		return nil, err
	}
	inviteeReward, err := decimal.NewFromString(inviteeRewardText)
	if err != nil {
		return nil, fmt.Errorf("parse invitee reward: %w", err)
	}
	inviterReward, err := decimal.NewFromString(inviterRewardText)
	if err != nil {
		return nil, fmt.Errorf("parse inviter reward: %w", err)
	}
	item.InviteeRewardAmount = inviteeReward
	item.InviterRewardAmount = inviterReward
	if inviterUserID.Valid {
		value := inviterUserID.Int64
		item.InviterUserID = &value
	}
	item.ClaimedAt = item.ClaimedAt.UTC()
	return &item, nil
}

func buildInviteCodeFilter(filter domain.InviteCodeListFilter) (string, []any) {
	conditions := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if keyword := strings.ToLower(strings.TrimSpace(filter.Keyword)); keyword != "" {
		args = append(args, keyword)
		position := len(args)
		conditions = append(
			conditions,
			fmt.Sprintf(
				`(POSITION($%d::text IN LOWER(ic.code)) > 0 OR POSITION($%d::text IN LOWER(ic.name)) > 0 OR POSITION($%d::text IN LOWER(ic.campaign_tag)) > 0)`,
				position,
				position,
				position,
			),
		)
	}
	if filter.Enabled != nil {
		args = append(args, *filter.Enabled)
		conditions = append(conditions, fmt.Sprintf(`ic.enabled = $%d`, len(args)))
	}
	if campaignTag := strings.TrimSpace(filter.CampaignTag); campaignTag != "" {
		args = append(args, campaignTag)
		conditions = append(conditions, fmt.Sprintf(`ic.campaign_tag = $%d`, len(args)))
	}
	if filter.CreatedFrom != nil {
		args = append(args, filter.CreatedFrom.UTC())
		conditions = append(conditions, fmt.Sprintf(`ic.created_at >= $%d`, len(args)))
	}
	if filter.CreatedTo != nil {
		args = append(args, filter.CreatedTo.UTC())
		conditions = append(conditions, fmt.Sprintf(`ic.created_at <= $%d`, len(args)))
	}
	if len(conditions) == 0 {
		return "", args
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args
}

func setInviteCodeWalletContext(ctx context.Context, exec sqlExecutor, reference string) error {
	const query = `
		SELECT
			set_config('wallet.operation', $1, true),
			set_config('wallet.reference', $2, true),
			set_config('wallet.operator_id', $3, true),
			set_config('wallet.reason', $4, true)`
	var operation string
	var storedReference string
	var operatorID string
	var reason string
	return scanSingleRow(
		ctx,
		exec,
		query,
		[]any{"invite_code_reward", reference, "", "invite code registration reward"},
		&operation,
		&storedReference,
		&operatorID,
		&reason,
	)
}

func addInviteCodeReward(
	ctx context.Context,
	exec sqlExecutor,
	userID int64,
	amount decimal.Decimal,
) error {
	const query = `
		UPDATE users
		SET balance = balance + $1::numeric,
			bonus_balance = bonus_balance + $1::numeric
		WHERE id = $2 AND deleted_at IS NULL`
	result, err := exec.ExecContext(ctx, query, amount.StringFixed(domain.InviteCodeRewardScale), userID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("invite code reward target user %d not found", userID)
	}
	return nil
}

func inviteCodeNullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC()
}

func inviteCodeNullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23503"
	}
	return false
}

func isCheckConstraintViolation(err error) bool {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23514"
	}
	return false
}
