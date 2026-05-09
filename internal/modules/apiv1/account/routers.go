package account

import (
	"auth-module/pkg/permission"

	"github.com/oaswrap/spec/adapter/ginopenapi"
	"github.com/oaswrap/spec/option"
)

func AccountRouters(r ginopenapi.Router) {
	accountGroup := r.Group("/account")

	accountGroup.GET("/list", permission.RequirePermission(permission.ServiceAccount, permission.AccountList), GetAccountsListHandler).With(
		option.Summary("Get all accounts"),
		option.Tags("account"),
		option.Response(200, new(GetAccountListResponse)),
	)

	accountGroup.GET("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountRead), GetAccountByIdHandler).With(
		option.Summary("Get account by ID"),
		option.Tags("account"),
		option.Request(new(GetAccountByIdRequest)),
		option.Response(200, new(GetAccountByIdResponse)),
	)

	accountGroup.PATCH("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountUpdate), UpdateAccountHandler).With(
		option.Summary("Update account"),
		option.Tags("account"),
		option.Request(new(UpdateAccountURI)),
		option.Request(new(UpdateAccountRequest)),
		option.Response(204, nil),
	)

	accountGroup.DELETE("/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountDelete), DeleteAccountHandler).With(
		option.Summary("Delete account"),
		option.Tags("account"),
		option.Request(new(DeleteAccountByIdRequest)),
		option.Response(204, nil),
	)

	accountGroup.POST("/restore/:id", permission.RequirePermission(permission.ServiceAccount, permission.AccountUpdate), RestoreAccountHandler).With(
		option.Summary("Restore deleted account"),
		option.Tags("account"),
		option.Request(new(RestoreAccountByIdRequest)),
		option.Response(204, nil),
	)

	roles := accountGroup.Group("/roles")

	roles.GET("", permission.RequirePermission(permission.ServiceRole, permission.RoleList), GetRolesHandler).With(
		option.Summary("Get all roles"),
		option.Tags("roles"),
		option.Response(200, new([]RoleInfo)),
	)

	roles.POST("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), CreateRoleHandler).With(
		option.Summary("Create role"),
		option.Tags("roles"),
		option.Request(new(CreateRoleRequest)),
		option.Response(201, new(RoleInfo)),
	)

	roles.PATCH("/:id", permission.RequirePermission(permission.ServiceRole, permission.RoleUpdate), UpdateRoleHandler).With(
		option.Summary("Update role"),
		option.Tags("roles"),
		option.Request(new(UpdateRoleURI)),
		option.Request(new(UpdateRoleRequest)),
		option.Response(204, nil),
	)

	userRoles := accountGroup.Group("/user-roles")

	userRoles.POST("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), AssignUserRoleHandler).With(
		option.Summary("Assign role to user"),
		option.Tags("user-roles"),
		option.Request(new(AssignUserRoleRequest)),
		option.Response(201, nil),
	)

	userRoles.DELETE("", permission.RequirePermission(permission.ServiceRole, permission.RoleAdd), RemoveUserRoleHandler).With(
		option.Summary("Remove role from user"),
		option.Tags("user-roles"),
		option.Request(new(RemoveUserRoleRequest)),
		option.Response(204, nil),
	)
}
