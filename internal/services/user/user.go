package user

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	cacheV2 "github.com/biaenergy/bia-commons-go/cache/v2"
	contextBia "github.com/biaenergy/bia-commons-go/context"
	"github.com/biaenergy/bia-commons-go/kafka"
	"github.com/biaenergy/bia-commons-go/orm/pagination"
	"github.com/biaenergy/bia-commons-go/orm/search"
	"github.com/biaenergy/bia-commons-go/tracing"
	"github.com/biaenergy/bia-go-template-mvc/config"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/request"
	"github.com/biaenergy/bia-go-template-mvc/internal/errors"
	"github.com/biaenergy/bia-go-template-mvc/internal/repositories"
)

// UserService defines the interface for user business logic
// Extends generic CRUD service with custom business methods
type UserService interface {
	// Generic CRUD operations
	Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error)
	Update(ctx context.Context, id int, req request.UpdateUserRequest) (entities.UserEntity, error)
	Delete(ctx context.Context, id int) error
	GetByID(ctx context.Context, id int) (entities.UserEntity, error)
	GetAll(ctx context.Context, limit, offset int) ([]entities.UserEntity, int64, error)

	// Search with filters
	Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.UserEntity], error)

	// Custom methods
	GetByEmail(ctx context.Context, email string) (entities.UserEntity, error)
}

// userServiceImpl implements the UserService interface
type userServiceImpl struct {
	repository    repositories.UserRepository
	cache         cacheV2.CacheService
	kafkaProducer *kafka.Client
	config        *config.Config
}

// NewUserService creates a new instance of UserService
func NewUserService(
	repository repositories.UserRepository,
	cache cacheV2.CacheService,
	kafkaProducer *kafka.Client,
	config *config.Config,
) UserService {
	return &userServiceImpl{
		repository:    repository,
		cache:         cache,
		kafkaProducer: kafkaProducer,
		config:        config,
	}
}

// Create creates a new user
func (_self *userServiceImpl) Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.Create")
	defer span.End()

	// Check if email already exists
	existingUser, err := _self.repository.GetByEmail(ctx, req.Email)
	if err == nil && existingUser.ID > 0 {
		return entities.UserEntity{}, errors.ErrUserEmailExists
	}

	// Create entity from request
	entity := entities.UserEntity{
		Email:  req.Email,
		Name:   req.Name,
		Active: true,
	}

	// Create in database using generic CRUD
	created, err := _self.repository.Create(ctx, entity)
	if err != nil {
		return entities.UserEntity{}, fmt.Errorf("failed to create user: %w", err)
	}

	// Cache the new user
	cacheKey := fmt.Sprintf("user:%d", created.ID)
	_ = _self.cache.SetGeneric(ctx, cacheKey, created, 5*time.Minute)

	// Publish event to Kafka
	go _self.publishUserEvent(ctx, "user.created", created)

	return created, nil
}

// Update updates an existing user
func (_self *userServiceImpl) Update(ctx context.Context, id int, req request.UpdateUserRequest) (entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.Update")
	defer span.End()

	// Get existing user
	existing, err := _self.repository.FindByID(ctx, id)
	if err != nil {
		return entities.UserEntity{}, errors.ErrUserNotFound
	}

	// Update fields (email cannot be updated - it's a unique identifier)
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Active != nil {
		existing.Active = *req.Active
	}

	// Update in database using generic CRUD
	updated, err := _self.repository.Update(ctx, existing)
	if err != nil {
		return entities.UserEntity{}, fmt.Errorf("failed to update user: %w", err)
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%d", id)
	_ = _self.cache.Delete(ctx, cacheKey)

	// Publish event to Kafka
	go _self.publishUserEvent(ctx, "user.updated", updated)

	return updated, nil
}

// Delete soft deletes a user
func (_self *userServiceImpl) Delete(ctx context.Context, id int) error {
	ctx, span := tracing.StartSpan(ctx, "service.User.Delete")
	defer span.End()

	// Get existing user
	existing, err := _self.repository.FindByID(ctx, id)
	if err != nil {
		return errors.ErrUserNotFound
	}

	// Delete using generic CRUD (soft delete)
	if err := _self.repository.Delete(ctx, existing); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%d", id)
	_ = _self.cache.Delete(ctx, cacheKey)

	// Publish event to Kafka
	go _self.publishUserEvent(ctx, "user.deleted", existing)

	return nil
}

// GetByID retrieves a user by ID with caching
func (_self *userServiceImpl) GetByID(ctx context.Context, id int) (entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.GetByID")
	defer span.End()

	// Try cache first
	cacheKey := fmt.Sprintf("user:%d", id)
	var cached entities.UserEntity
	if err := _self.cache.GetGeneric(ctx, cacheKey, &cached); err == nil {
		contextBia.SugarLogger(ctx).Infof("User %d found in cache", id)
		return cached, nil
	}

	// Get from database using generic CRUD
	user, err := _self.repository.FindByID(ctx, id)
	if err != nil {
		return entities.UserEntity{}, errors.ErrUserNotFound
	}

	// Cache the result
	_ = _self.cache.SetGeneric(ctx, cacheKey, user, 5*time.Minute)

	return user, nil
}

// GetAll retrieves all users with pagination
func (_self *userServiceImpl) GetAll(ctx context.Context, limit, offset int) ([]entities.UserEntity, int64, error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.GetAll")
	defer span.End()

	// Use Search with pagination for better performance
	filters := search.FiltersBodyPayload{
		Paginate: search.PaginationRequestBody{
			Limit:  limit,
			Offset: offset,
			Sort:   "created_at desc",
		},
	}

	result, err := _self.repository.Search(ctx, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}

	return result.Results, int64(result.Metadata.TotalRows), nil
}

// Search performs advanced search with filters
func (_self *userServiceImpl) Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.UserEntity], error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.Search")
	defer span.End()

	return _self.repository.Search(ctx, filters)
}

// GetByEmail retrieves a user by email
func (_self *userServiceImpl) GetByEmail(ctx context.Context, email string) (entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "service.User.GetByEmail")
	defer span.End()

	return _self.repository.GetByEmail(ctx, email)
}

// publishUserEvent publishes user events to Kafka
func (_self *userServiceImpl) publishUserEvent(ctx context.Context, eventType string, user entities.UserEntity) {
	if _self.kafkaProducer == nil {
		return
	}

	ctx, span := tracing.StartSpan(ctx, "service.User.publishUserEvent")
	defer span.End()

	event := map[string]interface{}{
		"event_type": eventType,
		"user_id":    user.ID,
		"user_uuid":  user.UUID.String(),
		"email":      user.Email,
		"name":       user.Name,
		"timestamp":  time.Now().UTC(),
	}

	eventJSON, _ := json.Marshal(event)
	contextBia.SugarLogger(ctx).Infof("Publishing event: %s - %s", eventType, string(eventJSON))

	// Publish to a default topic (can be configured)
	topic := "users-events"
	if err := _self.kafkaProducer.Publish(ctx, event, topic, nil, nil); err != nil {
		contextBia.SugarLogger(ctx).Errorf("Failed to publish event: %v", err)
	}
}
