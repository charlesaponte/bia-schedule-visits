package mappers

import (
	commonsApiErrors "github.com/biaenergy/bia-commons-go/gin/errors"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/request"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/response"
	"github.com/biaenergy/bia-go-template-mvc/internal/errors"
)

// RequestToEntity converts a CreateUserRequest to UserEntity
func RequestToEntity(req request.CreateUserRequest) entities.UserEntity {
	return entities.UserEntity{
		Email:  req.Email,
		Name:   req.Name,
		Active: true,
	}
}

// EntityToResponse converts a UserEntity to UserResponse
func EntityToResponse(entity entities.UserEntity) response.UserResponse {
	return response.UserResponse{
		ID:        uint64(entity.ID),
		Email:     entity.Email,
		Name:      entity.Name,
		Active:    entity.Active,
		CreatedAt: entity.CreatedAt,
	}
}

// UpdateRequestToEntity applies UpdateUserRequest changes to UserEntity
func UpdateRequestToEntity(entity entities.UserEntity, req request.UpdateUserRequest) entities.UserEntity {
	// Update name if provided (not empty)
	if req.Name != "" {
		entity.Name = req.Name
	}
	// Update active status if provided
	if req.Active != nil {
		entity.Active = *req.Active
	}
	return entity
}

// MapAPIError maps internal errors to API errors
func MapAPIError(err error) *commonsApiErrors.APIError {
	switch err {
	case errors.ErrUserNotFound:
		return commonsApiErrors.NewResourceNotFound("User not found")
	case errors.ErrUserEmailExists:
		return commonsApiErrors.NewBadRequest("Email already exists")
	default:
		return commonsApiErrors.NewInternalServerError("Internal server error")
	}
}
