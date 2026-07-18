package crm

import (
	"prism-pos/internal/core/common"

	"github.com/google/uuid"
)

type Customer struct {
	common.BaseModel
	CompanyID     uuid.UUID `gorm:"type:uuid;index;not null" json:"company_id"`
	Name          string    `gorm:"size:255;not null" json:"name"`
	Email         string    `gorm:"size:255;index" json:"email,omitempty"`
	Phone         string    `gorm:"size:50;index" json:"phone,omitempty"`
	LoyaltyPoints int       `gorm:"default:0;not null" json:"loyalty_points"`
	LoyaltyTier   string    `gorm:"size:50;default:'BRONZE';not null" json:"loyalty_tier"` // BRONZE, SILVER, GOLD
}
