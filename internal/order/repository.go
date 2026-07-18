package order

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrOrderNotFound = errors.New("order not found")
)

type Repository interface {
	GetDB() *gorm.DB
	WithTx(tx *gorm.DB) Repository

	CreateOrder(ord *Order) error
	GetOrder(id uuid.UUID) (*Order, error)
	GetOrderWithItemsAndPayments(id uuid.UUID) (*Order, error)
	UpdateOrder(ord *Order) error
	ListOrders(storeID uuid.UUID, status string) ([]Order, error)
	ListParkedOrders(storeID uuid.UUID) ([]Order, error)

	CreatePayment(pay *Payment) error
	ListPaymentsForOrder(orderID uuid.UUID) ([]Payment, error)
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

func (r *gormRepository) CreateOrder(ord *Order) error {
	return r.db.Create(ord).Error
}

func (r *gormRepository) GetOrder(id uuid.UUID) (*Order, error) {
	var ord Order
	err := r.db.First(&ord, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}
	return &ord, err
}

func (r *gormRepository) GetOrderWithItemsAndPayments(id uuid.UUID) (*Order, error) {
	var ord Order
	err := r.db.Preload("Items").Preload("Payments").First(&ord, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}
	return &ord, err
}

func (r *gormRepository) UpdateOrder(ord *Order) error {
	// GORM Save updates all fields, but we should make sure we save the associations inside a transaction where needed.
	// Saving the root model:
	return r.db.Save(ord).Error
}

func (r *gormRepository) ListOrders(storeID uuid.UUID, status string) ([]Order, error) {
	var list []Order
	q := r.db.Where("store_id = ?", storeID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *gormRepository) ListParkedOrders(storeID uuid.UUID) ([]Order, error) {
	var list []Order
	err := r.db.Preload("Items").Where("store_id = ? AND status = ?", storeID, StatusParked).Order("updated_at desc").Find(&list).Error
	return list, err
}

func (r *gormRepository) CreatePayment(pay *Payment) error {
	return r.db.Create(pay).Error
}

func (r *gormRepository) ListPaymentsForOrder(orderID uuid.UUID) ([]Payment, error) {
	var list []Payment
	err := r.db.Where("order_id = ?", orderID).Order("created_at asc").Find(&list).Error
	return list, err
}
