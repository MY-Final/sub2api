package repository

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func walletTestDB(test *testing.T) *sql.DB {
	test.Helper()
	dsn := os.Getenv("WALLET_TEST_DSN")
	if dsn == "" {
		test.Skip("设置 WALLET_TEST_DSN 后运行 PostgreSQL 资金测试")
	}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := pq.ParseURL(dsn)
		require.NoError(test, err)
		dsn = parsed
	}
	admin, err := sql.Open("postgres", dsn)
	require.NoError(test, err)
	test.Cleanup(func() { require.NoError(test, admin.Close()) })
	name := fmt.Sprintf("wallet_billing_%d", time.Now().UnixNano())
	_, err = admin.Exec("CREATE DATABASE " + name)
	require.NoError(test, err)
	test.Cleanup(func() {
		_, err := admin.Exec("DROP DATABASE " + name)
		require.NoError(test, err)
	})
	db, err := sql.Open("postgres", dsn+" dbname="+name)
	require.NoError(test, err)
	test.Cleanup(func() { require.NoError(test, db.Close()) })
	require.NoError(test, ApplyMigrations(test.Context(), db))
	return db
}
