package inventory

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	inventoryService Service
}

func NewHandler(inventoryService Service) *Handler {
	return &Handler{inventoryService: inventoryService}
}

func getStoreID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get("store_id")
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) ListInventory(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	list, err := h.inventoryService.ListInventory(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(list, nil))
}

func (h *Handler) GetInventory(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	prodIDStr := c.Param("product_id")
	productID, err := uuid.Parse(prodIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid product ID format", nil),
		))
		return
	}

	inv, err := h.inventoryService.GetInventory(storeID, productID)
	if err != nil {
		if errors.Is(err, ErrInventoryNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(inv, nil))
}

type SetReorderLevelRequest struct {
	ProductID    uuid.UUID `json:"product_id" binding:"required"`
	ReorderLevel float64   `json:"reorder_level"`
}

func (h *Handler) SetReorderLevel(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	var req SetReorderLevelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	inv, err := h.inventoryService.SetReorderLevel(storeID, req.ProductID, req.ReorderLevel)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("UPDATE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(inv, nil))
}

type RecordMovementRequest struct {
	ProductID   uuid.UUID `json:"product_id" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required"`
	Type        string    `json:"type" binding:"required"` // e.g. receive, sale, adjustment, return, damage
	ReferenceID string    `json:"reference_id"`
	Reason      string    `json:"reason"`
}

func (h *Handler) RecordMovement(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	var req RecordMovementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	move, err := h.inventoryService.RecordMovement(storeID, req.ProductID, req.Quantity, req.Type, req.ReferenceID, req.Reason)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("MOVEMENT_LOG_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(move, nil))
}

func (h *Handler) ListMovements(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	movements, err := h.inventoryService.ListMovements(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(movements, nil))
}
