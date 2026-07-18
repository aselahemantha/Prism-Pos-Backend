package order

import (
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	orderService Service
}

func NewHandler(orderService Service) *Handler {
	return &Handler{orderService: orderService}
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

func getUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) CreateOrder(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}

	var req CreateOrderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	ord, err := h.orderService.CreateOrder(storeID, userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("ORDER_CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(ord, nil))
}

func (h *Handler) GetOrder(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	idStr := c.Param("id")
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid order ID format", nil),
		))
		return
	}

	ord, err := h.orderService.GetOrder(storeID, orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, apierror.JSONResponse(
			apierror.New("ORDER_NOT_FOUND", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(ord, nil))
}

func (h *Handler) UpdateOrder(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	idStr := c.Param("id")
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid order ID format", nil),
		))
		return
	}

	var req CreateOrderInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	ord, err := h.orderService.UpdateOrder(storeID, orderID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("ORDER_UPDATE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(ord, nil))
}

func (h *Handler) ListOrders(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	status := c.Query("status")
	list, err := h.orderService.ListOrders(storeID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(list, nil))
}

func (h *Handler) ListParkedOrders(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	list, err := h.orderService.ListParkedOrders(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(list, nil))
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	idStr := c.Param("id")
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid order ID format", nil),
		))
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	var ord *Order
	switch req.Status {
	case StatusParked:
		ord, err = h.orderService.ParkOrder(storeID, orderID)
	case StatusActive:
		ord, err = h.orderService.ResumeOrder(storeID, orderID)
	case StatusVoided:
		ord, err = h.orderService.VoidOrder(storeID, orderID)
	default:
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("INVALID_STATUS", "Invalid order status value. Allowed: PARKED, ACTIVE, VOIDED", nil),
		))
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STATUS_UPDATE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(ord, nil))
}

func (h *Handler) ProcessPayment(c *gin.Context) {
	storeID, ok := getStoreID(c)
	if !ok {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("STORE_CONTEXT_REQUIRED", "Store scope is required for this operation. Please provide X-Store-ID header or store_id query param.", nil),
		))
		return
	}

	idStr := c.Param("id")
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid order ID format", nil),
		))
		return
	}

	var req PaymentInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	ord, pay, err := h.orderService.ProcessPayment(storeID, orderID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("PAYMENT_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{
		"order":   ord,
		"payment": pay,
	}, nil))
}
