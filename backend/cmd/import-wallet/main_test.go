package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestImportWalletCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "import-wallet.exe")
	output, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput()
	require.NoError(t, err, string(output))
	t.Setenv("WALLET_IMPORT_DSN", "")
	run := func(input, rate string, flags ...string) (string, string, error) {
		arguments := append([]string{"--input", "-", "--quota-per-unit", rate}, flags...)
		command := exec.CommandContext(t.Context(), binary, arguments...)
		command.Stdin = strings.NewReader(header + "\n" + input)
		var detail, summary bytes.Buffer
		command.Stdout = &detail
		command.Stderr = &summary
		err := command.Run()
		return detail.String(), summary.String(), err
	}
	const rows = "1,21,2000,2500,-500\n2,22,-301,0,0\n3,23,0,-20,20\n"
	detail, summary, err := run(rows, "1000")
	require.NoError(t, err, summary)
	require.Equal(t, `old_user_id,new_user_id,balance,bonus_balance,paid_balance,status
1,21,2.00000000,2.50000000,-0.50000000,offline
2,22,-0.30100000,0.00000000,-0.30100000,offline
3,23,0.00000000,-0.02000000,0.02000000,offline
`, detail)
	require.Contains(t, summary, "balance=1.69900000 bonus_balance=2.48000000 paid_balance=-0.78100000")
	for _, invalid := range []string{
		"", "1,,0,0,0", "1,2,1,1,1", "1,2,1,0", "1,2,2.2,0,0", "1,2,1000000000000000,0,0",
		"1,2,-9223372036854775808,9223372036854775807,1", rows + "1,24,0,0,0", rows + "4,21,0,0,0",
	} {
		output, _, err := run(invalid, "1000")
		require.Error(t, err, invalid)
		require.Empty(t, output)
	}
	for _, rate := range []string{"", "-1", "0", "3", "NaN"} {
		_, _, err := run(rows, rate)
		require.Error(t, err, rate)
	}
	_, summary, err = run(rows, "1000", "--apply")
	require.Error(t, err)
	require.Contains(t, summary, "WALLET_IMPORT_DSN")

	t.Run("PostgreSQL", func(t *testing.T) {
		testDSN := os.Getenv("WALLET_IMPORT_TEST_DSN")
		if testDSN == "" {
			t.Skip("设置 WALLET_IMPORT_TEST_DSN 为 PostgreSQL 测试库 URL 后运行")
		}
		target, err := url.Parse(testDSN)
		require.NoError(t, err)
		schema := fmt.Sprintf("wallet_import_%d", time.Now().UnixNano())
		query := target.Query()
		query.Set("search_path", schema)
		target.RawQuery = query.Encode()
		t.Setenv("WALLET_IMPORT_DSN", target.String())
		db, err := sql.Open("postgres", target.String())
		require.NoError(t, err)
		defer db.Close()
		_, err = db.Exec("CREATE SCHEMA " + schema)
		require.NoError(t, err)
		defer db.Exec("DROP SCHEMA " + schema + " CASCADE")
		for _, filename := range []string{
			"001_init.sql", "071_add_usage_billing_dedup.sql", "073_add_usage_billing_dedup_archive.sql",
			"092_payment_orders.sql", "159_batch_image_foundation.sql", "160_add_user_frozen_balance.sql",
			"241_add_payment_order_bonus_amount.sql", "253_wallet_sources.sql",
		} {
			migration, err := migrations.FS.ReadFile(filename)
			require.NoError(t, err)
			_, err = db.Exec(string(migration))
			require.NoError(t, err, filename)
		}
		_, err = db.Exec(`INSERT INTO users(id, email, password_hash, updated_at)
		SELECT id, id || '@example.com', '', '2000-01-01' FROM generate_series(21,27) AS id;
		UPDATE users SET frozen_balance=1 WHERE id=24;
		UPDATE users SET balance=2 WHERE id=25;
		UPDATE users SET bonus_balance=3 WHERE id=26;
		UPDATE users SET deleted_at=NOW() WHERE id=27`)
		require.NoError(t, err)
		_, summary, err := run(rows, "1000", "--check")
		require.NoError(t, err, summary)
		for id := 24; id <= 28; id++ {
			_, summary, err := run(rows+fmt.Sprintf("4,%d,1,0,0", id), "1000", "--apply")
			require.Error(t, err)
			require.Contains(t, summary, fmt.Sprintf("新用户 %d", id))
		}
		var verified bool
		err = db.QueryRow(`SELECT to_regclass('new_api_wallet_imports') IS NULL AND bool_and(updated_at = '2000-01-01') FROM users`).Scan(&verified)
		require.NoError(t, err)
		require.True(t, verified)
		_, summary, err = run(rows, "1000", "--apply")
		require.NoError(t, err, summary)
		err = db.QueryRow(`SELECT count(*) = 3 AND sum(balance) = 1.699 AND sum(bonus_balance) = 2.48 AND sum(paid_balance) = -0.781
			FROM users WHERE updated_at > '2000-01-01'`).Scan(&verified)
		require.NoError(t, err)
		require.True(t, verified)
		err = db.QueryRow(`SELECT count(*) = 3 AND bool_and(reference = 'new-api:' || (user_id - 20))
			FROM wallet_ledger WHERE operation = 'import'`).Scan(&verified)
		require.NoError(t, err)
		require.True(t, verified)
		_, err = db.Exec(`UPDATE users SET balance = 0, bonus_balance = 0 WHERE id = 21`)
		require.NoError(t, err)
		for _, mode := range []string{"--check", "--apply"} {
			_, summary, err := run(rows, "1000.0", mode)
			require.NoError(t, err, summary)
			require.Contains(t, summary, "skipped=3 balance=0.00000000")
			for _, conflict := range []string{"1,24,2000,2500,-500", "4,21,2000,2500,-500", "1,21,2000,0,0"} {
				_, summary, err = run(conflict, "1000", mode)
				require.Error(t, err)
				require.Contains(t, summary, "冲突")
			}
			_, summary, err = run(rows, "500000", mode)
			require.Error(t, err)
			require.Contains(t, summary, "冲突")
		}
		err = db.QueryRow(`SELECT balance = 0 AND bonus_balance = 0 FROM users WHERE id = 21`).Scan(&verified)
		require.NoError(t, err)
		require.True(t, verified)
	})
}
