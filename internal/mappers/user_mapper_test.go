package mappers

import (
	"testing"
	"time"

	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/request"
	internalErrors "github.com/biaenergy/bia-go-template-mvc/internal/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestRequestToEntity(t *testing.T) {
	// Arrange
	req := request.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}

	// Act
	entity := RequestToEntity(req)

	// Assert
	assert.Equal(t, req.Email, entity.Email)
	assert.Equal(t, req.Name, entity.Name)
	assert.True(t, entity.Active) // Default value
}

func TestEntityToResponse(t *testing.T) {
	// Arrange
	now := time.Now()
	testUUID := uuid.New()
	entity := entities.UserEntity{
		ID:        1,
		UUID:      testUUID,
		Email:     "test@example.com",
		Name:      "Test User",
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: gorm.DeletedAt{},
	}

	// Act
	response := EntityToResponse(entity)

	// Assert
	assert.Equal(t, uint64(entity.ID), response.ID)
	assert.Equal(t, entity.Email, response.Email)
	assert.Equal(t, entity.Name, response.Name)
	assert.Equal(t, entity.Active, response.Active)
	assert.Equal(t, entity.CreatedAt, response.CreatedAt)
}

func TestUpdateRequestToEntity(t *testing.T) {
	// Arrange
	now := time.Now()
	testUUID := uuid.New()
	existingEntity := entities.UserEntity{
		ID:        1,
		UUID:      testUUID,
		Email:     "old@example.com",
		Name:      "Old Name",
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	newName := "New Name"
	active := false
	req := request.UpdateUserRequest{
		Name:   newName,
		Active: &active,
	}

	// Act
	updatedEntity := UpdateRequestToEntity(existingEntity, req)

	// Assert
	assert.Equal(t, existingEntity.ID, updatedEntity.ID)
	assert.Equal(t, existingEntity.UUID, updatedEntity.UUID)
	assert.Equal(t, existingEntity.Email, updatedEntity.Email) // Email should not change
	assert.Equal(t, newName, updatedEntity.Name)
	assert.Equal(t, active, updatedEntity.Active)
}

func TestUpdateRequestToEntity_EmptyName(t *testing.T) {
	// Arrange
	existingEntity := entities.UserEntity{
		ID:     1,
		Email:  "test@example.com",
		Name:   "Original Name",
		Active: true,
	}

	req := request.UpdateUserRequest{
		Name: "", // Empty name should not update
	}

	// Act
	updatedEntity := UpdateRequestToEntity(existingEntity, req)

	// Assert
	assert.Equal(t, "Original Name", updatedEntity.Name) // Name should remain unchanged
}

func TestUpdateRequestToEntity_NilActive(t *testing.T) {
	// Arrange
	existingEntity := entities.UserEntity{
		ID:     1,
		Email:  "test@example.com",
		Name:   "Test User",
		Active: true,
	}

	req := request.UpdateUserRequest{
		Name:   "Updated Name",
		Active: nil, // Nil active should not update
	}

	// Act
	updatedEntity := UpdateRequestToEntity(existingEntity, req)

	// Assert
	assert.True(t, updatedEntity.Active) // Active should remain unchanged
	assert.Equal(t, "Updated Name", updatedEntity.Name)
}

func TestMapAPIError_UserNotFound(t *testing.T) {
	// Act
	apiError := MapAPIError(internalErrors.ErrUserNotFound)

	// Assert
	assert.Equal(t, 404, apiError.Status)
	assert.Contains(t, apiError.Message, "not found")
}

func TestMapAPIError_UserEmailExists(t *testing.T) {
	// Act
	apiError := MapAPIError(internalErrors.ErrUserEmailExists)

	// Assert
	assert.Equal(t, 400, apiError.Status)
	assert.Contains(t, apiError.Message, "already exists")
}

func TestMapAPIError_UnknownError(t *testing.T) {
	// Arrange
	unknownErr := assert.AnError

	// Act
	apiError := MapAPIError(unknownErr)

	// Assert
	assert.Equal(t, 500, apiError.Status)
	assert.Contains(t, apiError.Message, "Internal server error")
}
