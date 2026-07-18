package auth

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrRoleNotFound   = errors.New("role not found")
	ErrInviteNotFound = errors.New("invite not found")
)

type Repository interface {
	CreateUser(user *User) error
	GetUserByID(id uuid.UUID) (*User, error)
	GetUserByEmail(email string) (*User, error)
	UpdateUser(user *User) error

	CreateRole(role *Role) error
	GetRoleByID(id uuid.UUID) (*Role, error)
	GetRoleByName(companyID *uuid.UUID, name string) (*Role, error)

	CreatePermission(permission *Permission) error
	GetPermissionsByIDs(ids []string) ([]Permission, error)

	CreateInvite(invite *UserInvite) error
	GetInviteByToken(token string) (*UserInvite, error)
	UpdateInvite(invite *UserInvite) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) CreateUser(user *User) error {
	return r.db.Create(user).Error
}

func (r *gormRepository) GetUserByID(id uuid.UUID) (*User, error) {
	var user User
	err := r.db.Preload("Role.Permissions").First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

func (r *gormRepository) GetUserByEmail(email string) (*User, error) {
	var user User
	err := r.db.Preload("Role.Permissions").First(&user, "email = ?", email).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return &user, err
}

func (r *gormRepository) UpdateUser(user *User) error {
	return r.db.Save(user).Error
}

func (r *gormRepository) CreateRole(role *Role) error {
	return r.db.Create(role).Error
}

func (r *gormRepository) GetRoleByID(id uuid.UUID) (*Role, error) {
	var role Role
	err := r.db.Preload("Permissions").First(&role, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRoleNotFound
	}
	return &role, err
}

func (r *gormRepository) GetRoleByName(companyID *uuid.UUID, name string) (*Role, error) {
	var role Role
	query := r.db.Preload("Permissions").Where("name = ?", name)
	if companyID != nil {
		query = query.Where("company_id = ? OR company_id IS NULL", *companyID)
	} else {
		query = query.Where("company_id IS NULL")
	}

	err := query.First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRoleNotFound
	}
	return &role, err
}

func (r *gormRepository) CreatePermission(permission *Permission) error {
	return r.db.Save(permission).Error
}

func (r *gormRepository) GetPermissionsByIDs(ids []string) ([]Permission, error) {
	var permissions []Permission
	err := r.db.Where("id IN ?", ids).Find(&permissions).Error
	return permissions, err
}

func (r *gormRepository) CreateInvite(invite *UserInvite) error {
	return r.db.Create(invite).Error
}

func (r *gormRepository) GetInviteByToken(token string) (*UserInvite, error) {
	var invite UserInvite
	err := r.db.First(&invite, "token = ?", token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInviteNotFound
	}
	return &invite, err
}

func (r *gormRepository) UpdateInvite(invite *UserInvite) error {
	return r.db.Save(invite).Error
}
