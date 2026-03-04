package rest

import (
	"net/http"
	"strconv"

	contextBia "github.com/biaenergy/bia-commons-go/context"
	commonsApiErrors "github.com/biaenergy/bia-commons-go/gin/errors"
	"github.com/biaenergy/bia-commons-go/gin/pagination"
	"github.com/biaenergy/bia-commons-go/orm/search"
	"github.com/biaenergy/bia-commons-go/tracing"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/request"
	"github.com/biaenergy/bia-go-template-mvc/internal/entities/response"
	"github.com/biaenergy/bia-go-template-mvc/internal/mappers"
	"github.com/biaenergy/bia-go-template-mvc/internal/services/user"
	"github.com/gin-gonic/gin"
)

// UserController handles HTTP requests for user operations
type UserController struct {
	service user.UserService
}

// NewUserController creates a new instance of UserController
func NewUserController(service user.UserService) *UserController {
	return &UserController{
		service: service,
	}
}

// Create handles the creation of a new user
// @Summary Create a new user
// @Description Creates a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body request.CreateUserRequest true "User creation data"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} commonsApiErrors.APIError
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users [post]
func (_self *UserController) Create(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.Create")
	defer span.End()

	var req request.CreateUserRequest
	if err := ginCtx.ShouldBindJSON(&req); err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid request body")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	created, err := _self.service.Create(ctx, req)
	if err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	response := mappers.EntityToResponse(created)
	ginCtx.JSON(http.StatusCreated, response)
}

// GetByID handles retrieving a user by ID
// @Summary Get user by ID
// @Description Retrieves a user by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} response.UserResponse
// @Failure 400 {object} commonsApiErrors.APIError
// @Failure 404 {object} commonsApiErrors.APIError
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users/{id} [get]
func (_self *UserController) GetByID(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.GetByID")
	defer span.End()

	idStr := ginCtx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid user ID")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	userEntity, err := _self.service.GetByID(ctx, id)
	if err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	response := mappers.EntityToResponse(userEntity)
	ginCtx.JSON(http.StatusOK, response)
}

// GetAll handles retrieving all users with pagination
// @Summary Get all users
// @Description Retrieves all users with pagination support
// @Tags users
// @Accept json
// @Produce json
// @Param limit query int false "Number of items per page" default(10)
// @Param offset query int false "Number of items to skip" default(0)
// @Success 200 {object} pagination.PaginationResponse
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users [get]
func (_self *UserController) GetAll(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.GetAll")
	defer span.End()

	// Parse pagination parameters
	limit, _ := strconv.Atoi(ginCtx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ginCtx.DefaultQuery("offset", "0"))

	users, total, err := _self.service.GetAll(ctx, limit, offset)
	if err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	// Convert entities to responses
	responses := make([]response.UserResponse, len(users))
	for i, u := range users {
		responses[i] = mappers.EntityToResponse(u)
	}

	// Create paginated response using bia-commons
	paginatedResponse := pagination.NewResponse(ginCtx, responses, int(total))
	ginCtx.JSON(http.StatusOK, paginatedResponse)
}

// Search handles advanced search with filters
// @Summary Search users with filters
// @Description Performs advanced search on users with filtering, sorting, and pagination
// @Tags users
// @Accept json
// @Produce json
// @Param filters body search.FiltersBodyPayload true "Search filters"
// @Success 200 {object} pagination.PaginatedResults
// @Failure 400 {object} commonsApiErrors.APIError
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users/search [post]
func (_self *UserController) Search(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.Search")
	defer span.End()

	var filters search.FiltersBodyPayload
	if err := ginCtx.ShouldBindJSON(&filters); err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid search filters")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	// Validate filters
	if err := filters.Validate(); err != nil {
		apiError := commonsApiErrors.NewBadRequest(err.Error())
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	result, err := _self.service.Search(ctx, filters)
	if err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	// Convert entities to responses
	responses := make([]response.UserResponse, len(result.Results))
	for i, u := range result.Results {
		responses[i] = mappers.EntityToResponse(u)
	}

	// Return paginated results
	ginCtx.JSON(http.StatusOK, gin.H{
		"results": responses,
		"metadata": result.Metadata,
	})
}

// Update handles updating an existing user
// @Summary Update user
// @Description Updates an existing user's information
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body request.UpdateUserRequest true "User update data"
// @Success 200 {object} response.UserResponse
// @Failure 400 {object} commonsApiErrors.APIError
// @Failure 404 {object} commonsApiErrors.APIError
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users/{id} [put]
func (_self *UserController) Update(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.Update")
	defer span.End()

	idStr := ginCtx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid user ID")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	var req request.UpdateUserRequest
	if err := ginCtx.ShouldBindJSON(&req); err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid request body")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	updated, err := _self.service.Update(ctx, id, req)
	if err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	response := mappers.EntityToResponse(updated)
	ginCtx.JSON(http.StatusOK, response)
}

// Delete handles soft deleting a user
// @Summary Delete user
// @Description Soft deletes a user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 204
// @Failure 400 {object} commonsApiErrors.APIError
// @Failure 404 {object} commonsApiErrors.APIError
// @Failure 500 {object} commonsApiErrors.APIError
// @Router /users/{id} [delete]
func (_self *UserController) Delete(ginCtx *gin.Context) {
	ctx := contextBia.RequestContext(ginCtx)
	ctx, span := tracing.StartSpan(ctx, "rest.UserController.Delete")
	defer span.End()

	idStr := ginCtx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		apiError := commonsApiErrors.NewBadRequest("Invalid user ID")
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	if err := _self.service.Delete(ctx, id); err != nil {
		apiError := mappers.MapAPIError(err)
		ginCtx.JSON(apiError.Status, apiError)
		return
	}

	ginCtx.Status(http.StatusNoContent)
}
