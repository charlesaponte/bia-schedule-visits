package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserEntity represents the domain entity for User
// This is the business logic representation, separate from the database model
type UserEntity struct {
	ID        int
	UUID      uuid.UUID
	Email     string
	Name      string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
	CreatedBy *string
	UpdatedBy *string
	DeletedBy *string
}
