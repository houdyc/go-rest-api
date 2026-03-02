package account

import "time"

type GetAccountByIdRequest struct {
	ID 		   string 	 `uri:"id" binding:"required"`
}

type GetAccountByIdResponse struct {
	Account *AccountInfo `json:"account"`
}

type AccountInfo struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

type AccountListInfo struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

type GetAccountListResponse struct {
	Accounts []*AccountListInfo `json:"accounts"`
}

type UpdateAccountURI struct {
	ID 		  string 	`uri:"id" binding:"required"`
}

type UpdateAccountRequest struct {
	Username *string 	`json:"username,omitempty"`
	Email    *string 	`json:"email,omitempty"`
	Phone    *string 	`json:"phone,omitempty"`
	Password *string 	`json:"password,omitempty"`
}

type DeleteAccountByIdRequest struct {
	ID 		  string 	`uri:"id" binding:"required"`
}

type RestoreAccountByIdRequest struct {
	ID 		  string 	`uri:"id" binding:"required"`
}

type RoleInfo struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateRoleRequest struct {
	Name 	  string 	`json:"name" binding:"required"`
}

type UpdateRoleRequest struct {
	Name     *string    `json:"name,omitempty"`
	IsActive *bool      `json:"is_active,omitempty"`
}

type UpdateRoleURI struct {
	ID 	     string 	`uri:"id" binding:"required"`
}

type AssignUserRoleRequest struct {
	UserID 	 int 		`json:"user_id" binding:"required"`
	RoleID   int 		`json:"role_id" binding:"required"`
}

type RemoveUserRoleRequest struct {
	UserID   int 		`json:"user_id" binding:"required"`
	RoleID   int 		`json:"role_id" binding:"required"`
}
