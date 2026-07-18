package catalog

import (
	"prism-pos/internal/platform/config"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers endpoints for Categories, Products, and Store Overrides
func RegisterRoutes(
	rg *gin.RouterGroup,
	h *Handler,
	authMiddleware gin.HandlerFunc,
	storeIDMiddleware gin.HandlerFunc,
	rbacMiddleware func(perms ...string) gin.HandlerFunc,
	cfg *config.Config,
) {
	catalogGroup := rg.Group("")
	catalogGroup.Use(authMiddleware)
	{
		// Categories CRUD
		catalogGroup.POST("/categories", rbacMiddleware("product:write"), h.CreateCategory)
		catalogGroup.GET("/categories", rbacMiddleware("product:read"), h.ListCategories)
		catalogGroup.GET("/categories/:id", rbacMiddleware("product:read"), h.GetCategory)
		catalogGroup.PUT("/categories/:id", rbacMiddleware("product:write"), h.UpdateCategory)
		catalogGroup.DELETE("/categories/:id", rbacMiddleware("product:write"), h.DeleteCategory)

		// Products CRUD (with optional store context)
		catalogGroup.POST("/products", rbacMiddleware("product:write"), h.CreateProduct)
		catalogGroup.GET("/products", storeIDMiddleware, rbacMiddleware("product:read"), h.ListProducts)
		catalogGroup.GET("/products/:id", storeIDMiddleware, rbacMiddleware("product:read"), h.GetProduct)
		catalogGroup.PUT("/products/:id", rbacMiddleware("product:write"), h.UpdateProduct)
		catalogGroup.DELETE("/products/:id", rbacMiddleware("product:write"), h.DeleteProduct)

		// Store overrides
		catalogGroup.POST("/products/:id/overrides", rbacMiddleware("inventory:write"), h.UpsertOverride)
		catalogGroup.DELETE("/products/:id/overrides/:store_id", rbacMiddleware("inventory:write"), h.DeleteOverride)
	}
}
