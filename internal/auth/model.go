package auth

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents an operator, manager, or cashier in the system
type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID    uuid.UUID      `gorm:"type:uuid;index;not null" json:"company_id"`
	StoreID      *uuid.UUID     `gorm:"type:uuid;index" json:"store_id,omitempty"` // Nullable for company-level admins
	Name         string         `gorm:"size:255;not null" json:"name"`
	Email        string         `gorm:"size:255;uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Status       string         `gorm:"size:50;default:'active'" json:"status"`
	RoleID       uuid.UUID      `gorm:"type:uuid;index;not null" json:"role_id"`
	Role         Role           `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		u.ID = id
	}
	return nil
}

// Role defines a set of permissions for authorization
type Role struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID   *uuid.UUID     `gorm:"type:uuid;index" json:"company_id,omitempty"` // Null for system-wide roles
	Name        string         `gorm:"size:100;not null" json:"name"`
	Description string         `gorm:"size:255" json:"description"`
	Permissions []Permission   `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		r.ID = id
	}
	return nil
}

// Permission defines a granular action that can be authorized
type Permission struct {
	ID          string    `gorm:"size:100;primaryKey" json:"id"` // e.g. "stores:create"
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserInvite represents an invitation for staff to register
type UserInvite struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID uuid.UUID  `gorm:"type:uuid;index;not null" json:"company_id"`
	StoreID   *uuid.UUID `gorm:"type:uuid;index" json:"store_id,omitempty"`
	Email     string     `gorm:"size:255;index;not null" json:"email"`
	RoleID    uuid.UUID  `gorm:"type:uuid;not null" json:"role_id"`
	Token     string     `gorm:"size:100;uniqueIndex;not null" json:"token"`
	Status    string     `gorm:"size:50;default:'pending'" json:"status"` // pending, accepted, expired
	ExpiresAt time.Time  `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (ui *UserInvite) BeforeCreate(tx *gorm.DB) error {
	if ui.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		ui.ID = id
	}
	return nil
}
