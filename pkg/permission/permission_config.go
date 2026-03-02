package permission

const ServiceAccount = "account"
const (
	AccountRead   Permission = 1 << 0
	AccountList   Permission = 1 << 1
	AccountCreate Permission = 1 << 2
	AccountDelete Permission = 1 << 3
	AccountUpdate Permission = 1 << 4
)

const ServiceRole = "role"
const (
	RoleList   Permission = 1 << 0
	RoleAdd    Permission = 1 << 1
	RoleUpdate Permission = 1 << 2
)

const ServicePermission = "permission"
const (
	PermissionList   Permission = 1 << 0
	PermissionAdd    Permission = 1 << 1
	PermissionDelete Permission = 1 << 2
	PermissionUpdate Permission = 1 << 3
)