//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestEmailSendStatisticsRepositoryAggregatesAndListsRange(t *testing.T) {
	ctx := context.Background()
	_, err := integrationDB.ExecContext(ctx, `DELETE FROM email_send_stats WHERE stat_date BETWEEN DATE '2099-01-01' AND DATE '2099-01-31'`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), `DELETE FROM email_send_stats WHERE stat_date BETWEEN DATE '2099-01-01' AND DATE '2099-01-31'`)
	})

	repo := NewEmailSendStatisticsRepository(integrationDB)
	bucket := service.EmailSendStat{
		Date:      "2099-01-10",
		Purpose:   "verify",
		Provider:  "smtp",
		Delivered: 1,
	}
	require.NoError(t, repo.Record(ctx, bucket))
	require.NoError(t, repo.Record(ctx, bucket))
	require.NoError(t, repo.Record(ctx, service.EmailSendStat{
		Date:     "2099-01-10",
		Purpose:  "verify",
		Provider: "smtp",
		Failed:   1,
	}))
	require.NoError(t, repo.Record(ctx, service.EmailSendStat{
		Date:      "2099-01-11",
		Purpose:   "usage",
		Provider:  "resend",
		Delivered: 2,
	}))
	require.NoError(t, repo.Record(ctx, service.EmailSendStat{
		Date:      "2099-01-09",
		Purpose:   "usage",
		Provider:  "resend",
		Delivered: 1,
	}))

	rows, err := repo.ListRange(ctx, "2099-01-10", "2099-01-11")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, service.EmailSendStat{
		Date:      "2099-01-10",
		Purpose:   "verify",
		Provider:  "smtp",
		Delivered: 2,
		Failed:    1,
	}, rows[0])
	require.Equal(t, service.EmailSendStat{
		Date:      "2099-01-11",
		Purpose:   "usage",
		Provider:  "resend",
		Delivered: 2,
		Failed:    0,
	}, rows[1])
}

func TestEmailSendStatisticsMigrationIsIdempotent(t *testing.T) {
	content, err := migrations.FS.ReadFile("270_email_send_statistics.sql")
	require.NoError(t, err)
	ctx := context.Background()
	_, err = integrationDB.ExecContext(ctx, string(content))
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, string(content))
	require.NoError(t, err)
}
