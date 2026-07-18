package auth

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the auth service
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, cfg *config.Config) {
	authGroup := rg.Group("/auth")
	{
		// Public routes
		authGroup.POST("/register", h.RegisterCompany)
		authGroup.POST("/login", h.Login)
		authGroup.POST("/refresh", h.Refresh)
		authGroup.POST("/logout", h.Logout)
		authGroup.POST("/accept-invite", h.AcceptInvite)

		// Protected routes
		authGroup.Use(AuthMiddleware(cfg))
		{
			authGroup.POST("/invites", RequirePermissions("invite:create"), h.InviteUser)
		}
	}
}
