package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"

	"github.com/gin-gonic/gin"
)

// fork: 额度申请路由。

// registerQuotaRequestUserRoutes 用户端：/api/v1/quota-requests
func registerQuotaRequestUserRoutes(authenticated *gin.RouterGroup, h *handler.Handlers) {
	if h.QuotaRequest == nil {
		return
	}
	g := authenticated.Group("/quota-requests")
	{
		g.GET("/overview", h.QuotaRequest.GetOverview)
		g.GET("", h.QuotaRequest.ListMine)
		g.POST("", h.QuotaRequest.Submit)
		g.POST("/:id/cancel", h.QuotaRequest.Cancel)
	}
}

// registerQuotaRequestAdminRoutes 管理端：/api/v1/admin/quota-requests
func registerQuotaRequestAdminRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	if h.QuotaRequest == nil {
		return
	}
	g := admin.Group("/quota-requests")
	{
		g.GET("", h.QuotaRequest.AdminList)
		g.GET("/calendar", h.QuotaRequest.AdminCalendar)
		g.GET("/pending-count", h.QuotaRequest.AdminPendingCount)
		g.GET("/settings", h.QuotaRequest.AdminGetSettings)
		g.PUT("/settings", h.QuotaRequest.AdminUpdateSettings)
		g.POST("/:id/approve", h.QuotaRequest.AdminApprove)
		g.POST("/:id/reject", h.QuotaRequest.AdminReject)
	}
}
