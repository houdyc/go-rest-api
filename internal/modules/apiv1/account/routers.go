package account

import (
	"auth-module/pkg/permission"

	"github.com/gin-gonic/gin"
)

func AccountRouters(r *gin.RouterGroup) {
	accountGroup := r.Group("/account")
	{
		accountGroup.GET("/list", permission.RequirePermission(permission.ServiceAccount, permission.AccountList), GetAccountsListHandler)
		accountGroup.GET("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountRead), GetAccountByIdHandler)
		accountGroup.PATCH("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountUpdate), UpdateAccountHandler)
		accountGroup.DELETE("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountDelete), DeleteAccountHandler)
		accountGroup.POST("/restore/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountUpdate), RestoreAccountHandler)

		roles := accountGroup.Group("/roles")
		{
			roles.GET("", permission.RequirePermission(permission.ServiceRole, permission.RoleList), GetRolesHandler)
			roles.POST("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), CreateRoleHandler)
			roles.PATCH("/:id", permission.RequirePermission(permission.ServiceRole, permission.RoleUpdate), UpdateRoleHandler)
		}

		userRoles := accountGroup.Group("/user-roles")
		{
			userRoles.POST("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), AssignUserRoleHandler)
			userRoles.DELETE("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), RemoveUserRoleHandler)
		}
	}
}
