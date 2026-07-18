package inventory

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInventoryNotFound = errors.New("inventory record not found")
)

type Repository interface {
	GetDB() *gorm.DB
	WithTx(tx *gorm.DB) Repository

	CreateInventory(inv *Inventory) error
	GetInventory(storeID uuid.UUID, productID uuid.UUID) (*Inventory, error)
	UpdateInventory(inv *Inventory) error
	ListInventoryByStore(storeID uuid.UUID) ([]Inventory, error)

	CreateStockMovement(move *StockMovement) error
	ListStockMovementsByStore(storeID uuid.UUID) ([]StockMovement, error)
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

func (r *gormRepository) CreateInventory(inv *Inventory) error {
	return r.db.Create(inv).Error
}

func (r *gormRepository) GetInventory(storeID uuid.UUID, productID uuid.UUID) (*Inventory, error) {
	var inv Inventory
	err := r.db.First(&inv, "store_id = ? AND product_id = ?", storeID, productID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInventoryNotFound
	}
	return &inv, err
}

func (r *gormRepository) UpdateInventory(inv *Inventory) error {
	return r.db.Save(inv).Error
}

func (r *gormRepository) ListInventoryByStore(storeID uuid.UUID) ([]Inventory, error) {
	var list []Inventory
	err := r.db.Where("store_id = ?", storeID).Find(&list).Error
	return list, err
}

func (r *gormRepository) CreateStockMovement(move *StockMovement) error {
	return r.db.Create(move).Error
}

func (r *gormRepository) ListStockMovementsByStore(storeID uuid.UUID) ([]StockMovement, error) {
	var movements []StockMovement
	err := r.db.Where("store_id = ?", storeID).Order("created_at desc").Find(&movements).Error
	return movements, err
}
