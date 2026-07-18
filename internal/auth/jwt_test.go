package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTGenerationAndParsing(t *testing.T) {
	secret := "test_secret_key_should_be_long"
	userID := uuid.New()
	companyID := uuid.New()
	storeID := uuid.New()
	role := "Company Admin"
	permissions := []string{"store:read", "store:write"}

	t.Run("Generate and parse valid Access Token", func(t *testing.T) {
		tokenStr, err := GenerateAccessToken(userID, companyID, &storeID, role, permissions, secret, 1*time.Minute)
		if err != nil {
			t.Fatalf("failed to generate access token: %v", err)
		}

		claims, err := ParseAccessToken(tokenStr, secret)
		if err != nil {
			t.Fatalf("failed to parse access token: %v", err)
		}

		if claims.UserID != userID {
			t.Errorf("expected userID %s, got %s", userID, claims.UserID)
		}
		if claims.CompanyID != companyID {
			t.Errorf("expected companyID %s, got %s", companyID, claims.CompanyID)
		}
		if claims.StoreID == nil || *claims.StoreID != storeID {
			t.Errorf("expected storeID %s, got %v", storeID, claims.StoreID)
		}
		if claims.Role != role {
			t.Errorf("expected role %s, got %s", role, claims.Role)
		}
		if len(claims.Permissions) != 2 || claims.Permissions[0] != "store:read" {
			t.Errorf("expected permissions [store:read store:write], got %v", claims.Permissions)
		}
	})

	t.Run("Generate and parse valid Refresh Token", func(t *testing.T) {
		tokenStr, jti, err := GenerateRefreshToken(userID, secret, 5*time.Minute)
		if err != nil {
			t.Fatalf("failed to generate refresh token: %v", err)
		}

		if jti == "" {
			t.Fatal("expected non-empty JTI")
		}

		claims, err := ParseRefreshToken(tokenStr, secret)
		if err != nil {
			t.Fatalf("failed to parse refresh token: %v", err)
		}

		if claims.UserID != userID {
			t.Errorf("expected userID %s, got %s", userID, claims.UserID)
		}
		if claims.ID != jti {
			t.Errorf("expected JTI %s, got %s", jti, claims.ID)
		}
	})

	t.Run("Parse token with invalid secret", func(t *testing.T) {
		tokenStr, _ := GenerateAccessToken(userID, companyID, &storeID, role, permissions, secret, 1*time.Minute)
		_, err := ParseAccessToken(tokenStr, "wrong_secret")
		if err == nil {
			t.Error("expected error parsing token with wrong secret, got nil")
		}
	})

	t.Run("Parse expired token", func(t *testing.T) {
		tokenStr, _ := GenerateAccessToken(userID, companyID, &storeID, role, permissions, secret, -1*time.Second)
		_, err := ParseAccessToken(tokenStr, secret)
		if err == nil {
			t.Error("expected error parsing expired token, got nil")
		}
		if err != ErrExpiredToken {
			t.Errorf("expected ErrExpiredToken, got %v", err)
		}
	})
}
