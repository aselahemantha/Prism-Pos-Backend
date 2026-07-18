package auth

import (
	"errors"
	"net/http"
	"strings"

	"prism-pos/internal/platform/config"
	"prism-pos/pkg/apierror"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuthMiddleware authenticates requests using bearer JWT tokens
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apierror.JSONResponse(
				apierror.New("UNAUTHORIZED", "Invalid authorization header format", nil),
			))
			return
		}

		claims, err := ParseAccessToken(parts[1], cfg.JWTSecret)
		if err != nil {
			if errors.Is(err, ErrExpiredToken) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, apierror.JSONResponse(
					apierror.New("TOKEN_EXPIRED", "Access token has expired", nil),
				))
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
			return
		}

		// Store user context in gin context
		c.Set("user_id", claims.UserID)
		c.Set("company_id", claims.CompanyID)
		if claims.StoreID != nil {
			c.Set("token_store_id", *claims.StoreID)
		} else {
			c.Set("token_store_id", uuid.Nil)
		}
		c.Set("role", claims.Role)
		c.Set("permissions", claims.Permissions)

		c.Next()
	}
}

// StoreIDMiddleware extracts and validates store scope for the request
func StoreIDMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		companyIDRaw, exists := c.Get("company_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apierror.JSONResponse(apierror.ErrUnauthorized))
			return
		}
		companyID := companyIDRaw.(uuid.UUID)

		tokenStoreIDRaw, exists := c.Get("token_store_id")
		tokenStoreID := uuid.Nil
		if exists {
			tokenStoreID = tokenStoreIDRaw.(uuid.UUID)
		}

		var activeStoreID uuid.UUID

		// 1. If store scope is bound to the token (e.g. Cashier, Store Manager), enforce it
		if tokenStoreID != uuid.Nil {
			activeStoreID = tokenStoreID
		} else {
			// 2. If unscoped (e.g. Company Admin), extract store scope from X-Store-ID header or store_id query param
			storeIDStr := c.GetHeader("X-Store-ID")
			if storeIDStr == "" {
				storeIDStr = c.Query("store_id")
			}

			if storeIDStr != "" {
				parsedStoreID, err := uuid.Parse(storeIDStr)
				if err != nil {
					c.AbortWithStatusJSON(http.StatusBadRequest, apierror.JSONResponse(
						apierror.New("BAD_REQUEST", "Invalid store ID format", nil),
					))
					return
				}

				// Validate that store belongs to the user's company
				var count int64
				err = db.Table("stores").
					Where("id = ? AND company_id = ? AND deleted_at IS NULL", parsedStoreID, companyID).
					Count(&count).Error
				if err != nil {
					c.AbortWithStatusJSON(http.StatusInternalServerError, apierror.JSONResponse(apierror.ErrInternalServer))
					return
				}

				if count == 0 {
					c.AbortWithStatusJSON(http.StatusForbidden, apierror.JSONResponse(
						apierror.New("FORBIDDEN", "Access to the specified store is denied", nil),
					))
					return
				}

				activeStoreID = parsedStoreID
			}
		}

		// Set store_id in context if we resolved one
		if activeStoreID != uuid.Nil {
			c.Set("store_id", activeStoreID)
		}

		c.Next()
	}
}

// RequirePermissions enforces role-based permissions access control
func RequirePermissions(perms ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userPermsRaw, exists := c.Get("permissions")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
			return
		}

		userPerms := userPermsRaw.([]string)
		permMap := make(map[string]bool)
		for _, p := range userPerms {
			permMap[p] = true
		}

		for _, p := range perms {
			if !permMap[p] {
				c.AbortWithStatusJSON(http.StatusForbidden, apierror.JSONResponse(apierror.ErrForbidden))
				return
			}
		}

		c.Next()
	}
}
