package crm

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
	crmGroup := rg.Group("/customers")
	crmGroup.Use(authMiddleware)
	{
		crmGroup.POST("", storeIDMiddleware, rbacMiddleware("crm:write"), h.CreateCustomer)
		crmGroup.GET("", rbacMiddleware("crm:read"), h.ListCustomers)
		crmGroup.GET("/:id", rbacMiddleware("crm:read"), h.GetCustomer)
		crmGroup.PUT("/:id", rbacMiddleware("crm:write"), h.UpdateCustomer)
		crmGroup.DELETE("/:id", rbacMiddleware("crm:write"), h.DeleteCustomer)
	}
}
