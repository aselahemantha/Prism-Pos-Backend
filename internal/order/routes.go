package order

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers endpoints for order management and payment checkouts
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	orderGroup := rg.Group("/orders")
	orderGroup.Use(authMiddleware, storeIDMiddleware)
	{
		orderGroup.POST("", rbacMiddleware("order:write"), h.CreateOrder)
		orderGroup.GET("", rbacMiddleware("order:read"), h.ListOrders)
		orderGroup.GET("/parked", rbacMiddleware("order:read"), h.ListParkedOrders)
		orderGroup.GET("/:id", rbacMiddleware("order:read"), h.GetOrder)
		orderGroup.PUT("/:id", rbacMiddleware("order:write"), h.UpdateOrder)
		orderGroup.PUT("/:id/status", rbacMiddleware("order:write"), h.UpdateStatus)
		orderGroup.POST("/:id/payments", rbacMiddleware("order:write"), h.ProcessPayment)
	}
}
