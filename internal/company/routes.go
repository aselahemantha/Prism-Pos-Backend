package company

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up the routing for the company service
// We expect AuthMiddleware to be applied upstream in platform router or here
func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc, rbacMiddleware func(perms ...string) gin.HandlerFunc, cfg *config.Config) {
	companyGroup := rg.Group("/companies")
	companyGroup.Use(authMiddleware)
	{
		companyGroup.POST("", rbacMiddleware("company:write"), h.CreateCompany)
		companyGroup.GET("/:id", rbacMiddleware("company:read"), h.GetCompany)
		companyGroup.PUT("/:id", rbacMiddleware("company:write"), h.UpdateCompany)
		companyGroup.DELETE("/:id", rbacMiddleware("company:write"), h.DeleteCompany)
		companyGroup.GET("", rbacMiddleware("company:read"), h.ListCompanies)
	}
}
