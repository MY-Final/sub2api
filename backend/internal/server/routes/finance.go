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
	}
}
