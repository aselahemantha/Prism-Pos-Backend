package store

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	storeService Service
}

func NewHandler(storeService Service) *Handler {
	return &Handler{storeService: storeService}
}

type CreateStoreRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}

func (h *Handler) CreateStore(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	var req CreateStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	st, err := h.storeService.CreateStore(companyID, req.Name, req.Address, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(st, nil))
}

func (h *Handler) GetStore(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid store ID format", nil),
		))
		return
	}

	st, err := h.storeService.GetStore(id)
	if err != nil {
		if errors.Is(err, ErrStoreNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	// Tenant verification
	if st.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	c.JSON(http.StatusOK, response.Success(st, nil))
}

func (h *Handler) ListStores(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	stores, err := h.storeService.ListStores(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(stores, nil))
}

type UpdateStoreRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Status  string `json:"status"`
}

func (h *Handler) UpdateStore(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid store ID format", nil),
		))
		return
	}

	// Verify existence and company scope
	st, err := h.storeService.GetStore(id)
	if err != nil {
		if errors.Is(err, ErrStoreNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if st.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpdateStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	updatedStore, err := h.storeService.UpdateStore(id, req.Name, req.Address, req.Phone, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(updatedStore, nil))
}

func (h *Handler) DeleteStore(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid store ID format", nil),
		))
		return
	}

	st, err := h.storeService.GetStore(id)
	if err != nil {
		if errors.Is(err, ErrStoreNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if st.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.storeService.DeleteStore(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Store deleted successfully", nil))
}

type UpdateSettingsRequest struct {
	TaxRateDefault float64 `json:"tax_rate_default"`
	ReceiptHeader  string  `json:"receipt_header"`
	ReceiptFooter  string  `json:"receipt_footer"`
	ReceiptLogoURL string  `json:"receipt_logo_url"`
	Currency       string  `json:"currency"`
}

func (h *Handler) GetSettings(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for settings", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	settings, err := h.storeService.GetSettings(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(settings, nil))
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for settings", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	settings, err := h.storeService.UpdateSettings(
		storeID,
		req.TaxRateDefault,
		req.ReceiptHeader,
		req.ReceiptFooter,
		req.ReceiptLogoURL,
		req.Currency,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(settings, nil))
}

type UpdateModuleRequest struct {
	ModuleKey string `json:"module_key" binding:"required"`
	IsActive  *bool  `json:"is_active" binding:"required"`
}

func (h *Handler) ListModules(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for modules", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	modules, err := h.storeService.ListModules(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(modules, nil))
}

func (h *Handler) UpdateModule(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for modules", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req UpdateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	module, err := h.storeService.UpdateModule(storeID, req.ModuleKey, *req.IsActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(module, nil))
}
