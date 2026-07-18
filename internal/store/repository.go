package store

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrStoreNotFound = errors.New("store not found")
)

type Repository interface {
	Create(st *Store) error
	GetByID(id uuid.UUID) (*Store, error)
	ListByCompany(companyID uuid.UUID) ([]Store, error)
	Update(st *Store) error
	Delete(id uuid.UUID) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(st *Store) error {
	return r.db.Create(st).Error
}

func (r *gormRepository) GetByID(id uuid.UUID) (*Store, error) {
	var st Store
	err := r.db.First(&st, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrStoreNotFound
	}
	return &st, err
}

func (r *gormRepository) ListByCompany(companyID uuid.UUID) ([]Store, error) {
	var stores []Store
	err := r.db.Where("company_id = ?", companyID).Find(&stores).Error
	return stores, err
}

func (r *gormRepository) Update(st *Store) error {
	return r.db.Save(st).Error
}

func (r *gormRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Store{}, "id = ?", id).Error
}
