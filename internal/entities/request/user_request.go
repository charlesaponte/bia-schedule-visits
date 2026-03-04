package request

// CreateUserRequest represents the request to create a new user
type CreateUserRequest struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name" binding:"required,min=2,max=255"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	Name   string `json:"name" binding:"omitempty,min=2,max=255"`
	Active *bool  `json:"active"`
}

// GetUsersRequest represents the request to get users with pagination
type GetUsersRequest struct {
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset int `form:"offset" binding:"omitempty,min=0"`
}
