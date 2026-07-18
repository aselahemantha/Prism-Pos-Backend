package auth

import (
	"gorm.io/gorm"
)

// SeedRolesAndPermissions populates standard permissions and roles idempotently
func SeedRolesAndPermissions(db *gorm.DB) error {
	// 1. Define standard permissions
	permissions := []Permission{
		{ID: "company:read", Description: "Read company details"},
		{ID: "company:write", Description: "Create/Modify company details"},
		{ID: "store:read", Description: "Read store details"},
		{ID: "store:write", Description: "Create/Modify store details"},
		{ID: "terminal:read", Description: "Read terminal details"},
		{ID: "terminal:write", Description: "Create/Modify terminal details"},
		{ID: "invite:create", Description: "Invite new users to store or company"},
		{ID: "product:read", Description: "Read product catalog and categories"},
		{ID: "product:write", Description: "Create/Modify product catalog and categories"},
		{ID: "inventory:read", Description: "Read store inventory level and movements"},
		{ID: "inventory:write", Description: "Adjust store inventory level and movements"},
		{ID: "order:read", Description: "Read orders and order details"},
		{ID: "order:write", Description: "Create, edit, pay, and void orders"},
		{ID: "sync:pull", Description: "Pull data from server for offline sync"},
		{ID: "sync:push", Description: "Push offline changes to server"},
		{ID: "crm:read", Description: "Read customer profile and loyalty points"},
		{ID: "crm:write", Description: "Create/Modify/Delete customer profile"},
		{ID: "settings:read", Description: "Read store settings"},
		{ID: "settings:write", Description: "Update store settings"},
		{ID: "report:read", Description: "Read sales, products, and inventory valuation reports"},
	}

	for _, p := range permissions {
		if err := db.Save(&p).Error; err != nil {
			return err
		}
	}

	// 2. Define standard Roles
	// Role 1: Company Admin (full access)
	var adminRole Role
	err := db.First(&adminRole, "name = ? AND company_id IS NULL", "Company Admin").Error
	if err != nil {
		adminRole = Role{
			Name:        "Company Admin",
			Description: "Administrator of the entire company and its stores",
		}
		if err := db.Create(&adminRole).Error; err != nil {
			return err
		}
	}
	// Link all permissions to Company Admin
	if err := db.Model(&adminRole).Association("Permissions").Replace(permissions); err != nil {
		return err
	}

	// Role 2: Store Manager (branch administrative access)
	var managerRole Role
	err = db.First(&managerRole, "name = ? AND company_id IS NULL", "Store Manager").Error
	if err != nil {
		managerRole = Role{
			Name:        "Store Manager",
			Description: "Manager of a specific branch/store location",
		}
		if err := db.Create(&managerRole).Error; err != nil {
			return err
		}
	}
	managerPermissions := []Permission{
		{ID: "store:read"},
		{ID: "terminal:read"},
		{ID: "terminal:write"},
		{ID: "invite:create"},
		{ID: "product:read"},
		{ID: "inventory:read"},
		{ID: "inventory:write"},
		{ID: "order:read"},
		{ID: "order:write"},
		{ID: "sync:pull"},
		{ID: "sync:push"},
		{ID: "crm:read"},
		{ID: "crm:write"},
		{ID: "settings:read"},
		{ID: "settings:write"},
		{ID: "report:read"},
	}
	if err := db.Model(&managerRole).Association("Permissions").Replace(managerPermissions); err != nil {
		return err
	}

	// Role 3: Cashier (branch POS operational access)
	var cashierRole Role
	err = db.First(&cashierRole, "name = ? AND company_id IS NULL", "Cashier").Error
	if err != nil {
		cashierRole = Role{
			Name:        "Cashier",
			Description: "Cashier operating point-of-sale terminals",
		}
		if err := db.Create(&cashierRole).Error; err != nil {
			return err
		}
	}
	cashierPermissions := []Permission{
		{ID: "store:read"},
		{ID: "terminal:read"},
		{ID: "product:read"},
		{ID: "inventory:read"},
		{ID: "order:read"},
		{ID: "order:write"},
		{ID: "sync:pull"},
		{ID: "sync:push"},
		{ID: "crm:read"},
		{ID: "crm:write"},
		{ID: "settings:read"},
	}
	if err := db.Model(&cashierRole).Association("Permissions").Replace(cashierPermissions); err != nil {
		return err
	}

	return nil
}
