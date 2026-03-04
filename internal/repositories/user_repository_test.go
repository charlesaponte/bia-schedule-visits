package repositories

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	internalErrors "github.com/biaenergy/bia-go-template-mvc/internal/errors"
	"github.com/biaenergy/bia-go-template-mvc/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	var (
		db   *sql.DB
		mock sqlmock.Sqlmock
		err  error
	)

	db, mock, err = sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
	}

	return gormDB, mock, cleanup
}

func TestUserRepository_GetByEmail_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	email := "test@example.com"
	now := time.Now()
	testUUID := uuid.New()

	rows := sqlmock.NewRows([]string{
		"id", "uuid", "email", "name", "active",
		"created_at", "updated_at", "deleted_at",
		"created_by", "updated_by", "deleted_by",
	}).AddRow(
		1, testUUID, email, "Test User", true,
		now, now, nil,
		nil, nil, nil,
	)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs(email).
		WillReturnRows(rows)

	// Act
	result, err := repo.GetByEmail(context.Background(), email)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, email, result.Email)
	assert.Equal(t, "Test User", result.Name)
	assert.True(t, result.Active)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	email := "notfound@example.com"

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs(email).
		WillReturnError(gorm.ErrRecordNotFound)

	// Act
	result, err := repo.GetByEmail(context.Background(), email)

	// Assert
	assert.Error(t, err)
	assert.Equal(t, internalErrors.ErrUserNotFound, err)
	assert.Equal(t, 0, result.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_GetByEmail_DatabaseError(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	email := "test@example.com"

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email = .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs(email).
		WillReturnError(errors.New("database connection error"))

	// Act
	result, err := repo.GetByEmail(context.Background(), email)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get user by email")
	assert.Equal(t, 0, result.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_GetActiveUsers_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	limit := 10
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "uuid", "email", "name", "active",
		"created_at", "updated_at", "deleted_at",
		"created_by", "updated_by", "deleted_by",
	}).
		AddRow(1, uuid.New(), "user1@example.com", "User 1", true, now, now, nil, nil, nil, nil).
		AddRow(2, uuid.New(), "user2@example.com", "User 2", true, now, now, nil, nil, nil, nil)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE active = .+ AND "users"\."deleted_at" IS NULL ORDER BY created_at DESC`).
		WithArgs(true).
		WillReturnRows(rows)

	// Act
	result, err := repo.GetActiveUsers(context.Background(), limit)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "user1@example.com", result[0].Email)
	assert.Equal(t, "user2@example.com", result[1].Email)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_FindByEmailDomain_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	domain := "example.com"
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "uuid", "email", "name", "active",
		"created_at", "updated_at", "deleted_at",
		"created_by", "updated_by", "deleted_by",
	}).
		AddRow(1, uuid.New(), "user1@example.com", "User 1", true, now, now, nil, nil, nil, nil).
		AddRow(2, uuid.New(), "user2@example.com", "User 2", true, now, now, nil, nil, nil, nil)

	mock.ExpectQuery(`SELECT \* FROM "users" WHERE email LIKE .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs("%@" + domain).
		WillReturnRows(rows)

	// Act
	result, err := repo.FindByEmailDomain(context.Background(), domain)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_CountByStatus_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"count"}).AddRow(5)

	mock.ExpectQuery(`SELECT count\(\*\) FROM "users" WHERE active = .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs(true).
		WillReturnRows(rows)

	// Act
	result, err := repo.CountByStatus(context.Background(), true)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, int64(5), result)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_UpdateStatus_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	userID := 1
	active := false

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "users" SET "active"=.+,"updated_at"=.+ WHERE id = .+ AND "users"\."deleted_at" IS NULL`).
		WithArgs(active, sqlmock.AnyArg(), userID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// Act
	err := repo.UpdateStatus(context.Background(), userID, active)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_BulkUpdateStatus_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ids := []int{1, 2, 3}
	active := false

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "users" SET "active"=.+,"updated_at"=.+ WHERE id IN \(.+,.+,.+\) AND "users"\."deleted_at" IS NULL`).
		WithArgs(active, sqlmock.AnyArg(), 1, 2, 3).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectCommit()

	// Act
	err := repo.BulkUpdateStatus(context.Background(), ids, active)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepository_BulkUpdateStatus_EmptyIDs(t *testing.T) {
	// Arrange
	db, _, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ids := []int{}

	// Act
	err := repo.BulkUpdateStatus(context.Background(), ids, false)

	// Assert
	assert.NoError(t, err) // Should not error on empty list
}

func TestUserRepository_GetUsersCreatedAfter_Success(t *testing.T) {
	// Arrange
	db, mock, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	dateStr := "2024-01-01"
	limit := 10
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "uuid", "email", "name", "active",
		"created_at", "updated_at", "deleted_at",
		"created_by", "updated_by", "deleted_by",
	}).
		AddRow(1, uuid.New(), "user1@example.com", "User 1", true, now, now, nil, nil, nil, nil)

	// Note: The actual query uses ASC not DESC
	mock.ExpectQuery(`SELECT \* FROM "users" WHERE created_at >= .+ AND "users"\."deleted_at" IS NULL ORDER BY created_at`).
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(rows)

	// Act
	result, err := repo.GetUsersCreatedAfter(context.Background(), dateStr, limit)

	// Assert
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserModel_TableName(t *testing.T) {
	// Arrange
	model := models.UserModel{}

	// Act
	tableName := model.TableName()

	// Assert
	assert.Equal(t, "users", tableName)
}

func TestUserModel_FromDomain(t *testing.T) {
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
	}

	model := &models.UserModel{}

	// Act
	model.FromDomain(entity)

	// Assert
	assert.Equal(t, entity.Email, model.Email)
	assert.Equal(t, entity.Name, model.Name)
	assert.Equal(t, entity.Active, model.Active)
}

func TestUserModel_ToDomain(t *testing.T) {
	// Arrange
	now := time.Now()
	testUUID := uuid.New()
	model := &models.UserModel{
		Email:  "test@example.com",
		Name:   "Test User",
		Active: true,
	}
	model.ID = 1
	model.UUID = testUUID
	model.CreatedAt = now
	model.UpdatedAt = now

	// Act
	entity := model.ToDomain()

	// Assert
	assert.Equal(t, model.Email, entity.Email)
	assert.Equal(t, model.Name, entity.Name)
	assert.Equal(t, model.Active, entity.Active)
	assert.Equal(t, model.ID, entity.ID)
}
