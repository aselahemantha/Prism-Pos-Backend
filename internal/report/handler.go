package report

import (
	"net/http"
	"strconv"
	"time"

	"prism-pos/pkg/apierror"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	reportService Service
}

func NewHandler(reportService Service) *Handler {
	return &Handler{reportService: reportService}
}

func (h *Handler) GetDailySales(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for reports", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	now := time.Now()
	defaultStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	defaultEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())

	start := parseTime(c.Query("start_date"), false, defaultStart)
	end := parseTime(c.Query("end_date"), true, defaultEnd)

	summary, err := h.reportService.GetDailySales(storeID, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(summary, nil))
}

func (h *Handler) GetTopProducts(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for reports", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	now := time.Now()
	// Default to last 30 days for top products report
	defaultStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -30)
	defaultEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())

	start := parseTime(c.Query("start_date"), false, defaultStart)
	end := parseTime(c.Query("end_date"), true, defaultEnd)

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 {
			limit = val
		}
	}

	summary, err := h.reportService.GetTopProducts(storeID, start, end, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(summary, nil))
}

func (h *Handler) GetInventoryValuation(c *gin.Context) {
	storeIDRaw, exists := c.Get("store_id")
	if !exists {
		c.JSON(http.StatusBadRequest, apierror.JSONResponse(
			apierror.New("BAD_REQUEST", "Store scope is required for reports", nil),
		))
		return
	}
	storeID := storeIDRaw.(uuid.UUID)

	summary, err := h.reportService.GetInventoryValuation(storeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
		return
	}

	c.JSON(http.StatusOK, response.Success(summary, nil))
}

func parseTime(param string, isEnd bool, defaultTime time.Time) time.Time {
	if param == "" {
		return defaultTime
	}
	t, err := time.Parse(time.RFC3339, param)
	if err == nil {
		return t
	}
	t, err = time.Parse("2006-01-02", param)
	if err == nil {
		if isEnd {
			return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, defaultTime.Location())
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, defaultTime.Location())
	}
	return defaultTime
}
