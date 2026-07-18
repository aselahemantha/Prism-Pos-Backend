package terminal

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrTerminalNotFound = errors.New("terminal not found")
)

type Repository interface {
	Create(t *Terminal) error
	GetByID(id uuid.UUID) (*Terminal, error)
	ListByStore(storeID uuid.UUID) ([]Terminal, error)
	Update(t *Terminal) error
	Delete(id uuid.UUID) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(t *Terminal) error {
	return r.db.Create(t).Error
}

func (r *gormRepository) GetByID(id uuid.UUID) (*Terminal, error) {
	var t Terminal
	err := r.db.First(&t, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTerminalNotFound
	}
	return &t, err
}

func (r *gormRepository) ListByStore(storeID uuid.UUID) ([]Terminal, error) {
	var terminals []Terminal
	err := r.db.Where("store_id = ?", storeID).Find(&terminals).Error
	return terminals, err
}

func (r *gormRepository) Update(t *Terminal) error {
	return r.db.Save(t).Error
}

func (r *gormRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&Terminal{}, "id = ?", id).Error
}
