package catalog

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	catalogService Service
	db             *gorm.DB // needed to check store ownership
}

func NewHandler(catalogService Service, db *gorm.DB) *Handler {
	return &Handler{
		catalogService: catalogService,
		db:             db,
	}
}

// Category Requests & Handlers

type CreateCategoryRequest struct {
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

func (h *Handler) CreateCategory(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	cat, err := h.catalogService.CreateCategory(companyID, req.Name, req.Description, req.ParentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(cat, nil))
}

func (h *Handler) GetCategory(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid category ID format", nil),
		))
		return
	}

	cat, err := h.catalogService.GetCategory(id)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cat.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	c.JSON(http.StatusOK, response.Success(cat, nil))
}

func (h *Handler) ListCategories(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	categories, err := h.catalogService.ListCategories(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(categories, nil))
}

type UpdateCategoryRequest struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid category ID format", nil),
		))
		return
	}

	cat, err := h.catalogService.GetCategory(id)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cat.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	updated, err := h.catalogService.UpdateCategory(id, req.Name, req.Description, req.ParentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("UPDATE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(updated, nil))
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid category ID format", nil),
		))
		return
	}

	cat, err := h.catalogService.GetCategory(id)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cat.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.catalogService.DeleteCategory(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Category deleted successfully", nil))
}

// Product Requests & Handlers

type CreateProductRequest struct {
	CategoryID  *uuid.UUID `json:"category_id"`
	Name        string     `json:"name" binding:"required"`
	SKU         string     `json:"sku" binding:"required"`
	Barcode     string     `json:"barcode"`
	Description string     `json:"description"`
	Price       float64    `json:"price" binding:"required"`
	CostPrice   float64    `json:"cost_price"`
	TaxRate     float64    `json:"tax_rate"`
}

func (h *Handler) CreateProduct(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	prod, err := h.catalogService.CreateProduct(companyID, req.CategoryID, req.Name, req.SKU, req.Barcode, req.Description, req.Price, req.CostPrice, req.TaxRate)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(prod, nil))
}

func (h *Handler) GetProduct(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	// Check if a store scope middleware is active
	storeIDVal, storeExists := c.Get("store_id")
	var prod interface{}
	var fetchErr error

	if storeExists && storeIDVal.(uuid.UUID) != uuid.Nil {
		storeID := storeIDVal.(uuid.UUID)
		prod, fetchErr = h.catalogService.GetProductWithOverride(id, storeID)
	} else {
		prod, fetchErr = h.catalogService.GetProduct(id)
	}

	if fetchErr != nil {
		if errors.Is(fetchErr, ErrProductNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	// Verify tenant
	var prodCompanyID uuid.UUID
	if storeExists && storeIDVal.(uuid.UUID) != uuid.Nil {
		prodCompanyID = prod.(*ProductResponse).CompanyID
	} else {
		prodCompanyID = prod.(*Product).CompanyID
	}

	if prodCompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	c.JSON(http.StatusOK, response.Success(prod, nil))
}

func (h *Handler) ListProducts(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	// Check if store scope is specified/extracted in context
	storeIDVal, storeExists := c.Get("store_id")
	var storeIDPtr *uuid.UUID
	if storeExists && storeIDVal.(uuid.UUID) != uuid.Nil {
		storeID := storeIDVal.(uuid.UUID)
		storeIDPtr = &storeID
	}

	products, err := h.catalogService.ListProducts(companyID, storeIDPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(products, nil))
}

type UpdateProductRequest struct {
	CategoryID  *uuid.UUID `json:"category_id"`
	Name        string     `json:"name"`
	SKU         string     `json:"sku"`
	Barcode     string     `json:"barcode"`
	Description string     `json:"description"`
	Price       *float64   `json:"price"`
	CostPrice   *float64   `json:"cost_price"`
	TaxRate     *float64   `json:"tax_rate"`
	Status      string     `json:"status"`
}

func (h *Handler) UpdateProduct(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	prod, err := h.catalogService.GetProduct(id)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if prod.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	updated, err := h.catalogService.UpdateProduct(id, req.CategoryID, req.Name, req.SKU, req.Barcode, req.Description, req.Price, req.CostPrice, req.TaxRate, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("UPDATE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(updated, nil))
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	prod, err := h.catalogService.GetProduct(id)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if prod.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.catalogService.DeleteProduct(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Product deleted successfully", nil))
}

// Override Handlers

type UpsertOverrideRequest struct {
	StoreID     uuid.UUID `json:"store_id" binding:"required"`
	Price       *float64  `json:"price"`
	TaxRate     *float64  `json:"tax_rate"`
	IsAvailable *bool     `json:"is_available"`
}

func (h *Handler) UpsertOverride(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	productID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	// Validate product belongs to user company
	prod, err := h.catalogService.GetProduct(productID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}
	if prod.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpsertOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	// Validate target store belongs to company
	var storeCount int64
	err = h.db.Table("stores").Where("id = ? AND company_id = ? AND deleted_at IS NULL", req.StoreID, companyID).Count(&storeCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}
	if storeCount == 0 {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(
			apierror.New("FORBIDDEN", "The specified store does not belong to your company", nil),
		))
		return
	}

	override, err := h.catalogService.UpsertOverride(req.StoreID, productID, req.Price, req.TaxRate, req.IsAvailable)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(override, nil))
}

func (h *Handler) DeleteOverride(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	idStr := c.Param("id")
	productID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	storeIDStr := c.Param("store_id")
	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid store ID format", nil),
		))
		return
	}

	// Validate product belongs to company
	prod, err := h.catalogService.GetProduct(productID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}
	if prod.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	// Validate target store belongs to company
	var storeCount int64
	err = h.db.Table("stores").Where("id = ? AND company_id = ? AND deleted_at IS NULL", storeID, companyID).Count(&storeCount).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}
	if storeCount == 0 {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(
			apierror.New("FORBIDDEN", "The specified store does not belong to your company", nil),
		))
		return
	}

	if err := h.catalogService.DeleteOverride(storeID, productID); err != nil {
		if errors.Is(err, ErrOverrideNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Override deleted successfully", nil))
}
