package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

func registerFinanceAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	manualCredits := admin.Group("/finance/manual-credits")
	{
		manualCredits.POST("", gin.HandlerFunc(stepUpAuth), h.Admin.Finance.CreateManualCredit)
		manualCredits.GET("", h.Admin.Finance.ListManualCredits)
		manualCredits.GET("/export", h.Admin.Finance.ExportManualCredits)
		manualCredits.GET("/:id", h.Admin.Finance.GetManualCredit)
		manualCredits.POST("/:id/reverse", gin.HandlerFunc(stepUpAuth), h.Admin.Finance.ReverseManualCredit)
	}
	ledger := admin.Group("/finance/ledger")
	{
		ledger.GET("/summary", h.Admin.Finance.GetLedgerSummary)
		ledger.GET("/daily", h.Admin.Finance.ListLedgerDailyUsage)
		ledger.GET("/transactions", h.Admin.Finance.ListLedgerTransactions)
	}
	refunds := admin.Group("/finance/refunds")
	{
		refunds.GET("/queue", h.Admin.RefundCenter.ListRefundQueue)
		refunds.GET("/sources/:source_type/:source_id", h.Admin.RefundCenter.GetRefundSource)
		refunds.POST("/cash/payment-orders/:id", gin.HandlerFunc(stepUpAuth), h.Admin.RefundCenter.CashRefundPaymentOrder)
		refunds.POST("/cash/manual-credits/:id", gin.HandlerFunc(stepUpAuth), h.Admin.RefundCenter.CashRefundManualCredit)
		refunds.POST("/batches", gin.HandlerFunc(stepUpAuth), h.Admin.RefundCenter.CreateRefundBatch)
		refunds.GET("/batches", h.Admin.RefundCenter.ListRefundBatches)
		refunds.GET("/batches/:id", h.Admin.RefundCenter.GetRefundBatch)
		refunds.POST("/batches/:id/retry", gin.HandlerFunc(stepUpAuth), h.Admin.RefundCenter.RetryRefundBatch)
	}
}
