package store

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the store service
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	storeGroup := rg.Group("/stores")
	storeGroup.Use(authMiddleware)
	{
		// Settings endpoints (must extract active store context first)
		storeGroup.GET("/settings", storeIDMiddleware, rbacMiddleware("settings:read"), h.GetSettings)
		storeGroup.PUT("/settings", storeIDMiddleware, rbacMiddleware("settings:write"), h.UpdateSettings)

		// Modules endpoints
		storeGroup.GET("/modules", storeIDMiddleware, rbacMiddleware("settings:read"), h.ListModules)
		storeGroup.PUT("/modules", storeIDMiddleware, rbacMiddleware("settings:write"), h.UpdateModule)

		storeGroup.POST("", rbacMiddleware("store:write"), h.CreateStore)
		storeGroup.GET("/:id", rbacMiddleware("store:read"), h.GetStore)
		storeGroup.PUT("/:id", rbacMiddleware("store:write"), h.UpdateStore)
		storeGroup.DELETE("/:id", rbacMiddleware("store:write"), h.DeleteStore)
		storeGroup.GET("", rbacMiddleware("store:read"), h.ListStores)
	}
}
