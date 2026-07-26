package restaurant

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up API endpoints for dining floor plans, tables, and kitchen tickets
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	restaurantGroup := rg.Group("/restaurant")
	restaurantGroup.Use(authMiddleware, storeIDMiddleware)
	{
		// Floor Plans
		restaurantGroup.POST("/floor-plans", rbacMiddleware("settings:write"), h.CreateFloorPlan)
		restaurantGroup.GET("/floor-plans", rbacMiddleware("settings:read"), h.ListFloorPlans)
		restaurantGroup.GET("/floor-plans/:id", rbacMiddleware("settings:read"), h.GetFloorPlan)
		restaurantGroup.DELETE("/floor-plans/:id", rbacMiddleware("settings:write"), h.DeleteFloorPlan)

		// Tables
		restaurantGroup.POST("/tables", rbacMiddleware("settings:write"), h.CreateTable)
		restaurantGroup.GET("/tables", rbacMiddleware("order:read"), h.ListTables)
		restaurantGroup.PUT("/tables/:id/status", rbacMiddleware("order:write"), h.UpdateTableStatus)
		restaurantGroup.DELETE("/tables/:id", rbacMiddleware("settings:write"), h.DeleteTable)

		// Kitchen Tickets (KOT)
		restaurantGroup.POST("/kitchen-tickets", rbacMiddleware("order:write"), h.CreateKitchenTicket)
		restaurantGroup.GET("/kitchen-tickets", rbacMiddleware("order:read"), h.ListKitchenTickets)
		restaurantGroup.PUT("/kitchen-tickets/:id/status", rbacMiddleware("order:write"), h.UpdateKitchenTicketStatus)
	}
}
