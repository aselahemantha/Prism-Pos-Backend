package company

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	companyService Service
}

func NewHandler(companyService Service) *Handler {
	return &Handler{companyService: companyService}
}

type CreateCompanyRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *Handler) CreateCompany(c *gin.Context) {
	var req CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	comp, err := h.companyService.CreateCompany(req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("CREATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(comp, nil))
}

func (h *Handler) GetCompany(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid company ID format", nil),
		))
		return
	}

	// Tenant scoping: enforce user belongs to the requested company
	userCompanyIDRaw, exists := c.Get("company_id")
	if exists {
		userCompanyID := userCompanyIDRaw.(uuid.UUID)
		if userCompanyID != id {
			c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
			return
		}
	}

	comp, err := h.companyService.GetCompany(id)
	if err != nil {
		if errors.Is(err, ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(comp, nil))
}

type UpdateCompanyRequest struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (h *Handler) UpdateCompany(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid company ID format", nil),
		))
		return
	}

	// Tenant scoping
	userCompanyIDRaw, exists := c.Get("company_id")
	if exists {
		userCompanyID := userCompanyIDRaw.(uuid.UUID)
		if userCompanyID != id {
			c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
			return
		}
	}

	var req UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	comp, err := h.companyService.UpdateCompany(id, req.Name, req.Status)
	if err != nil {
		if errors.Is(err, ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(comp, nil))
}

func (h *Handler) DeleteCompany(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid company ID format", nil),
		))
		return
	}

	// Tenant scoping
	userCompanyIDRaw, exists := c.Get("company_id")
	if exists {
		userCompanyID := userCompanyIDRaw.(uuid.UUID)
		if userCompanyID != id {
			c.JSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
			return
		}
	}

	if err := h.companyService.DeleteCompany(id); err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success("Company deleted successfully", nil))
}

func (h *Handler) ListCompanies(c *gin.Context) {
	userCompanyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	userCompanyID := userCompanyIDRaw.(uuid.UUID)

	// For standard users, we only return their own company to maintain tenant isolation
	comp, err := h.companyService.GetCompany(userCompanyID)
	if err != nil {
		if errors.Is(err, ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, apierror.JSONResponse(apierror.ErrNotFound))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success([]Company{*comp}, nil))
}
