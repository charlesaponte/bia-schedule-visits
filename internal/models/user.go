package models

import (
	"github.com/biaenergy/bia-commons-go/orm/crud"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/jinzhu/copier"
)

// UserModel represents the database model for User
// Implements the crud.Model interface for generic CRUD operations
type UserModel struct {
	crud.DefaultModel // Includes: ID, UUID, CreatedAt, UpdatedAt, DeletedAt, CreatedBy, UpdatedBy, DeletedBy

	Email  string `gorm:"uniqueIndex;not null"`
	Name   string `gorm:"not null"`
	Active bool   `gorm:"default:true"`
}

// TableName specifies the table name for the UserModel
func (UserModel) TableName() string {
	return "users"
}

// FromDomain converts a UserEntity (domain) to UserModel (database)
func (m *UserModel) FromDomain(entity entities.UserEntity) {
	_ = copier.Copy(m, &entity)
}

// ToDomain converts UserModel (database) to UserEntity (domain)
func (m *UserModel) ToDomain() entities.UserEntity {
	var entity entities.UserEntity
	_ = copier.Copy(&entity, m)
	return entity
}
