package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestNormalizeStatDate(t *testing.T) {
	date, err := normalizeStatDate(" 2026-12-16 ")
	require.NoError(t, err)
	require.Equal(t, "2026-12-16", date)

	_, err = normalizeStatDate("2026/12/16")
	require.Error(t, err)
	_, err = normalizeStatDate("")
	require.Error(t, err)
}

func TestEmailSendStatisticsRepositoryRequiresDatabase(t *testing.T) {
	repo := &emailSendStatisticsRepository{}
	err := repo.Record(context.Background(), service.EmailSendStat{
		Date:      "2026-12-16",
		Purpose:   "verify",
		Provider:  "smtp",
		Delivered: 1,
	})
	require.Error(t, err)

	_, err = repo.ListRange(context.Background(), "2026-12-16", "2026-12-16")
	require.Error(t, err)
}
