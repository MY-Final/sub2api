package admin

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestParseLedgerFilter(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(http.MethodGet, "/api/v1/admin/finance/ledger/summary")
		filter, ok := parseLedgerFilter(c, nil)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, domain.FinanceDefaultPage, filter.Page)
		require.Equal(t, domain.FinanceDefaultPageSize, filter.PageSize)
		require.Nil(t, filter.UserID)
		require.Nil(t, filter.OperatorID)
		require.Nil(t, filter.StartAt)
		require.Nil(t, filter.EndAt)
		require.Empty(t, filter.Operation)
		require.Empty(t, filter.Keyword)
	})

	t.Run("all filters and date boundaries", func(t *testing.T) {
		url := "/api/v1/admin/finance/ledger/transactions?page=2&page_size=50&user_id=12&operator_id=3" +
			"&operation=manual_credit&start_at=2026-12-16&end_at=2026-12-16" +
			"&timezone=Asia%2FShanghai&keyword=%20bank%20"
		c, recorder := newFinanceHandlerTestContext(http.MethodGet, url)
		filter, ok := parseLedgerFilter(c, nil)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, 2, filter.Page)
		require.Equal(t, 50, filter.PageSize)
		require.NotNil(t, filter.UserID)
		require.Equal(t, int64(12), *filter.UserID)
		require.NotNil(t, filter.OperatorID)
		require.Equal(t, int64(3), *filter.OperatorID)
		require.Equal(t, "manual_credit", filter.Operation)
		require.Equal(t, "bank", filter.Keyword)
		require.Equal(t, "Asia/Shanghai", filter.Timezone)
		require.NotNil(t, filter.StartAt)
		require.Equal(t, time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), filter.StartAt.UTC())
		require.NotNil(t, filter.EndAt)
		require.Equal(t, time.Date(2026, 12, 16, 15, 59, 59, 999999000, time.UTC), filter.EndAt.UTC())
	})

	t.Run("forced user id ignores external user and operator filters", func(t *testing.T) {
		userID := int64(42)
		c, recorder := newFinanceHandlerTestContext(
			http.MethodGet,
			"/api/v1/user/ledger?user_id=99&operator_id=5&operation=checkin",
		)
		filter, ok := parseLedgerFilter(c, &userID)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.NotNil(t, filter.UserID)
		require.Equal(t, int64(42), *filter.UserID)
		require.Nil(t, filter.OperatorID)
		require.Equal(t, "checkin", filter.Operation)
	})

	t.Run("default timezone uses server location", func(t *testing.T) {
		originalLocation := time.Local
		time.Local = time.FixedZone("Asia/Shanghai", 8*3600)
		t.Cleanup(func() { time.Local = originalLocation })

		c, recorder := newFinanceHandlerTestContext(http.MethodGet, "/api/v1/admin/finance/ledger/daily?start_at=2026-12-16")
		filter, ok := parseLedgerFilter(c, nil)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Equal(t, time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), filter.StartAt.UTC())
	})

	t.Run("huge page is clamped before offset calculation", func(t *testing.T) {
		c, recorder := newFinanceHandlerTestContext(
			http.MethodGet,
			"/api/v1/admin/finance/ledger/transactions?page="+strconv.FormatInt(int64(^uint(0)>>1), 10)+"&page_size=1000",
		)
		filter, ok := parseLedgerFilter(c, nil)
		require.True(t, ok)
		require.Equal(t, http.StatusOK, recorder.Code)
		require.Positive(t, filter.Page)
		require.LessOrEqual(t, int64(filter.Page-1)*int64(filter.PageSize), int64(^uint(0)>>1))
	})

	invalid := []struct {
		name   string
		query  string
		reason string
	}{
		{name: "page zero", query: "page=0", reason: domain.ErrFinancePageInvalid.Reason},
		{name: "page non numeric", query: "page=abc", reason: domain.ErrFinancePageInvalid.Reason},
		{name: "page size zero", query: "page_size=0", reason: domain.ErrFinancePageSizeInvalid.Reason},
		{name: "page size too large", query: "page_size=1001", reason: domain.ErrFinancePageSizeInvalid.Reason},
		{name: "user id invalid", query: "user_id=0", reason: domain.ErrFinanceUserIDInvalid.Reason},
		{name: "operator id invalid", query: "operator_id=-3", reason: domain.ErrFinanceOperatorIDInvalid.Reason},
		{name: "timezone invalid", query: "timezone=Bad%2FZone", reason: domain.ErrFinanceTimezoneInvalid.Reason},
		{name: "start date invalid", query: "start_at=2026-13-01", reason: domain.ErrFinanceTimeInvalid.Reason},
		{name: "end time invalid", query: "end_at=not-a-time", reason: domain.ErrFinanceTimeInvalid.Reason},
		{name: "start after end", query: "start_at=2026-12-17&end_at=2026-12-16", reason: domain.ErrFinanceTimeRangeInvalid.Reason},
		{name: "keyword too long", query: "keyword=" + strings.Repeat("a", domain.LedgerMaxKeywordLen+1), reason: domain.ErrFinanceInputInvalid.Reason},
		{name: "operation too long", query: "operation=" + strings.Repeat("a", domain.LedgerMaxOperationLen+1), reason: domain.ErrFinanceInputInvalid.Reason},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			c, recorder := newFinanceHandlerTestContext(
				http.MethodGet,
				"/api/v1/admin/finance/ledger/transactions?"+tc.query,
			)
			_, ok := parseLedgerFilter(c, nil)
			require.False(t, ok)
			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Equal(t, tc.reason, decodeFinanceTestEnvelope(t, recorder).Reason)
		})
	}
}

func TestGetMyLedgerRequiresAuthSubject(t *testing.T) {
	c, recorder := newFinanceHandlerTestContext(http.MethodGet, "/api/v1/user/ledger")
	handler := NewFinanceHandler(nil)
	handler.GetMyLedger(c)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	require.Equal(t, "UNAUTHORIZED", decodeFinanceTestEnvelope(t, recorder).Reason)
}
