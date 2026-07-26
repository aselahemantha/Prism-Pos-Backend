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
	GetSettings(storeID uuid.UUID) (*StoreSetting, error)
	UpsertSettings(settings *StoreSetting) error
	ListModules(storeID uuid.UUID) ([]StoreModule, error)
	UpsertModule(storeModule *StoreModule) error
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

func (r *gormRepository) GetSettings(storeID uuid.UUID) (*StoreSetting, error) {
	var settings StoreSetting
	err := r.db.First(&settings, "store_id = ?", storeID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm.ErrRecordNotFound
	}
	return &settings, err
}

func (r *gormRepository) UpsertSettings(settings *StoreSetting) error {
	var count int64
	err := r.db.Model(&StoreSetting{}).Where("store_id = ?", settings.StoreID).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return r.db.Model(&StoreSetting{}).Where("store_id = ?", settings.StoreID).Updates(settings).Error
	}
	return r.db.Create(settings).Error
}

func (r *gormRepository) ListModules(storeID uuid.UUID) ([]StoreModule, error) {
	var modules []StoreModule
	err := r.db.Where("store_id = ?", storeID).Find(&modules).Error
	return modules, err
}

func (r *gormRepository) UpsertModule(storeModule *StoreModule) error {
	var count int64
	err := r.db.Model(&StoreModule{}).
		Where("store_id = ? AND module_key = ?", storeModule.StoreID, storeModule.ModuleKey).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return r.db.Model(&StoreModule{}).
			Where("store_id = ? AND module_key = ?", storeModule.StoreID, storeModule.ModuleKey).
			Updates(map[string]interface{}{"is_active": storeModule.IsActive, "sync_version": storeModule.SyncVersion + 1}).Error
	}
	return r.db.Create(storeModule).Error
}
