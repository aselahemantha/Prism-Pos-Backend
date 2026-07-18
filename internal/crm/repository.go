package crm

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCustomerNotFound = errors.New("customer not found")
)

type Repository interface {
	Create(cust *Customer) error
	GetByID(id uuid.UUID) (*Customer, error)
	ListByCompany(companyID uuid.UUID, search string) ([]Customer, error)
	Update(cust *Customer) error
	Delete(id uuid.UUID) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(cust *Customer) error {
	return r.db.Create(cust).Error
}

func (r *gormRepository) GetByID(id uuid.UUID) (*Customer, error) {
	var cust Customer
	err := r.db.First(&cust, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCustomerNotFound
	}
	return &cust, err
}

func (r *gormRepository) ListByCompany(companyID uuid.UUID, search string) ([]Customer, error) {
	var list []Customer
	q := r.db.Where("company_id = ?", companyID)
	if search != "" {
		likePattern := "%" + search + "%"
		q = q.Where("name LIKE ? OR email LIKE ? OR phone LIKE ?", likePattern, likePattern, likePattern)
	}
	err := q.Find(&list).Error
	return list, err
}

func (r *gormRepository) Update(cust *Customer) error {
	return r.db.Save(cust).Error
}

func (r *gormRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Customer{}, "id = ?", id).Error
}
