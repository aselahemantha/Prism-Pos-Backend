package sync

import (
	"net/http"
	"strconv"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	syncService Service
}

func NewHandler(syncService Service) *Handler {
	return &Handler{syncService: syncService}
}

func (h *Handler) Pull(c *gin.Context) {
	companyIDRaw, exists := c.Get("company_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	companyID := companyIDRaw.(uuid.UUID)

	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope (store_id) is required", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	terminalIDStr := c.GetHeader("X-Terminal-ID")
	if terminalIDStr == "" {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "X-Terminal-ID header is required", nil),
		))
		return
	}
	terminalID, err := uuid.Parse(terminalIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid X-Terminal-ID format", nil),
		))
		return
	}

	lastVersionStr := c.Query("last_sync_version")
	var lastVersion int64
	if lastVersionStr != "" {
		parsed, err := strconv.ParseInt(lastVersionStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, apierror.JSONResponse(
				apierror.New("BAD_REQUEST", "Invalid last_sync_version query parameter", nil),
			))
			return
		}
		lastVersion = parsed
	}

	res, err := h.syncService.Pull(storeID, companyID, terminalID, lastVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("SYNC_PULL_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(res, nil))
}

func (h *Handler) Push(c *gin.Context) {
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
		return
	}
	userID := userIDRaw.(uuid.UUID)

	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope (store_id) is required", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	terminalIDStr := c.GetHeader("X-Terminal-ID")
	if terminalIDStr == "" {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "X-Terminal-ID header is required", nil),
		))
		return
	}
	terminalID, err := uuid.Parse(terminalIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Invalid X-Terminal-ID format", nil),
		))
		return
	}

	var req PushRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("VALIDATION_ERROR", "Validation failed", err.Error()),
		))
		return
	}

	recordsPushed, err := h.syncService.Push(storeID, userID, terminalID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(
			apierror.New("SYNC_PUSH_FAILED", err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, response.Success(gin.H{
		"processed_records": recordsPushed,
		"status":            "success",
	}, nil))
}
