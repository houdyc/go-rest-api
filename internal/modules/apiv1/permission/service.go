package permission

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetRolePermissionsHandler godoc
// @Summary      Get role permissions
// @Description  Returns all permission records for a role
// @Tags         permission
// @Produce      json
// @Param        id   path      string  true  "Role ID"
// @Success      200  {array}   RolePermissionInfo
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/permission/role-permissions/{id} [get]
func GetRolePermissionsHandler(ctx *gin.Context) {
	roleID := ctx.Param("id")
	perms, err := GetRolePermissions(ctx.Request.Context(), roleID)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to get role permissions"},
		)
		return
	}
	ctx.JSON(
		http.StatusOK, 
		perms,
	)
}

// SetRolePermissionHandler godoc
// @Summary      Set role permission
// @Description  Creates or updates a permission mask for a role on a service
// @Tags         permission
// @Accept       json
// @Produce      json
// @Param        body  body      SetRolePermissionRequest  true  "Permission data"
// @Success      200   {object}  RolePermissionInfo
// @Failure      400   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/permission/role-permissions [post]
func SetRolePermissionHandler(ctx *gin.Context) {
	var req SetRolePermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	perm, err := SetRolePermission(ctx.Request.Context(), req.RoleID, req.ServiceID, req.Mask)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to set role permission"},
		)
		return
	}
	ctx.JSON(
		http.StatusOK, 
		perm,
	)
}

// DeleteRolePermissionHandler godoc
// @Summary      Delete role permission
// @Description  Removes a permission record for a role on a service
// @Tags         permission
// @Accept       json
// @Produce      json
// @Param        body  body      SetRolePermissionRequest  true  "role_id and service_id"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/permission/role-permissions [delete]
func DeleteRolePermissionHandler(ctx *gin.Context) {
	var req SetRolePermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	deleted, err := DeleteRolePermission(ctx.Request.Context(), req.RoleID, req.ServiceID)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to delete role permission"},
		)
		return
	}
	if !deleted {
		ctx.JSON(
			http.StatusNotFound, 
			gin.H{"error": "Role permission not found"},
		)
		return
	}
	ctx.JSON(
		http.StatusOK, 
		gin.H{"message": "Role permission deleted"},
	)
}

// GetUserPermissionsHandler godoc
// @Summary      Get user permissions
// @Description  Returns all per-user permission overrides
// @Tags         permission
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {array}   UserPermissionInfo
// @Failure      500  {object}  map[string]interface{}
// @Router       /api/v1/permission/user-permissions/{id} [get]
func GetUserPermissionsHandler(ctx *gin.Context) {
	userID := ctx.Param("id")
	perms, err := GetUserPermissions(
		ctx.Request.Context(), 
		userID,
	)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to get user permissions"},
		)
		return
	}
	ctx.JSON(http.StatusOK, perms)
}

// SetUserPermissionHandler godoc
// @Summary      Set user permission overrides
// @Description  Creates or updates exception/exclusion masks for a user on a service
// @Tags         permission
// @Accept       json
// @Produce      json
// @Param        body  body      SetUserPermissionRequest  true  "Permission data"
// @Success      200   {object}  UserPermissionInfo
// @Failure      400   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/permission/user-permissions [post]
func SetUserPermissionHandler(ctx *gin.Context) {
	var req SetUserPermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	perm, err := SetUserPermission(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to set user permission"},
		)
		return
	}
	ctx.JSON(
		http.StatusOK, 
		perm,
	)
}

// DeleteUserPermissionHandler godoc
// @Summary      Delete user permission overrides
// @Description  Removes exception/exclusion record for a user on a service
// @Tags         permission
// @Accept       json
// @Produce      json
// @Param        body  body      SetUserPermissionRequest  true  "user_id and service_id"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /api/v1/permission/user-permissions [delete]
func DeleteUserPermissionHandler(ctx *gin.Context) {
	var req SetUserPermissionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest, 
			gin.H{"error": "Invalid request body"},
		)
		return
	}
	deleted, err := DeleteUserPermission(ctx.Request.Context(), req.UserID, req.ServiceID)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError, 
			gin.H{"error": "Failed to delete user permission"},
		)
		return
	}
	if !deleted {
		ctx.JSON(
			http.StatusNotFound, 
			gin.H{"error": "User permission not found"},
		)
		return
	}
	ctx.JSON(
		http.StatusOK, 
		gin.H{"message": "User permission deleted"},
	)
}
