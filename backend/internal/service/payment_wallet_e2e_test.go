package service_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPaymentWalletPostgres(t *testing.T) {
	port := os.Getenv("SUB2API_WALLET_TEST_PORT")
	if port == "" {
		t.Skip("SUB2API_WALLET_TEST_PORT is required")
	}
	ctx := context.Background()
	dsn := "host=127.0.0.1 port=" + port + " user=postgres sslmode=disable dbname="
	admin, err := sql.Open("postgres", dsn+"postgres")
	require.NoError(t, err)
	defer admin.Close()
	name := fmt.Sprintf("wallet_credits_%d", time.Now().UnixNano())
	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+name)
	require.NoError(t, err)
	defer func() {
		_, err := admin.ExecContext(ctx, "DROP DATABASE "+name)
		require.NoError(t, err)
	}()
	database, err := sql.Open("postgres", dsn+name)
	require.NoError(t, err)
	defer database.Close()
	require.NoError(t, repository.ApplyMigrations(ctx, database))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, database)))
	users := repository.NewUserRepository(client, database)
	codes := repository.NewRedeemCodeRepository(client)
	redeems := service.NewRedeemService(codes, users, nil, nil, nil, client, nil, nil)
	payments := service.NewPaymentService(client, nil, nil, redeems, nil, nil, users, nil, nil)
	user, err := client.User.Create().SetEmail("wallet@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	instance, err := client.PaymentProviderInstance.Create().SetProviderKey(payment.TypeStripe).
		SetName("refund").SetConfig("{}").SetSupportedTypes("stripe").SetEnabled(true).
		SetAllowUserRefund(true).SetRefundEnabled(true).Save(ctx)
	require.NoError(t, err)
	order, err := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
		SetAmount(120).SetBonusAmount(20).SetPayAmount(100).SetFeeRate(0).SetRechargeCode("wallet-recharge").
		SetOutTradeNo("wallet-recharge").SetPaymentType(payment.TypeStripe).SetPaymentTradeNo("").
		SetOrderType(payment.OrderTypeBalance).SetStatus(service.OrderStatusPaid).SetExpiresAt(time.Now().Add(time.Hour)).
		SetPaidAt(time.Now()).SetClientIP("127.0.0.1").SetSrcHost("wallet.test").
		SetProviderInstanceID(strconv.FormatInt(instance.ID, 10)).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, payments.ExecuteBalanceFulfillment(ctx, order.ID))
	require.NoError(t, payments.ExecuteBalanceFulfillment(ctx, order.ID))
	code, err := codes.GetByCode(ctx, order.RechargeCode)
	require.NoError(t, err)
	require.Equal(t, 100.0, code.PaidAmount())
	require.Equal(t, 20.0, code.BonusAmount)
	checkWallet := func(paid, bonus, totalPaid float64) {
		t.Helper()
		stored, err := client.User.Get(ctx, user.ID)
		require.NoError(t, err)
		require.Equal(t, paid, stored.PaidBalance)
		require.Equal(t, bonus, stored.BonusBalance)
		require.Equal(t, totalPaid, stored.TotalPaidRecharged)
	}
	checkWallet(100, 20, 100)
	require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetPaymentTradeNo("provider-missing").Exec(ctx))
	failedPlan, early, err := payments.PrepareRefund(ctx, order.ID, 60, "provider unavailable", false, true)
	require.NoError(t, err)
	require.Nil(t, early)
	require.NoError(t, client.PaymentProviderInstance.DeleteOneID(instance.ID).Exec(ctx))
	failed, err := payments.ExecuteRefund(ctx, failedPlan)
	require.NoError(t, err)
	require.False(t, failed.Success)
	checkWallet(100, 20, 100)
	instance, err = client.PaymentProviderInstance.Create().SetProviderKey(payment.TypeStripe).
		SetName("refund-retry").SetConfig("{}").SetSupportedTypes("stripe").SetEnabled(true).
		SetAllowUserRefund(true).SetRefundEnabled(true).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetPaymentTradeNo("").
		SetProviderInstanceID(strconv.FormatInt(instance.ID, 10)).Exec(ctx))
	plan, early, err := payments.PrepareRefund(ctx, order.ID, 60, "partial", false, true)
	require.NoError(t, err)
	require.Nil(t, early)
	require.Equal(t, 10.0, plan.BonusToDeduct)
	require.Equal(t, 50.0, plan.GatewayAmount)
	require.NoError(t, users.DeductBalance(ctx, user.ID, 110))
	result, err := payments.ExecuteRefund(ctx, plan)
	require.NoError(t, err)
	require.True(t, result.RequireForce)
	checkWallet(10, 0, 100)
	stored, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, service.OrderStatusCompleted, stored.Status)
	require.Zero(t, client.PaymentAuditLog.Query().Where(paymentauditlog.ActionEQ("REFUND_NO_TRADE_NO")).CountX(ctx))
	require.NoError(t, redeems.CreateCode(ctx, &service.RedeemCode{Code: "all-bonus", Value: 120, BonusAmount: 120}))
	_, err = redeems.Redeem(ctx, user.ID, "all-bonus")
	require.NoError(t, err)
	checkWallet(10, 120, 100)
	require.Error(t, payments.RequestRefund(ctx, order.ID, user.ID, "insufficient paid funds"))
	_, early, err = payments.PrepareRefund(ctx, order.ID, 60, "partial", false, true)
	require.NoError(t, err)
	require.True(t, early.RequireForce)
	plan, early, err = payments.PrepareRefund(ctx, order.ID, 60, "partial", true, true)
	require.NoError(t, err)
	require.Nil(t, early)
	result, err = payments.ExecuteRefund(ctx, plan)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, 20.0, result.BalanceDeducted)
	require.Equal(t, 10.0, result.BonusDeducted)
	checkWallet(0, 110, 100)
	audit, err := client.PaymentAuditLog.Query().Where(paymentauditlog.ActionEQ("REFUND_SUCCESS")).Only(ctx)
	require.NoError(t, err)
	require.Contains(t, audit.Detail, `"bonusDeducted":10`)
}
