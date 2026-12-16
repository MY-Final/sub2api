//go:build integration

package admin

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

type financeIntegrationEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

type financeHandlerIntegrationStack struct {
	db       *sql.DB
	client   *dbent.Client
	service  *service.FinanceService
	operator *dbent.User
	router   *gin.Engine
}

func newFinanceHandlerIntegrationStack(t *testing.T) *financeHandlerIntegrationStack {
	t.Helper()
	ctx := context.Background()
	if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("docker is required for integration tests: %v", err)
		}
		t.Skip("docker is not available; skipping finance handler integration test")
	}

	container, err := tcpostgres.Run(
		ctx,
		"postgres:18.1-alpine3.23",
		tcpostgres.WithDatabase("sub2api_finance_handler_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, container.Terminate(context.Background()))
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable", "TimeZone=UTC")
	require.NoError(t, err)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.PingContext(ctx))
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, repository.ApplyMigrations(ctx, db))

	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { _ = client.Close() })

	operator, err := client.User.Create().
		SetEmail("finance-handler-integration-admin@example.com").
		SetUsername("finance-handler-admin").
		SetPasswordHash("test").
		SetRole(service.RoleAdmin).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	idempotencyRepo := repository.NewIdempotencyRepository(client, db)
	previousCoordinator := service.DefaultIdempotencyCoordinator()
	configured := service.DefaultIdempotencyConfig()
	configured.ObserveOnly = false
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(idempotencyRepo, configured))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(previousCoordinator) })

	financeService := service.NewFinanceService(repository.NewFinanceRepository(client))
	handler := NewFinanceHandler(financeService)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: operator.ID})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
		c.Next()
	})
	router.POST("/api/v1/admin/finance/manual-credits", handler.CreateManualCredit)
	router.GET("/api/v1/admin/finance/manual-credits", handler.ListManualCredits)
	router.GET("/api/v1/admin/finance/manual-credits/export", handler.ExportManualCredits)
	router.GET("/api/v1/admin/finance/manual-credits/:id", handler.GetManualCredit)
	router.POST("/api/v1/admin/finance/manual-credits/:id/reverse", handler.ReverseManualCredit)

	return &financeHandlerIntegrationStack{
		db:       db,
		client:   client,
		service:  financeService,
		operator: operator,
		router:   router,
	}
}

func (s *financeHandlerIntegrationStack) createTargetUser(t *testing.T, name string) *dbent.User {
	t.Helper()
	ctx := context.Background()
	user, err := s.client.User.Create().
		SetEmail(name + "@example.com").
		SetUsername(name).
		SetPasswordHash("test").
		SetRole(service.RoleUser).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)
	return user
}

func financeHandlerRequest(
	router *gin.Engine,
	method, path, idempotencyKey, body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		request.Header.Set("Idempotency-Key", idempotencyKey)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func decodeFinanceIntegrationEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) financeIntegrationEnvelope {
	t.Helper()
	var envelope financeIntegrationEnvelope
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope), recorder.Body.String())
	return envelope
}

func TestFinanceHandlerIdempotencyAndExportIntegration(t *testing.T) {
	stack := newFinanceHandlerIntegrationStack(t)
	ctx := context.Background()
	target := stack.createTargetUser(t, "finance-handler-target")
	operatorID := stack.operator.ID
	targetID := target.ID

	createBody := fmt.Sprintf(
		`{"user_id":%d,"paid_amount":"10","bonus_amount":"2","reason":"线下转账","reference":"BANK-HANDLER-001","remark":""}`,
		targetID,
	)
	createPath := "/api/v1/admin/finance/manual-credits"
	first := financeHandlerRequest(stack.router, http.MethodPost, createPath, "handler-create-key", createBody)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	require.Empty(t, first.Header().Get("X-Idempotency-Replayed"))
	firstEnvelope := decodeFinanceIntegrationEnvelope(t, first)
	var created dto.ManualCredit
	require.NoError(t, json.Unmarshal(firstEnvelope.Data, &created))
	require.Positive(t, created.ID)
	require.Equal(t, targetID, created.UserID)
	require.Equal(t, "10.00000000", created.PaidAmount)
	require.Equal(t, "2.00000000", created.BonusAmount)
	require.Equal(t, "12.00000000", created.TotalAmount)
	require.Equal(t, domain.ManualCreditStatusCompleted, created.Status)
	require.Nil(t, created.ReversedAt)

	replayed := financeHandlerRequest(stack.router, http.MethodPost, createPath, "  handler-create-key  ", createBody)
	require.Equal(t, http.StatusOK, replayed.Code, replayed.Body.String())
	require.Equal(t, "true", replayed.Header().Get("X-Idempotency-Replayed"))
	var replayedCredit dto.ManualCredit
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, replayed).Data, &replayedCredit))
	require.Equal(t, created.ID, replayedCredit.ID)

	conflictBody := fmt.Sprintf(
		`{"user_id":%d,"paid_amount":"10.01","bonus_amount":"2","reason":"线下转账"}`,
		targetID,
	)
	conflict := financeHandlerRequest(stack.router, http.MethodPost, createPath, "handler-create-key", conflictBody)
	require.Equal(t, http.StatusConflict, conflict.Code, conflict.Body.String())
	require.Equal(t, service.ErrIdempotencyKeyConflict.Reason, decodeFinanceIntegrationEnvelope(t, conflict).Reason)

	var balance, bonusBalance string
	require.NoError(t, stack.db.QueryRowContext(
		ctx,
		`SELECT balance::text, bonus_balance::text FROM users WHERE id = $1`,
		targetID,
	).Scan(&balance, &bonusBalance))
	require.Equal(t, "12.00000000", balance)
	require.Equal(t, "2.00000000", bonusBalance)

	listResp := financeHandlerRequest(
		stack.router,
		http.MethodGet,
		fmt.Sprintf("%s?operator_id=%d&page=1&page_size=20", createPath, operatorID),
		"",
		"",
	)
	require.Equal(t, http.StatusOK, listResp.Code, listResp.Body.String())
	var list dto.ManualCreditList
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, listResp).Data, &list))
	require.EqualValues(t, 1, list.Total)
	require.Equal(t, 1, list.Page)
	require.Equal(t, 20, list.PageSize)
	require.Equal(t, 1, list.Pages)
	require.EqualValues(t, 1, list.Summary.Count)
	require.Equal(t, "10.00000000", list.Summary.PaidAmount)
	require.Equal(t, "2.00000000", list.Summary.BonusAmount)
	require.Equal(t, "12.00000000", list.Summary.TotalAmount)
	require.Len(t, list.Items, 1)
	require.Equal(t, created.ID, list.Items[0].ID)

	detailResp := financeHandlerRequest(
		stack.router,
		http.MethodGet,
		fmt.Sprintf("%s/%d", createPath, created.ID),
		"",
		"",
	)
	require.Equal(t, http.StatusOK, detailResp.Code, detailResp.Body.String())
	var detail dto.ManualCreditDetail
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, detailResp).Data, &detail))
	require.Equal(t, created.ID, detail.Record.ID)
	require.Equal(t, "0.00000000", detail.Before.Balance)
	require.Equal(t, "12.00000000", detail.After.Balance)
	require.Equal(t, "10.00000000", detail.After.PaidBalance)
	require.Equal(t, "2.00000000", detail.After.BonusBalance)
	require.Len(t, detail.Operations, 1)
	require.Nil(t, detail.Operations[0].ReversalID)

	exportResp := financeHandlerRequest(
		stack.router,
		http.MethodGet,
		fmt.Sprintf("%s/export?operator_id=%d&page=abc&page_size=9999", createPath, operatorID),
		"",
		"",
	)
	require.Equal(t, http.StatusOK, exportResp.Code, exportResp.Body.String())
	require.Equal(t, "text/csv; charset=utf-8", exportResp.Header().Get("Content-Type"))
	require.Regexp(t, regexp.MustCompile(`^attachment; filename=manual-credits-\d{8}-\d{6}\.csv$`), exportResp.Header().Get("Content-Disposition"))
	csvBody := exportResp.Body.Bytes()
	require.True(t, bytes.HasPrefix(csvBody, []byte{0xEF, 0xBB, 0xBF}))
	require.True(t, bytes.Contains(csvBody, []byte("record_id,user_id,username,email,paid_amount,bonus_amount,total_amount,reason,reference,remark,operator_id,operator_username,created_at,status,reversed_at,reversal_reason,reversal_operator_id,reversal_operator_username\r\n")))
	require.Contains(t, string(csvBody), "BANK-HANDLER-001")
	require.Contains(t, string(csvBody), "线下转账")

	reversePath := fmt.Sprintf("%s/%d/reverse", createPath, created.ID)
	reverseBody := `{"reason":"操作错误"}`
	reverseFirst := financeHandlerRequest(stack.router, http.MethodPost, reversePath, "handler-reverse-key", reverseBody)
	require.Equal(t, http.StatusOK, reverseFirst.Code, reverseFirst.Body.String())
	require.Empty(t, reverseFirst.Header().Get("X-Idempotency-Replayed"))
	var reversedDetail dto.ManualCreditDetail
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, reverseFirst).Data, &reversedDetail))
	require.Equal(t, domain.ManualCreditStatusReversed, reversedDetail.Record.Status)
	require.NotNil(t, reversedDetail.Record.ReversedAt)
	require.Len(t, reversedDetail.Operations, 2)
	require.NotNil(t, reversedDetail.Operations[1].ReversalID)
	require.Equal(t, "-10.00000000", reversedDetail.Operations[1].PaidDelta)
	require.Equal(t, "-2.00000000", reversedDetail.Operations[1].BonusDelta)

	reverseReplay := financeHandlerRequest(stack.router, http.MethodPost, reversePath, "handler-reverse-key", reverseBody)
	require.Equal(t, http.StatusOK, reverseReplay.Code, reverseReplay.Body.String())
	require.Equal(t, "true", reverseReplay.Header().Get("X-Idempotency-Replayed"))
	var replayedDetail dto.ManualCreditDetail
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, reverseReplay).Data, &replayedDetail))
	require.Equal(t, reversedDetail.Record.ReversedAt, replayedDetail.Record.ReversedAt)
	require.Len(t, replayedDetail.Operations, 2)

	reverseAgain := financeHandlerRequest(stack.router, http.MethodPost, reversePath, "handler-reverse-other-key", reverseBody)
	require.Equal(t, http.StatusConflict, reverseAgain.Code, reverseAgain.Body.String())
	require.Equal(t, service.ErrManualCreditAlreadyReversed.Reason, decodeFinanceIntegrationEnvelope(t, reverseAgain).Reason)

	require.NoError(t, stack.db.QueryRowContext(
		ctx,
		`SELECT balance::text, bonus_balance::text FROM users WHERE id = $1`,
		targetID,
	).Scan(&balance, &bonusBalance))
	require.Equal(t, "0.00000000", balance)
	require.Equal(t, "0.00000000", bonusBalance)
}

func TestFinanceHandlerConcurrentIdempotencyWaitIntegration(t *testing.T) {
	stack := newFinanceHandlerIntegrationStack(t)
	ctx := context.Background()
	target := stack.createTargetUser(t, "finance-handler-concurrent-target")
	targetID := target.ID
	createPath := "/api/v1/admin/finance/manual-credits"
	body := fmt.Sprintf(
		`{"user_id":%d,"paid_amount":"7.5","bonus_amount":"1.5","reason":"并发幂等等待","reference":"CONCURRENT-HANDLER"}`,
		targetID,
	)
	key := "handler-concurrent-key"

	blockerTx, err := stack.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = blockerTx.Rollback() }()
	rows, err := blockerTx.QueryContext(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, targetID)
	require.NoError(t, err)
	require.True(t, rows.Next())
	require.NoError(t, rows.Close())

	firstCh := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		firstCh <- financeHandlerRequest(stack.router, http.MethodPost, createPath, key, body)
	}()
	require.Eventually(t, func() bool {
		var count int64
		err := stack.db.QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM idempotency_records WHERE scope = $1 AND status = 'processing'`,
			financeIdempotencyScopeCreate,
		).Scan(&count)
		return err == nil && count == 1
	}, 3*time.Second, 10*time.Millisecond)

	secondCh := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		secondCh <- financeHandlerRequest(stack.router, http.MethodPost, createPath, key, body)
	}()
	select {
	case recorder := <-secondCh:
		t.Fatalf("second request returned before the in-flight request completed: %d %s", recorder.Code, recorder.Body.String())
	case <-time.After(80 * time.Millisecond):
	}

	require.NoError(t, blockerTx.Rollback())

	var firstResp, secondResp *httptest.ResponseRecorder
	select {
	case firstResp = <-firstCh:
	case <-time.After(10 * time.Second):
		t.Fatal("first idempotent request did not finish")
	}
	select {
	case secondResp = <-secondCh:
	case <-time.After(10 * time.Second):
		t.Fatal("second idempotent request did not finish")
	}
	require.Equal(t, http.StatusOK, firstResp.Code, firstResp.Body.String())
	require.Equal(t, http.StatusOK, secondResp.Code, secondResp.Body.String())
	require.Empty(t, firstResp.Header().Get("X-Idempotency-Replayed"))
	require.Equal(t, "true", secondResp.Header().Get("X-Idempotency-Replayed"))

	var firstCredit, secondCredit dto.ManualCredit
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, firstResp).Data, &firstCredit))
	require.NoError(t, json.Unmarshal(decodeFinanceIntegrationEnvelope(t, secondResp).Data, &secondCredit))
	require.Positive(t, firstCredit.ID)
	require.Equal(t, firstCredit.ID, secondCredit.ID)
	require.Equal(t, "7.50000000", firstCredit.PaidAmount)
	require.Equal(t, "1.50000000", firstCredit.BonusAmount)

	var balance, bonusBalance string
	var creditCount, ledgerCount int64
	require.NoError(t, stack.db.QueryRowContext(
		ctx,
		`SELECT balance::text, bonus_balance::text FROM users WHERE id = $1`,
		targetID,
	).Scan(&balance, &bonusBalance))
	require.Equal(t, "9.00000000", balance)
	require.Equal(t, "1.50000000", bonusBalance)
	require.NoError(t, stack.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM manual_credits WHERE operator_id = $1 AND idempotency_key = $2`,
		stack.operator.ID,
		key,
	).Scan(&creditCount))
	require.EqualValues(t, 1, creditCount)
	require.NoError(t, stack.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM wallet_ledger WHERE user_id = $1 AND reference = $2`,
		targetID,
		fmt.Sprintf("manual_credit:%d", firstCredit.ID),
	).Scan(&ledgerCount))
	require.EqualValues(t, 1, ledgerCount)

	conflict := financeHandlerRequest(
		stack.router,
		http.MethodPost,
		createPath,
		key,
		strings.Replace(body, `"7.5"`, `"8.5"`, 1),
	)
	require.Equal(t, http.StatusConflict, conflict.Code, conflict.Body.String())
	require.Equal(t, service.ErrIdempotencyKeyConflict.Reason, decodeFinanceIntegrationEnvelope(t, conflict).Reason)
}
