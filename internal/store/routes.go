package store

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the store service
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc, rbacMiddleware func(perms ...string) gin.HandlerFunc, cfg *config.Config) {
	storeGroup := rg.Group("/stores")
	storeGroup.Use(authMiddleware)
	{
		storeGroup.POST("", rbacMiddleware("store:write"), h.CreateStore)
		storeGroup.GET("/:id", rbacMiddleware("store:read"), h.GetStore)
		storeGroup.PUT("/:id", rbacMiddleware("store:write"), h.UpdateStore)
		storeGroup.DELETE("/:id", rbacMiddleware("store:write"), h.DeleteStore)
		storeGroup.GET("", rbacMiddleware("store:read"), h.ListStores)
	}
}
