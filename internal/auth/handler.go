package auth

import (
	"errors"
	"net/http"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	authService Service
}

func NewHandler(authService Service) *Handler {
	return &Handler{authService: authService}
}

type RegisterRequest struct {
	CompanyName string `json:"company_name" binding:"required"`
	StoreName   string `json:"store_name" binding:"required"`
	AdminName   string `json:"admin_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
}

func (h *Handler) RegisterCompany(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	comp, st, user, err := h.authService.RegisterCompany(c.Request.Context(), req.CompanyName, req.StoreName, req.AdminName, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("REGISTRATION_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(gin.H{
		"company": comp,
		"store":   st,
		"user":    user,
	}, nil))
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	accessToken, refreshToken, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, apierror.JSONResponse(
				apierror.New("UNAUTHORIZED", err.Error(), nil),
			))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("LOGIN_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil))
}

type TokenRefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *Handler) Refresh(c *gin.Context) {
	var req TokenRefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	newAccessToken, newRefreshToken, err := h.authService.RotateTokens(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(
			apierror.New("UNAUTHORIZED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	}, nil))
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Logout failed: "+err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success("Logged out successfully", nil))
}

type InviteRequest struct {
	Email   string     `json:"email" binding:"required,email"`
	RoleID  uuid.UUID  `json:"role_id" binding:"required"`
	StoreID *uuid.UUID `json:"store_id,omitempty"`
}

func (h *Handler) InviteUser(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	var req InviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	invite, err := h.authService.CreateInvite(c.Request.Context(), companyID, req.StoreID, req.Email, req.RoleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("INVITE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusCreated, response.Success(invite, nil))
}

type AcceptInviteRequest struct {
	Token    string `json:"token" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *Handler) AcceptInvite(c *gin.Context) {
	var req AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	user, err := h.authService.AcceptInvite(c.Request.Context(), req.Token, req.Name, req.Password)
	if err != nil {
		if errors.Is(err, ErrInviteExpired) || errors.Is(err, ErrInviteNotPending) {
			c.JSON(http.StatusBadRequest, apierror.JSONResponse(
				apierror.New("INVITE_INVALID", err.Error(), nil),
			))
			return
		}
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("ACCEPT_INVITE_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(user, nil))
}
