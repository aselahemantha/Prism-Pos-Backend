package report

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	reportGroup := rg.Group("/reports")
	reportGroup.Use(authMiddleware)
	{
		reportGroup.GET("/daily-sales", storeIDMiddleware, rbacMiddleware("report:read"), h.GetDailySales)
		reportGroup.GET("/top-products", storeIDMiddleware, rbacMiddleware("report:read"), h.GetTopProducts)
		reportGroup.GET("/inventory-valuation", storeIDMiddleware, rbacMiddleware("report:read"), h.GetInventoryValuation)
	}
}
