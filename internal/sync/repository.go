package sync

import (
	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetDB() *gorm.DB
	WithTx(tx *gorm.DB) Repository

	// Auditing
	CreateAudit(audit *DeviceSyncAudit) error

	// Pull queries
	GetCategoriesSince(companyID uuid.UUID, lastVersion int64) ([]catalog.Category, error)
	GetProductsSince(companyID uuid.UUID, lastVersion int64) ([]catalog.Product, error)
	GetOverridesSince(storeID uuid.UUID, lastVersion int64) ([]catalog.ProductStoreOverride, error)
	GetInventorySince(storeID uuid.UUID, lastVersion int64) ([]inventory.Inventory, error)
	GetOrdersSince(storeID uuid.UUID, lastVersion int64) ([]order.Order, error)
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *gormRepository) WithTx(tx *gorm.DB) Repository {
	return &gormRepository{db: tx}
}

func (r *gormRepository) CreateAudit(audit *DeviceSyncAudit) error {
	return r.db.Create(audit).Error
}

func (r *gormRepository) GetCategoriesSince(companyID uuid.UUID, lastVersion int64) ([]catalog.Category, error) {
	var list []catalog.Category
	err := r.db.Unscoped().
		Where("company_id = ? AND sync_version > ?", companyID, lastVersion).
		Order("sync_version asc").
		Find(&list).Error
	return list, err
}

func (r *gormRepository) GetProductsSince(companyID uuid.UUID, lastVersion int64) ([]catalog.Product, error) {
	var list []catalog.Product
	err := r.db.Unscoped().
		Where("company_id = ? AND sync_version > ?", companyID, lastVersion).
		Order("sync_version asc").
		Find(&list).Error
	return list, err
}

func (r *gormRepository) GetOverridesSince(storeID uuid.UUID, lastVersion int64) ([]catalog.ProductStoreOverride, error) {
	var list []catalog.ProductStoreOverride
	err := r.db.Unscoped().
		Where("store_id = ? AND sync_version > ?", storeID, lastVersion).
		Order("sync_version asc").
		Find(&list).Error
	return list, err
}

func (r *gormRepository) GetInventorySince(storeID uuid.UUID, lastVersion int64) ([]inventory.Inventory, error) {
	var list []inventory.Inventory
	err := r.db.Unscoped().
		Where("store_id = ? AND sync_version > ?", storeID, lastVersion).
		Order("sync_version asc").
		Find(&list).Error
	return list, err
}

func (r *gormRepository) GetOrdersSince(storeID uuid.UUID, lastVersion int64) ([]order.Order, error) {
	var list []order.Order
	err := r.db.Unscoped().
		Preload("Items").
		Preload("Payments").
		Where("store_id = ? AND sync_version > ?", storeID, lastVersion).
		Order("sync_version asc").
		Find(&list).Error
	return list, err
}
