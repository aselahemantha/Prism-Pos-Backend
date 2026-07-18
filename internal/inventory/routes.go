package inventory

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers endpoints for inventory and stock management
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	inventoryGroup := rg.Group("/inventory")
	inventoryGroup.Use(authMiddleware, storeIDMiddleware)
	{
		inventoryGroup.GET("", rbacMiddleware("inventory:read"), h.ListInventory)
		inventoryGroup.GET("/:product_id", rbacMiddleware("inventory:read"), h.GetInventory)
		inventoryGroup.PUT("/reorder-levels", rbacMiddleware("inventory:write"), h.SetReorderLevel)
		inventoryGroup.POST("/movements", rbacMiddleware("inventory:write"), h.RecordMovement)
		inventoryGroup.GET("/movements/logs", rbacMiddleware("inventory:read"), h.ListMovements) // Wait! Or catalogGroup.GET("/movements")
	}
}
