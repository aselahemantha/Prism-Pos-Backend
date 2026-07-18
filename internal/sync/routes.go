package sync

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the sync service
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	syncGroup := rg.Group("/sync")
	syncGroup.Use(authMiddleware)
	syncGroup.Use(storeIDMiddleware)
	{
		syncGroup.GET("/pull", rbacMiddleware("sync:pull"), h.Pull)
		syncGroup.POST("/push", rbacMiddleware("sync:push"), h.Push)
	}
}
