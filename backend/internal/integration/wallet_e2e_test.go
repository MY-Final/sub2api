//go:build e2e

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWalletHTTP(t *testing.T) {
	adminEmail, password := os.Getenv("WALLET_ADMIN_EMAIL"), os.Getenv("WALLET_ADMIN_PASSWORD")
	if adminEmail == "" || password == "" {
		t.Skip("需要独立测试服务的管理员账户")
	}
	request := func(path, token string, input, output any) int {
		t.Helper()
		var body []byte
		var err error
		method := http.MethodGet
		if input != nil {
			method = http.MethodPost
			body, err = json.Marshal(input)
			require.NoError(t, err)
		}
		resp, err := doRequest(t, method, "/api/v1/"+path, body, token)
		require.NoError(t, err)
		defer resp.Body.Close()
		var result struct {
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
		if output != nil {
			require.Equal(t, http.StatusOK, resp.StatusCode, "%s: %s", path, result.Message)
			require.NoError(t, json.Unmarshal(result.Data, output))
		}
		return resp.StatusCode
	}
	login := func(email, secret string) string {
		t.Helper()
		var session struct {
			Token string `json:"access_token"`
		}
		request("auth/login", "", map[string]string{"email": email, "password": secret}, &session)
		require.NotEmpty(t, session.Token)
		return session.Token
	}
	type wallet struct {
		ID        int64   `json:"id"`
		Balance   float64 `json:"balance"`
		Paid      float64 `json:"paid_balance"`
		Bonus     float64 `json:"bonus_balance"`
		Recharged float64 `json:"total_paid_recharged"`
	}
	admin := login(adminEmail, password)
	email := fmt.Sprintf("wallet-%d@example.test", time.Now().UnixNano())
	var account wallet
	request("admin/users", admin, map[string]any{"email": email, "password": testUserPassword, "balance": 0}, &account)
	user := login(email, testUserPassword)
	path := fmt.Sprintf("admin/users/%d/balance", account.ID)
	request(path, admin, map[string]any{"operation": "add", "balance": 120, "bonus_amount": 20, "notes": "wallet test"}, &account)
	require.Equal(t, wallet{account.ID, 120, 100, 20, 100}, account)
	status := request(path, admin, map[string]any{"operation": "subtract", "balance": 21, "bonus_amount": 21}, nil)
	require.True(t, status >= 400 && status < 500, "status %d", status)
	request(path, admin, map[string]any{"operation": "subtract", "balance": 15, "bonus_amount": 10}, &account)
	require.Equal(t, wallet{account.ID, 105, 95, 10, 100}, account)
	var codes []struct {
		Code string `json:"code"`
	}
	request("admin/redeem-codes/generate", admin, map[string]any{"type": "balance", "count": 1, "value": 7, "bonus_amount": 2}, &codes)
	require.Len(t, codes, 1)
	redeem := map[string]string{"code": codes[0].Code}
	var redeemed map[string]any
	request("redeem", user, redeem, &redeemed)
	status = request("redeem", user, redeem, nil)
	require.True(t, status >= 400 && status < 500, "status %d", status)
	var profile wallet
	request("user/profile", user, nil, &profile)
	require.Equal(t, wallet{account.ID, 112, 100, 12, 105}, profile)
}
