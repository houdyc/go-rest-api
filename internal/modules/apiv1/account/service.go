package account

import (
	"auth-module/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAccountByIdHandler godoc
// @Summary      Get account by id
// @Description  Getting account info by id
// @Tags         account
// @Produce      json
// @Param        id   path      string  true  "Account ID"
// @Success      200  {object}  GetAccountByIdResponse
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/account/{id} [get]
func GetAccountByIdHandler(ctx *gin.Context) {
	_, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}

	var req GetAccountByIdRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Bad Request"},
		)
		return
	}

	account, err := GetAccountById(ctx.Request.Context(), req.ID)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to get account."},
		)
		return
	}

	if account == nil {
		ctx.JSON(http.StatusNotFound,
			gin.H{"error": "Account not found."},
		)
		return
	}

	ctx.JSON(http.StatusOK, GetAccountByIdResponse{Account: account})
	return
}

// GetAccountsListHandler godoc
// @Summary      Get account list
// @Description  Getting list of all accounts
// @Tags         account
// @Produce      json
// @Success      200  {object}  GetAccountListResponse
// @Failure      400  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/account/list [get]
func GetAccountsListHandler(ctx *gin.Context) {
	_, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}

	accounts, err := GetAccountList(ctx.Request.Context())

	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to get account list."},
		)
		return
	}

	if accounts == nil {
		ctx.JSON(http.StatusNotFound,
			gin.H{"error": "No accounts found."},
		)
		return
	}

	ctx.JSON(http.StatusOK, GetAccountListResponse{Accounts: accounts})
	return
}

// UpdateAccountHandler godoc
// @Summary      Update account
// @Description  Partially update account fields (only non-null fields are applied)
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        id       path      string                true  "Account ID"
// @Param        payload  body      UpdateAccountRequest  true  "Fields to update"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/account/{id} [patch]
func UpdateAccountHandler(ctx *gin.Context) {
	_, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}

	var uri UpdateAccountURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Bad Request"},
		)
		return
	}

	var req UpdateAccountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Bad Request"},
		)
		return
	}

	if req.Email == nil && req.Username == nil && req.Phone == nil && req.Password == nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Need at least one field to update."},
		)
		return
	}

	if req.Password != nil {
		hashed := utils.HashPassword(*req.Password)
		req.Password = &hashed
	}

	if err := UpdateAccount(ctx.Request.Context(), uri.ID, req); err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to update account."},
		)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Account updated successfully."})
}

// DeleteAccountHandler godoc
// @Summary      Delete account
// @Description  Soft delete account (set is_active to false)
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        id       path      string                true  "Account ID"
// @Success      204      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/account/{id} [delete]
func DeleteAccountHandler(ctx *gin.Context) {
	_, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}

	var req DeleteAccountByIdRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Bad Request"},
		)
		return
	}

	deleted, err := DeleteAccount(ctx.Request.Context(), req.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to delete account."},
		)
		return
	}

	if !deleted {
		ctx.JSON(http.StatusNotFound,
			gin.H{"error": "Account not found or already deleted."},
		)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully."})
}

// RestoreAccountHandler godoc
// @Summary      Restore account
// @Description  Restore account (set is_active to true)
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        id       path      string                true  "Account ID"
// @Success      204      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      401      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /api/v1/account/restore/{id} [post]
func RestoreAccountHandler(ctx *gin.Context) {
	_, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}

	var req RestoreAccountByIdRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		ctx.JSON(http.StatusBadRequest,
			gin.H{"error": "Bad Request"},
		)
		return
	}

	restored, err := RestoreAccount(ctx.Request.Context(), req.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			gin.H{"error": "Failed to restore account."},
		)
		return
	}

	if !restored {
		ctx.JSON(http.StatusNotFound,
			gin.H{"error": "Account not found or not deleted."},
		)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Account restored successfully."})
	return
}

// GetRolesHandler godoc
// @Summary      List all roles
// @Description  Returns a list of all roles
// @Tags         account
// @Produce      json
// @Success      200  {array}   RoleInfo
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/account/roles [get]
func GetRolesHandler(ctx *gin.Context) {
	roles, err := GetRoles(ctx.Request.Context())
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to get roles"},
		)
		return
	}
	ctx.JSON(http.StatusOK, roles)
}

// CreateRoleHandler godoc
// @Summary      Create a role
// @Description  Creates a new role
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        body  body      CreateRoleRequest  true  "Role data"
// @Success      201   {object}  RoleInfo
// @Failure      400   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/account/roles [post]
func CreateRoleHandler(ctx *gin.Context) {
	var req CreateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	role, err := CreateRole(ctx.Request.Context(), req.Name)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to create role"},
		)
		return
	}
	ctx.JSON(http.StatusCreated, role)
}

// UpdateRoleHandler godoc
// @Summary      Update a role
// @Description  Updates role fields (name, is_active)
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "Role ID"
// @Param        body  body      UpdateRoleRequest   true  "Fields to update"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/account/roles/{id} [patch]
func UpdateRoleHandler(ctx *gin.Context) {
	var uri UpdateRoleURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid role ID"},
		)
		return
	}
	var req UpdateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	if err := UpdateRole(ctx.Request.Context(), uri.ID, req); err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to update role"},
		)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Role updated"})
}

// AssignUserRoleHandler godoc
// @Summary      Assign role to user
// @Description  Assigns a role to a user
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        body  body      AssignUserRoleRequest  true  "User and role IDs"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/account/user-roles [post]
func AssignUserRoleHandler(ctx *gin.Context) {
	var req AssignUserRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	if err := AssignUserRole(ctx.Request.Context(), req.UserID, req.RoleID); err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to assign role"},
		)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Role assigned"})
}

// RemoveUserRoleHandler godoc
// @Summary      Remove role from user
// @Description  Removes a role from a user
// @Tags         account
// @Accept       json
// @Produce      json
// @Param        body  body      RemoveUserRoleRequest  true  "User and role IDs"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/account/user-roles [delete]
func RemoveUserRoleHandler(ctx *gin.Context) {
	var req RemoveUserRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	removed, err := RemoveUserRole(ctx.Request.Context(), req.UserID, req.RoleID)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to remove role"},
		)
		return
	}
	if !removed {
		ctx.JSON(
			http.StatusNotFound, 
			gin.H{"error": "User role not found"},
		)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Role removed"})
}
