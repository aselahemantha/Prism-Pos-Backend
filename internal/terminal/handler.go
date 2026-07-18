package terminal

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
	terminalService Service
	db              *gorm.DB
}

func NewHandler(terminalService Service, db *gorm.DB) *Handler {
	return &Handler{
		terminalService: terminalService,
		db:              db,
	}
}

type CreateTerminalRequest struct {
	Name       string `json:"name" binding:"required"`
	DeviceCode string `json:"device_code" binding:"required"`
}

func (h *Handler) CreateTerminal(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope (store_id) is required to register a terminal", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req CreateTerminalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	t, err := h.terminalService.CreateTerminal(storeID, req.Name, req.DeviceCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(t, nil))
}

func (h *Handler) GetTerminal(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid terminal ID format", nil),
		))
		return
	}

	// Verify tenant mapping: Terminal -> Store -> Company
	var count int64
	err = h.db.Table("stores").
		Joins("join terminals on terminals.store_id = stores.id").
		Where("terminals.id = ? AND stores.company_id = ? AND terminals.deleted_at IS NULL", id, companyID).
		Count(&count).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if count == 0 {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	t, err := h.terminalService.GetTerminal(id)
	if err != nil {
		if errors.Is(err, ErrTerminalNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(t, nil))
}

func (h *Handler) ListTerminals(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope (store_id) is required to list terminals", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	terminals, err := h.terminalService.ListTerminals(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(terminals, nil))
}

type UpdateTerminalRequest struct {
	Name       string `json:"name"`
	DeviceCode string `json:"device_code"`
	Status     string `json:"status"`
}

func (h *Handler) UpdateTerminal(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid terminal ID format", nil),
		))
		return
	}

	// Verify tenant mapping
	var count int64
	err = h.db.Table("stores").
		Joins("join terminals on terminals.store_id = stores.id").
		Where("terminals.id = ? AND stores.company_id = ? AND terminals.deleted_at IS NULL", id, companyID).
		Count(&count).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if count == 0 {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpdateTerminalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	t, err := h.terminalService.UpdateTerminal(id, req.Name, req.DeviceCode, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(t, nil))
}

func (h *Handler) DeleteTerminal(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid terminal ID format", nil),
		))
		return
	}

	// Verify tenant mapping
	var count int64
	err = h.db.Table("stores").
		Joins("join terminals on terminals.store_id = stores.id").
		Where("terminals.id = ? AND stores.company_id = ? AND terminals.deleted_at IS NULL", id, companyID).
		Count(&count).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if count == 0 {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.terminalService.DeleteTerminal(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Terminal deleted successfully", nil))
}
