package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"prism-pos/internal/company"
	"prism-pos/internal/platform/config"
	"prism-pos/internal/store"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInviteExpired      = errors.New("invite has expired")
	ErrInviteNotPending   = errors.New("invite is no longer pending")
)

type Service interface {
	RegisterCompany(ctx context.Context, compName, storeName, userName, email, password string) (*company.Company, *store.Store, *User, error)
	Login(ctx context.Context, email, password string) (string, string, error)
	RotateTokens(ctx context.Context, refreshToken string) (string, string, error)
	Logout(ctx context.Context, refreshToken string) error
	CreateInvite(ctx context.Context, compID uuid.UUID, storeID *uuid.UUID, email string, roleID uuid.UUID) (*UserInvite, error)
	AcceptInvite(ctx context.Context, token, name, password string) (*User, error)
}

type authService struct {
	cfg          *config.Config
	authRepo     Repository
	db           *gorm.DB
	sessionStore *SessionStore
}

func NewService(cfg *config.Config, authRepo Repository, db *gorm.DB, sessionStore *SessionStore) Service {
	return &authService{
		cfg:          cfg,
		authRepo:     authRepo,
		db:           db,
		sessionStore: sessionStore,
	}
}

func (s *authService) RegisterCompany(ctx context.Context, compName, storeName, userName, email, password string) (*company.Company, *store.Store, *User, error) {
	var comp company.Company
	var st store.Store
	var u User

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 1. Create Company
		comp = company.Company{
			Name:   compName,
			Status: "active",
		}
		if err := tx.Create(&comp).Error; err != nil {
			return fmt.Errorf("failed to create company: %w", err)
		}

		// 2. Create Store
		st = store.Store{
			CompanyID: comp.ID,
			Name:      storeName,
			Status:    "active",
		}
		if err := tx.Create(&st).Error; err != nil {
			return fmt.Errorf("failed to create store: %w", err)
		}

		// 3. Find Role "Company Admin"
		var role Role
		if err := tx.Preload("Permissions").First(&role, "name = ? AND (company_id IS NULL OR company_id = ?)", "Company Admin", comp.ID).Error; err != nil {
			return fmt.Errorf("failed to find Company Admin role: %w", err)
		}

		// 4. Hash Password
		passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		// 5. Create User (unscoped StoreID for company admin)
		u = User{
			CompanyID:    comp.ID,
			StoreID:      nil,
			Name:         userName,
			Email:        email,
			PasswordHash: string(passHash),
			Status:       "active",
			RoleID:       role.ID,
		}
		if err := tx.Create(&u).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, nil, nil, err
	}

	// Fetch full user with role and permissions preloaded
	userWithRole, err := s.authRepo.GetUserByID(u.ID)
	if err != nil {
		return nil, nil, nil, err
	}

	return &comp, &st, userWithRole, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, string, error) {
	u, err := s.authRepo.GetUserByEmail(email)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", "", ErrInvalidCredentials
	}

	if u.Status != "active" {
		return "", "", errors.New("user account is inactive")
	}

	// Gather permissions
	perms := make([]string, len(u.Role.Permissions))
	for i, p := range u.Role.Permissions {
		perms[i] = p.ID
	}

	// Generate Access Token
	accessTTL := time.Duration(s.cfg.JWTAccessTTLMinutes) * time.Minute
	accessToken, err := GenerateAccessToken(u.ID, u.CompanyID, u.StoreID, u.Role.Name, perms, s.cfg.JWTSecret, accessTTL)
	if err != nil {
		return "", "", err
	}

	// Generate Refresh Token
	refreshTTL := time.Duration(s.cfg.JWTRefreshTTLDays) * 24 * time.Hour
	refreshToken, jti, err := GenerateRefreshToken(u.ID, s.cfg.JWTSecret, refreshTTL)
	if err != nil {
		return "", "", err
	}

	// Store Refresh JTI in Redis
	if err := s.sessionStore.CreateSession(ctx, jti, u.ID.String(), refreshTTL); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *authService) RotateTokens(ctx context.Context, refreshTokenStr string) (string, string, error) {
	claims, err := ParseRefreshToken(refreshTokenStr, s.cfg.JWTSecret)
	if err != nil {
		return "", "", err
	}

	// Validate JTI session in Redis
	userIDStr, err := s.sessionStore.ValidateSession(ctx, claims.ID)
	if err != nil {
		return "", "", errors.New("refresh token is invalid or revoked")
	}

	// Invalidate the old refresh session (delete it)
	_ = s.sessionStore.InvalidateSession(ctx, claims.ID)

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return "", "", err
	}

	u, err := s.authRepo.GetUserByID(userID)
	if err != nil {
		return "", "", err
	}

	if u.Status != "active" {
		return "", "", errors.New("user account is inactive")
	}

	// Gather permissions
	perms := make([]string, len(u.Role.Permissions))
	for i, p := range u.Role.Permissions {
		perms[i] = p.ID
	}

	// Generate new access token
	accessTTL := time.Duration(s.cfg.JWTAccessTTLMinutes) * time.Minute
	newAccessToken, err := GenerateAccessToken(u.ID, u.CompanyID, u.StoreID, u.Role.Name, perms, s.cfg.JWTSecret, accessTTL)
	if err != nil {
		return "", "", err
	}

	// Generate new refresh token (token rotation)
	refreshTTL := time.Duration(s.cfg.JWTRefreshTTLDays) * 24 * time.Hour
	newRefreshToken, newJti, err := GenerateRefreshToken(u.ID, s.cfg.JWTSecret, refreshTTL)
	if err != nil {
		return "", "", err
	}

	// Store new Refresh JTI in Redis
	if err := s.sessionStore.CreateSession(ctx, newJti, u.ID.String(), refreshTTL); err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}

func (s *authService) Logout(ctx context.Context, refreshTokenStr string) error {
	claims, err := ParseRefreshToken(refreshTokenStr, s.cfg.JWTSecret)
	if err != nil {
		return err
	}

	return s.sessionStore.InvalidateSession(ctx, claims.ID)
}

func (s *authService) CreateInvite(ctx context.Context, compID uuid.UUID, storeID *uuid.UUID, email string, roleID uuid.UUID) (*UserInvite, error) {
	// Verify role exists
	_, err := s.authRepo.GetRoleByID(roleID)
	if err != nil {
		return nil, fmt.Errorf("role does not exist: %w", err)
	}

	// Generate random invite token
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(b)

	invite := &UserInvite{
		CompanyID: compID,
		StoreID:   storeID,
		Email:     email,
		RoleID:    roleID,
		Token:     token,
		Status:    "pending",
		ExpiresAt: time.Now().Add(48 * time.Hour), // Expire in 48 hours
	}

	if err := s.authRepo.CreateInvite(invite); err != nil {
		return nil, err
	}

	return invite, nil
}

func (s *authService) AcceptInvite(ctx context.Context, token, name, password string) (*User, error) {
	invite, err := s.authRepo.GetInviteByToken(token)
	if err != nil {
		return nil, err
	}

	if invite.Status != "pending" {
		return nil, ErrInviteNotPending
	}

	if time.Now().After(invite.ExpiresAt) {
		invite.Status = "expired"
		_ = s.authRepo.UpdateInvite(invite)
		return nil, ErrInviteExpired
	}

	var user *User
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Create User
		passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		user = &User{
			CompanyID:    invite.CompanyID,
			StoreID:      invite.StoreID,
			Name:         name,
			Email:        invite.Email,
			PasswordHash: string(passHash),
			Status:       "active",
			RoleID:       invite.RoleID,
		}

		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// Update invite status
		invite.Status = "accepted"
		if err := tx.Save(invite).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Return user with preloaded role and permissions
	return s.authRepo.GetUserByID(user.ID)
}
