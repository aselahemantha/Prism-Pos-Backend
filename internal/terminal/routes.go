package terminal

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the terminal service
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	terminalGroup := rg.Group("/terminals")
	terminalGroup.Use(authMiddleware)
	terminalGroup.Use(storeIDMiddleware)
	{
		terminalGroup.POST("", rbacMiddleware("terminal:write"), h.CreateTerminal)
		terminalGroup.GET("/:id", rbacMiddleware("terminal:read"), h.GetTerminal)
		terminalGroup.PUT("/:id", rbacMiddleware("terminal:write"), h.UpdateTerminal)
		terminalGroup.DELETE("/:id", rbacMiddleware("terminal:write"), h.DeleteTerminal)
		terminalGroup.GET("", rbacMiddleware("terminal:read"), h.ListTerminals)
	}
}
