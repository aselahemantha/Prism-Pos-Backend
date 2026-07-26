package middleware

import (
	"net/http"

	"prism-pos/pkg/apierror"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RequireActiveModule validates if the specified module is enabled for the store in context
func RequireActiveModule(db *gorm.DB, moduleKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		storeIDRaw, exists := c.Get("store_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusBadRequest, apierror.JSONResponse(
				apierror.New("BAD_REQUEST", "Store scope required for this request", nil),
			))
			return
		}

		storeID := storeIDRaw.(uuid.UUID)

		var count int64
		err := db.Table("store_modules").
			Where("store_id = ? AND module_key = ? AND is_active = ?", storeID, moduleKey, true).
			Count(&count).Error

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
			return
		}

		// For backward compatibility: if a store has no module configurations at all,
		// default to allowing the "retail" module.
		if count == 0 && moduleKey == "retail" {
			var totalConfigs int64
			if err := db.Table("store_modules").Where("store_id = ?", storeID).Count(&totalConfigs).Error; err == nil && totalConfigs == 0 {
				c.Next()
				return
			}
		}

		if count == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, apierror.JSONResponse(
				apierror.New("MODULE_INACTIVE", "The required module '"+moduleKey+"' is not active for this store", nil),
			))
			return
		}

		c.Next()
	}
}
