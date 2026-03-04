package response

import (
	"time"
)

// UserResponse represents the response for a user
type UserResponse struct {
	ID        uint64    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Note: For paginated lists, use pagination.PaginationResponse[T] from bia-commons-go
// Example: pagination.PaginationResponse[[]*UserResponse]
