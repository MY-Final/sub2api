package repository

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

type recordingUsageEventPublisher struct {
	mu      sync.Mutex
	userIDs []int64
}

func (p *recordingUsageEventPublisher) PublishUsageChanged(userID int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.userIDs = append(p.userIDs, userID)
}

func (p *recordingUsageEventPublisher) snapshot() []int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int64(nil), p.userIDs...)
}

func newUsageEventTestLog(userID int64, apiKeyID int64, requestID string) *service.UsageLog {
	return &service.UsageLog{
		UserID:       userID,
		APIKeyID:     apiKeyID,
		AccountID:    9,
		RequestID:    requestID,
		Model:        "gpt-5",
		InputTokens:  10,
		OutputTokens: 20,
		TotalCost:    0.1,
		ActualCost:   0.1,
		CreatedAt:    time.Now().UTC(),
	}
}

func TestUsageLogRepositoryCreatePublishesUsageChanged(t *testing.T) {
	db, mock := newSQLMock(t)
	publisher := &recordingUsageEventPublisher{}
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.events = publisher

	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectQuery("INSERT INTO usage_logs").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(int64(11), createdAt))

	log := newUsageEventTestLog(42, 7, "")
	inserted, err := repo.Create(context.Background(), log)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Equal(t, []int64{42}, publisher.snapshot())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryCreateInTransactionDoesNotPublishBeforeCommit(t *testing.T) {
	db, mock := newSQLMock(t)
	publisher := &recordingUsageEventPublisher{}
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.events = publisher

	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectQuery("INSERT INTO usage_logs").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(int64(12), createdAt))

	txCtx := dbent.NewTxContext(context.Background(), &dbent.Tx{})
	inserted, err := repo.createSingle(txCtx, db, newUsageEventTestLog(42, 7, "req-in-tx"))
	require.NoError(t, err)
	require.True(t, inserted)
	require.Empty(t, publisher.snapshot())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryCreateBestEffortPublishesUsageChanged(t *testing.T) {
	db, mock := newSQLMock(t)
	publisher := &recordingUsageEventPublisher{}
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.events = publisher

	mock.ExpectExec("INSERT INTO usage_logs").WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.CreateBestEffort(context.Background(), newUsageEventTestLog(42, 7, "req-best-effort"))
	require.NoError(t, err)
	require.Equal(t, []int64{42}, publisher.snapshot())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryFlushCreateBatchPublishesOnlyInsertedUsers(t *testing.T) {
	db, mock := newSQLMock(t)
	publisher := &recordingUsageEventPublisher{}
	repo := newUsageLogRepositoryWithSQL(nil, db)
	repo.events = publisher

	insertedLog := newUsageEventTestLog(42, 7, "req-inserted")
	duplicateLog := newUsageEventTestLog(42, 7, "req-inserted")
	existingLog := newUsageEventTestLog(43, 8, "req-existing")
	payload, err := json.Marshal([]usageLogBatchRow{
		{
			RequestID: "req-inserted",
			APIKeyID:  7,
			ID:        21,
			CreatedAt: time.Now().UTC(),
			Inserted:  true,
		},
		{
			RequestID: "req-existing",
			APIKeyID:  8,
			ID:        22,
			CreatedAt: time.Now().UTC(),
			Inserted:  false,
		},
	})
	require.NoError(t, err)
	mock.ExpectQuery("WITH input").
		WillReturnRows(sqlmock.NewRows([]string{"payload"}).AddRow(payload))

	batch := []usageLogCreateRequest{
		{
			log:      insertedLog,
			prepared: prepareUsageLogInsert(insertedLog),
			resultCh: make(chan usageLogCreateResult, 1),
		},
		{
			log:      duplicateLog,
			prepared: prepareUsageLogInsert(duplicateLog),
			resultCh: make(chan usageLogCreateResult, 1),
		},
		{
			log:      existingLog,
			prepared: prepareUsageLogInsert(existingLog),
			resultCh: make(chan usageLogCreateResult, 1),
		},
	}

	repo.flushCreateBatch(db, batch)

	require.True(t, (<-batch[0].resultCh).inserted)
	require.False(t, (<-batch[1].resultCh).inserted)
	require.False(t, (<-batch[2].resultCh).inserted)
	require.Equal(t, []int64{42}, publisher.snapshot())
	require.NoError(t, mock.ExpectationsWereMet())
}
