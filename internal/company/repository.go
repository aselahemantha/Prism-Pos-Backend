package company

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCompanyNotFound = errors.New("company not found")
)

type Repository interface {
	Create(comp *Company) error
	GetByID(id uuid.UUID) (*Company, error)
	List() ([]Company, error)
	Update(comp *Company) error
	Delete(id uuid.UUID) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(comp *Company) error {
	return r.db.Create(comp).Error
}

func (r *gormRepository) GetByID(id uuid.UUID) (*Company, error) {
	var comp Company
	err := r.db.First(&comp, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCompanyNotFound
	}
	return &comp, err
}

func (r *gormRepository) List() ([]Company, error) {
	var comps []Company
	err := r.db.Find(&comps).Error
	return comps, err
}

func (r *gormRepository) Update(comp *Company) error {
	return r.db.Save(comp).Error
}

func (r *gormRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Company{}, "id = ?", id).Error
}
