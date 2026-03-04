package repositories

import (
	"context"

	"github.com/biaenergy/bia-commons-go/orm/crud"
	"github.com/biaenergy/bia-commons-go/tracing"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/biaenergy/bia-go-template-mvc/internal/errors"
	"github.com/biaenergy/bia-go-template-mvc/internal/models"
	"gorm.io/gorm"
)

// UserRepository defines the interface for user data operations
// Extends the generic CRUD repository with custom methods
type UserRepository interface {
	crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]

	// Custom query methods (no genéricos)
	GetByEmail(ctx context.Context, email string) (entities.UserEntity, error)
	GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error)
	FindByEmailDomain(ctx context.Context, domain string) ([]entities.UserEntity, error)

	// Custom aggregate methods
	Count(ctx context.Context) (int64, error)
	CountByStatus(ctx context.Context, active bool) (int64, error)

	// Custom update methods
	UpdateStatus(ctx context.Context, id int, active bool) error
	BulkUpdateStatus(ctx context.Context, ids []int, active bool) error

	// Custom complex queries
	GetUsersCreatedAfter(ctx context.Context, date string, limit int) ([]entities.UserEntity, error)
}

// userRepositoryImpl implements the UserRepository interface
type userRepositoryImpl struct {
	crud.CRUDRepository[entities.UserEntity, int, *models.UserModel]
	db *gorm.DB
}

// NewUserRepository creates a new instance of UserRepository using generic CRUD
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{
		CRUDRepository: crud.NewCRUDRepository[entities.UserEntity, int, *models.UserModel](db),
		db:             db,
	}
}

// GetByEmail retrieves a user by email (custom method)
func (_self *userRepositoryImpl) GetByEmail(ctx context.Context, email string) (entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.GetByEmail")
	defer span.End()

	var model models.UserModel
	result := _self.db.WithContext(ctx).
		Where("email = ?", email).
		First(&model)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return entities.UserEntity{}, errors.ErrUserNotFound
		}
		return entities.UserEntity{}, result.Error
	}

	return model.ToDomain(), nil
}

// Count returns the total number of active users (custom method)
func (_self *userRepositoryImpl) Count(ctx context.Context) (int64, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.Count")
	defer span.End()

	var count int64
	result := _self.db.WithContext(ctx).
		Model(&models.UserModel{}).
		Count(&count)

	if result.Error != nil {
		return 0, result.Error
	}

	return count, nil
}

// GetActiveUsers retrieves only active users with a limit
// Ejemplo: Query con filtro + ordenamiento + límite
func (_self *userRepositoryImpl) GetActiveUsers(ctx context.Context, limit int) ([]entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.GetActiveUsers")
	defer span.End()

	var models []models.UserModel
	result := _self.db.WithContext(ctx).
		Where("active = ?", true).
		Order("created_at DESC").
		Limit(limit).
		Find(&models)

	if result.Error != nil {
		return nil, result.Error
	}

	// Convertir modelos a entities
	entities := make([]entities.UserEntity, len(models))
	for i, model := range models {
		entities[i] = model.ToDomain()
	}

	return entities, nil
}

// FindByEmailDomain busca usuarios por dominio de email
// Ejemplo: Query con LIKE + wildcard
func (_self *userRepositoryImpl) FindByEmailDomain(ctx context.Context, domain string) ([]entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.FindByEmailDomain")
	defer span.End()

	var models []models.UserModel
	result := _self.db.WithContext(ctx).
		Where("email LIKE ?", "%@"+domain).
		Find(&models)

	if result.Error != nil {
		return nil, result.Error
	}

	entities := make([]entities.UserEntity, len(models))
	for i, model := range models {
		entities[i] = model.ToDomain()
	}

	return entities, nil
}

// CountByStatus cuenta usuarios por estado activo/inactivo
// Ejemplo: Query de agregación con filtro
func (_self *userRepositoryImpl) CountByStatus(ctx context.Context, active bool) (int64, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.CountByStatus")
	defer span.End()

	var count int64
	result := _self.db.WithContext(ctx).
		Model(&models.UserModel{}).
		Where("active = ?", active).
		Count(&count)

	if result.Error != nil {
		return 0, result.Error
	}

	return count, nil
}

// UpdateStatus actualiza solo el campo active de un usuario
// Ejemplo: Update parcial de un campo específico
func (_self *userRepositoryImpl) UpdateStatus(ctx context.Context, id int, active bool) error {
	ctx, span := tracing.StartSpan(ctx, "repository.User.UpdateStatus")
	defer span.End()

	result := _self.db.WithContext(ctx).
		Model(&models.UserModel{}).
		Where("id = ?", id).
		Update("active", active)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

// BulkUpdateStatus actualiza el estado de múltiples usuarios
// Ejemplo: Update en batch/bulk
func (_self *userRepositoryImpl) BulkUpdateStatus(ctx context.Context, ids []int, active bool) error {
	ctx, span := tracing.StartSpan(ctx, "repository.User.BulkUpdateStatus")
	defer span.End()

	if len(ids) == 0 {
		return nil
	}

	result := _self.db.WithContext(ctx).
		Model(&models.UserModel{}).
		Where("id IN ?", ids).
		Update("active", active)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

// GetUsersCreatedAfter obtiene usuarios creados después de una fecha
// Ejemplo: Query con comparación de fechas + ordenamiento + límite
func (_self *userRepositoryImpl) GetUsersCreatedAfter(ctx context.Context, date string, limit int) ([]entities.UserEntity, error) {
	ctx, span := tracing.StartSpan(ctx, "repository.User.GetUsersCreatedAfter")
	defer span.End()

	var models []models.UserModel
	result := _self.db.WithContext(ctx).
		Where("created_at >= ?", date).
		Order("created_at ASC").
		Limit(limit).
		Find(&models)

	if result.Error != nil {
		return nil, result.Error
	}

	entities := make([]entities.UserEntity, len(models))
	for i, model := range models {
		entities[i] = model.ToDomain()
	}

	return entities, nil
}
