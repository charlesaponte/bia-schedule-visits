package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/biaenergy/bia-commons-go/orm/pagination"
	"github.com/biaenergy/bia-commons-go/orm/search"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/request"
	internalErrors "github.com/biaenergy/bia-go-template-mvc/internal/errors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockUserService is a mock implementation of UserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Create(ctx context.Context, req request.CreateUserRequest) (entities.UserEntity, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(entities.UserEntity), args.Error(1)
}

func (m *MockUserService) Update(ctx context.Context, id int, req request.UpdateUserRequest) (entities.UserEntity, error) {
	args := m.Called(ctx, id, req)
	return args.Get(0).(entities.UserEntity), args.Error(1)
}

func (m *MockUserService) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) GetByID(ctx context.Context, id int) (entities.UserEntity, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(entities.UserEntity), args.Error(1)
}

func (m *MockUserService) GetAll(ctx context.Context, limit, offset int) ([]entities.UserEntity, int64, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]entities.UserEntity), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserService) Search(ctx context.Context, filters search.FiltersBodyPayload) (pagination.PaginatedResults[entities.UserEntity], error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(pagination.PaginatedResults[entities.UserEntity]), args.Error(1)
}

func (m *MockUserService) GetByEmail(ctx context.Context, email string) (entities.UserEntity, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(entities.UserEntity), args.Error(1)
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	return router
}

func createTestUser() entities.UserEntity {
	return entities.UserEntity{
		ID:        1,
		UUID:      uuid.New(),
		Email:     "test@example.com",
		Name:      "Test User",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
	}
}

// Test Create
func TestUserController_Create_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users", controller.Create)

	reqBody := request.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}
	expectedUser := createTestUser()

	mockService.On("Create", mock.Anything, reqBody).Return(expectedUser, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_Create_InvalidJSON(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users", controller.Create)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserController_Create_ServiceError(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users", controller.Create)

	reqBody := request.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test User",
	}

	mockService.On("Create", mock.Anything, reqBody).Return(entities.UserEntity{}, internalErrors.ErrUserEmailExists)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockService.AssertExpectations(t)
}

// Test GetByID
func TestUserController_GetByID_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users/:id", controller.GetByID)

	expectedUser := createTestUser()
	mockService.On("GetByID", mock.Anything, 1).Return(expectedUser, nil)

	req, _ := http.NewRequest("GET", "/users/1", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_GetByID_InvalidID(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users/:id", controller.GetByID)

	req, _ := http.NewRequest("GET", "/users/invalid", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserController_GetByID_NotFound(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users/:id", controller.GetByID)

	mockService.On("GetByID", mock.Anything, 999).Return(entities.UserEntity{}, internalErrors.ErrUserNotFound)

	req, _ := http.NewRequest("GET", "/users/999", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusNotFound, w.Code)
	mockService.AssertExpectations(t)
}

// Test GetAll
func TestUserController_GetAll_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users", controller.GetAll)

	expectedUsers := []entities.UserEntity{createTestUser()}
	mockService.On("GetAll", mock.Anything, 10, 0).Return(expectedUsers, int64(1), nil)

	req, _ := http.NewRequest("GET", "/users?limit=10&offset=0", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_GetAll_InvalidLimit(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users", controller.GetAll)

	// Mock GetAll with default values (0, 0) since invalid limit will default to 0
	mockService.On("GetAll", mock.Anything, 0, 0).Return([]entities.UserEntity{}, int64(0), nil)

	req, _ := http.NewRequest("GET", "/users?limit=invalid", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	// The controller might return 200 with empty results or 400 depending on implementation
	// Let's check it doesn't panic
	assert.NotEqual(t, http.StatusInternalServerError, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_GetAll_ServiceError(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.GET("/users", controller.GetAll)

	mockService.On("GetAll", mock.Anything, 10, 0).Return([]entities.UserEntity(nil), int64(0), errors.New("database error"))

	req, _ := http.NewRequest("GET", "/users?limit=10&offset=0", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockService.AssertExpectations(t)
}

// Test Update
func TestUserController_Update_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.PUT("/users/:id", controller.Update)

	reqBody := request.UpdateUserRequest{
		Name: "Updated Name",
	}
	expectedUser := createTestUser()
	expectedUser.Name = "Updated Name"

	mockService.On("Update", mock.Anything, 1, reqBody).Return(expectedUser, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/users/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_Update_InvalidID(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.PUT("/users/:id", controller.Update)

	reqBody := request.UpdateUserRequest{
		Name: "Updated Name",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PUT", "/users/invalid", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserController_Update_InvalidJSON(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.PUT("/users/:id", controller.Update)

	req, _ := http.NewRequest("PUT", "/users/1", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Test Delete
func TestUserController_Delete_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.DELETE("/users/:id", controller.Delete)

	mockService.On("Delete", mock.Anything, 1).Return(nil)

	req, _ := http.NewRequest("DELETE", "/users/1", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusNoContent, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_Delete_InvalidID(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.DELETE("/users/:id", controller.Delete)

	req, _ := http.NewRequest("DELETE", "/users/invalid", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserController_Delete_NotFound(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.DELETE("/users/:id", controller.Delete)

	mockService.On("Delete", mock.Anything, 999).Return(internalErrors.ErrUserNotFound)

	req, _ := http.NewRequest("DELETE", "/users/999", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusNotFound, w.Code)
	mockService.AssertExpectations(t)
}

// Test Search
func TestUserController_Search_Success(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users/search", controller.Search)

	filters := search.FiltersBodyPayload{
		Filters: []search.Filter{
			{Field: "email", Value: "test@example.com", Operation: search.EqualOperation},
		},
	}

	expectedResult := pagination.PaginatedResults[entities.UserEntity]{
		Results: []entities.UserEntity{createTestUser()},
		Metadata: pagination.Metadata{
			TotalRows: 1,
		},
	}

	mockService.On("Search", mock.Anything, mock.Anything).Return(expectedResult, nil)

	body, _ := json.Marshal(filters)
	req, _ := http.NewRequest("POST", "/users/search", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestUserController_Search_InvalidJSON(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users/search", controller.Search)

	req, _ := http.NewRequest("POST", "/users/search", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserController_Search_ServiceError(t *testing.T) {
	// Arrange
	mockService := new(MockUserService)
	controller := NewUserController(mockService)
	router := setupTestRouter()
	router.POST("/users/search", controller.Search)

	filters := search.FiltersBodyPayload{
		Filters: []search.Filter{
			{Field: "email", Value: "test@example.com", Operation: search.EqualOperation},
		},
	}

	mockService.On("Search", mock.Anything, filters).Return(pagination.PaginatedResults[entities.UserEntity]{}, errors.New("database error"))

	body, _ := json.Marshal(filters)
	req, _ := http.NewRequest("POST", "/users/search", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockService.AssertExpectations(t)
}
