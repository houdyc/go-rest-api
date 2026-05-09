package permission

import "time"

type RoleIDRequest struct {
	ID string `uri:"id"`
}

type UserIDRequest struct {
	ID string `uri:"id"`
}

type RolePermissionInfo struct {
	ID        int       `json:"id"`
	RoleID    int       `json:"role_id"`
	ServiceID string    `json:"service_id"`
	Mask      int64     `json:"mask"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SetRolePermissionRequest struct {
	RoleID    int    `json:"role_id" binding:"required"`
	ServiceID string `json:"service_id" binding:"required"`
	Mask      int64  `json:"mask"`
}

type UserPermissionInfo struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	ServiceID string    `json:"service_id"`
	Exception int64     `json:"exception"`
	Exclusion int64     `json:"exclusion"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SetUserPermissionRequest struct {
	UserID    int    `json:"user_id" binding:"required"`
	ServiceID string `json:"service_id" binding:"required"`
	Exception *int64 `json:"exception,omitempty"`
	Exclusion *int64 `json:"exclusion,omitempty"`
}
