package permission

import (
	"auth-module/pkg/permission"

	"github.com/oaswrap/spec/adapter/ginopenapi"
	"github.com/oaswrap/spec/option"
)

func PermissionRouters(r ginopenapi.Router) {
	g := r.Group("/permission")

	rolePerms := g.Group("/role-permissions")

	rolePerms.GET("/:id", permission.RequirePermission(permission.ServicePermission, permission.PermissionList), GetRolePermissionsHandler).With(
		option.Summary("Get role permissions"),
		option.Tags("permissions"),
		option.Request(new(RoleIDRequest)),
		option.Response(200, new([]RolePermissionInfo)),
	)

	rolePerms.POST("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionAdd), SetRolePermissionHandler).With(
		option.Summary("Set role permission"),
		option.Tags("permissions"),
		option.Request(new(SetRolePermissionRequest)),
		option.Response(200, new(RolePermissionInfo)),
	)

	rolePerms.DELETE("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionDelete), DeleteRolePermissionHandler).With(
		option.Summary("Delete role permission"),
		option.Tags("permissions"),
		option.Response(204, nil),
	)

	userPerms := g.Group("/user-permissions")

	userPerms.GET("/:id", permission.RequirePermission(permission.ServicePermission, permission.PermissionList), GetUserPermissionsHandler).With(
		option.Summary("Get user permissions"),
		option.Tags("permissions"),
		option.Request(new(UserIDRequest)),
		option.Response(200, new([]UserPermissionInfo)),
	)

	userPerms.POST("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionUpdate), SetUserPermissionHandler).With(
		option.Summary("Set user permission"),
		option.Tags("permissions"),
		option.Request(new(SetUserPermissionRequest)),
		option.Response(200, new(UserPermissionInfo)),
	)

	userPerms.DELETE("/", permission.RequirePermission(permission.ServicePermission, permission.PermissionDelete), DeleteUserPermissionHandler).With(
		option.Summary("Delete user permission"),
		option.Tags("permissions"),
		option.Response(204, nil),
	)
}
