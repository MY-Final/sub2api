package routes

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RegisterInviteCodePublicRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	redisClient *redis.Client,
) {
	rateLimiter := middleware.NewRateLimiter(redisClient)
	v1.GET(
		"/invite-codes/public/:code",
		rateLimiter.LimitWithOptions("invite-code-public", 30, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}),
		h.InviteCode.GetPublic,
	)
}

func registerInviteCodeAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	inviteCodes := admin.Group("/invite-codes")
	{
		inviteCodes.GET("", h.Admin.InviteCode.List)
		inviteCodes.POST("", h.Admin.InviteCode.Create)
		inviteCodes.GET("/:id", h.Admin.InviteCode.GetByID)
		inviteCodes.PUT("/:id", h.Admin.InviteCode.Update)
		inviteCodes.DELETE("/:id", h.Admin.InviteCode.Delete)
		inviteCodes.GET("/:id/claims", h.Admin.InviteCode.ListClaims)
	}
}
