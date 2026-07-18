package middleware

import (
	"time"

	"prism-pos/internal/platform/logger"

	"github.com/gin-gonic/gin"
)

// RequestLogger middleware logs details of each incoming HTTP request using zerolog
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		clientIP := c.ClientIP()

		if raw != "" {
			path = path + "?" + raw
		}

		reqID, _ := c.Get("RequestID")

		if status >= 500 {
			logger.Warn("[%s] %s %s | status: %d | IP: %s | latency: %s | req_id: %v",
				method, path, c.Errors.String(), status, clientIP, latency, reqID)
		} else {
			logger.Info("[%s] %s | status: %d | IP: %s | latency: %s | req_id: %v",
				method, path, status, clientIP, latency, reqID)
		}
	}
}
