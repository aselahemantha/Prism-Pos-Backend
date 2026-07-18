package crm

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	crmService Service
}

func NewHandler(crmService Service) *Handler {
	return &Handler{crmService: crmService}
}

type CreateCustomerRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (h *Handler) CreateCustomer(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	// store_id is optional but highly recommended if registered at terminal
	var storeID uuid.UUID
	if storeIDRaw, exists := c.Get("store_id"); exists {
		storeID = storeIDRaw.(uuid.UUID)
	}

	var req CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	cust, err := h.crmService.CreateCustomer(companyID, storeID, req.Name, req.Email, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(cust, nil))
}

func (h *Handler) GetCustomer(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid customer ID format", nil),
		))
		return
	}

	cust, err := h.crmService.GetCustomer(id)
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cust.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	c.JSON(http.StatusOK, response.Success(cust, nil))
}

func (h *Handler) ListCustomers(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	search := c.Query("search")

	list, err := h.crmService.ListCustomers(companyID, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(list, nil))
}

type UpdateCustomerRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	LoyaltyPoints *int   `json:"loyalty_points"`
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid customer ID format", nil),
		))
		return
	}

	cust, err := h.crmService.GetCustomer(id)
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cust.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	var req UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	updated, err := h.crmService.UpdateCustomer(id, req.Name, req.Email, req.Phone, req.LoyaltyPoints)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(updated, nil))
}

func (h *Handler) DeleteCustomer(c *gin.Context) {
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
			apierror.New("BAD_REQUEST", "Invalid customer ID format", nil),
		))
		return
	}

	cust, err := h.crmService.GetCustomer(id)
	if err != nil {
		if errors.Is(err, ErrCustomerNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	if cust.CompanyID != companyID {
		c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
		return
	}

	if err := h.crmService.DeleteCustomer(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Customer deleted successfully", nil))
}
