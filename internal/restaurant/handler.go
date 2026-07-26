package restaurant

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Request/Response bindings
type CreateFloorPlanRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateTableRequest struct {
	FloorPlanID uuid.UUID `json:"floor_plan_id" binding:"required"`
	Name        string    `json:"name" binding:"required"`
	Capacity    int       `json:"capacity" binding:"required,gt=0"`
}

type UpdateTableStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type KitchenTicketItemInput struct {
	ProductID   uuid.UUID `json:"product_id" binding:"required"`
	ProductName string    `json:"product_name" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required,gt=0"`
	Notes       string    `json:"notes"`
}

type CreateKitchenTicketRequest struct {
	OrderID      uuid.UUID                `json:"order_id" binding:"required"`
	TicketNumber string                   `json:"ticket_number" binding:"required"`
	Items        []KitchenTicketItemInput `json:"items" binding:"required,dive"`
}

type UpdateKitchenTicketStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// FloorPlan actions
func (h *Handler) CreateFloorPlan(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req CreateFloorPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("VALIDATION_ERROR", err.Error(), nil)))
		return
	}

	fp, err := h.service.CreateFloorPlan(storeID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.New("CREATION_FAILED", err.Error(), nil)))
		return
	}

	c.JSON(http.StatusCreated, response.Success(fp, nil))
}

func (h *Handler) GetFloorPlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Invalid floor plan ID format", nil)))
		return
	}

	fp, err := h.service.GetFloorPlan(id)
	if err != nil {
		if errors.Is(err, ErrFloorPlanNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	// Verify store ownership
	storeIDRaw, _ := c.Get("store_id")
	if fp.StoreID != storeIDRaw.(uuid.UUID) {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	c.JSON(http.StatusOK, response.Success(fp, nil))
}

func (h *Handler) ListFloorPlans(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	plans, err := h.service.ListFloorPlans(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(plans, nil))
}

func (h *Handler) DeleteFloorPlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Invalid floor plan ID format", nil)))
		return
	}

	fp, err := h.service.GetFloorPlan(id)
	if err != nil {
		if errors.Is(err, ErrFloorPlanNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	storeIDRaw, _ := c.Get("store_id")
	if fp.StoreID != storeIDRaw.(uuid.UUID) {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.service.DeleteFloorPlan(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Floor plan deleted successfully", nil))
}

// Table actions
func (h *Handler) CreateTable(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req CreateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("VALIDATION_ERROR", err.Error(), nil)))
		return
	}

	t, err := h.service.CreateTable(storeID, req.FloorPlanID, req.Name, req.Capacity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.New("CREATION_FAILED", err.Error(), nil)))
		return
	}

	c.JSON(http.StatusCreated, response.Success(t, nil))
}

func (h *Handler) UpdateTableStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Invalid table ID format", nil)))
		return
	}

	var req UpdateTableStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("VALIDATION_ERROR", err.Error(), nil)))
		return
	}

	// Validate store context
	storeIDRaw, _ := c.Get("store_id")
	tables, err := h.service.ListTables(storeIDRaw.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	owned := false
	for _, t := range tables {
		if t.ID == id {
			owned = true
			break
		}
	}
	if !owned {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	updated, err := h.service.UpdateTableStatus(id, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.New("UPDATE_FAILED", err.Error(), nil)))
		return
	}

	c.JSON(http.StatusOK, response.Success(updated, nil))
}

func (h *Handler) ListTables(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	tables, err := h.service.ListTables(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(tables, nil))
}

func (h *Handler) DeleteTable(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Invalid table ID format", nil)))
		return
	}

	// Validate ownership
	storeIDRaw, _ := c.Get("store_id")
	tables, err := h.service.ListTables(storeIDRaw.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	owned := false
	for _, t := range tables {
		if t.ID == id {
			owned = true
			break
		}
	}
	if !owned {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.service.DeleteTable(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Table deleted successfully", nil))
}

// KitchenTicket actions
func (h *Handler) CreateKitchenTicket(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	var req CreateKitchenTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("VALIDATION_ERROR", err.Error(), nil)))
		return
	}

	// Map inputs to model items
	var items []KitchenTicketItem
	for _, input := range req.Items {
		items = append(items, KitchenTicketItem{
			ProductID:   input.ProductID,
			ProductName: input.ProductName,
			Quantity:    input.Quantity,
			Notes:       input.Notes,
			Status:      "PENDING",
		})
	}

	kt, err := h.service.CreateKitchenTicket(storeID, req.OrderID, req.TicketNumber, items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.New("CREATION_FAILED", err.Error(), nil)))
		return
	}

	c.JSON(http.StatusCreated, response.Success(kt, nil))
}

func (h *Handler) UpdateKitchenTicketStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Invalid ticket ID format", nil)))
		return
	}

	var req UpdateKitchenTicketStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("VALIDATION_ERROR", err.Error(), nil)))
		return
	}

	// Validate ownership
	storeIDRaw, _ := c.Get("store_id")
	tickets, err := h.service.ListKitchenTickets(storeIDRaw.(uuid.UUID), "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	owned := false
	for _, t := range tickets {
		if t.ID == id {
			owned = true
			break
		}
	}
	if !owned {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	updated, err := h.service.UpdateKitchenTicketStatus(id, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.New("UPDATE_FAILED", err.Error(), nil)))
		return
	}

	c.JSON(http.StatusOK, response.Success(updated, nil))
}

func (h *Handler) ListKitchenTickets(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(apierror.New("BAD_REQUEST", "Store scope required", nil)))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)
	status := c.Query("status")

	tickets, err := h.service.ListKitchenTickets(storeID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(tickets, nil))
}
