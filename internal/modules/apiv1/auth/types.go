package auth

import "time"

type RegisterRequest struct {
	Username  string 	`json:"username" binding:"required"`
	Email     string 	`json:"email" binding:"required,email"`
	Phone     string 	`json:"phone" binding:"required"`
	Password  string 	`json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email     string 	`json:"email" binding:"required,email"`
	Password  string 	`json:"password" binding:"required"`
}

type User struct {
	ID   	  string 	`json:"id"`
	Name 	  string 	`json:"name"`
}

type UserID struct {
	ID        string    `json:"id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserFull struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      int	    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SessionResponse struct {
	Session   string 	`json:"session_id"`
}

type RoleInfo struct {
	ID        int       `json:"id"`
}

type UserRoleInfo struct {
	UserID	int       `json:"user_id"`
}