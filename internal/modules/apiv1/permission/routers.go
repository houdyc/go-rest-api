package permission

import (
	"auth-module/pkg/permission"

	"github.com/gin-gonic/gin"
)

func PermissionRouters(r *gin.RouterGroup) {
	g := r.Group("/permission")
	{
		rolePerms := g.Group("/role-permissions")
		{
			rolePerms.GET("/:id", permission.RequirePermission(permission.ServicePermission, permission.PermissionList), GetRolePermissionsHandler)
			rolePerms.POST("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionAdd), SetRolePermissionHandler)
			rolePerms.DELETE("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionDelete), DeleteRolePermissionHandler)
		}

		userPerms := g.Group("/user-permissions")
		{
			userPerms.GET("/:id", permission.RequirePermission(permission.ServicePermission, permission.PermissionList), GetUserPermissionsHandler)
			userPerms.POST("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionUpdate), SetUserPermissionHandler)
			userPerms.DELETE("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionDelete), DeleteUserPermissionHandler)
		}
	}
}
