package authorization

// Permission represents an action that can be performed
type Permission string

const (
	// Thread permissions
	PermissionThreadCreate     Permission = "thread:create"
	PermissionThreadRead       Permission = "thread:read"
	PermissionThreadUpdateOwn  Permission = "thread:update:own"
	PermissionThreadUpdateAny  Permission = "thread:update:any"
	PermissionThreadDeleteOwn  Permission = "thread:delete:own"
	PermissionThreadDeleteAny  Permission = "thread:delete:any"
	PermissionThreadPin        Permission = "thread:pin"
	PermissionThreadLock       Permission = "thread:lock"

	// Post permissions
	PermissionPostCreate      Permission = "post:create"
	PermissionPostRead        Permission = "post:read"
	PermissionPostUpdateOwn   Permission = "post:update:own"
	PermissionPostUpdateAny   Permission = "post:update:any"
	PermissionPostDeleteOwn   Permission = "post:delete:own"
	PermissionPostDeleteAny   Permission = "post:delete:any"

	// Category permissions
	PermissionCategoryCreate Permission = "category:create"
	PermissionCategoryUpdate Permission = "category:update"
	PermissionCategoryDelete Permission = "category:delete"

	// User permissions
	PermissionUserUpdateOwn    Permission = "user:update:own"
	PermissionUserUpdateAny    Permission = "user:update:any"
	PermissionUserBan          Permission = "user:ban"
	PermissionUserViewProfiles Permission = "user:view:profiles"

	// Moderation permissions
	PermissionModerationViewLogs   Permission = "moderation:view:logs"
	PermissionModerationCreateLogs Permission = "moderation:create:logs"
)

// RolePermissions maps roles to their permissions
var RolePermissions = map[Role][]Permission{
	RoleUser: {
		// Threads
		PermissionThreadCreate,
		PermissionThreadRead,
		PermissionThreadUpdateOwn,
		PermissionThreadDeleteOwn,

		// Posts
		PermissionPostCreate,
		PermissionPostRead,
		PermissionPostUpdateOwn,
		PermissionPostDeleteOwn,

		// Users
		PermissionUserUpdateOwn,
		PermissionUserViewProfiles,
	},
	RoleModerator: {
		// All user permissions
		PermissionThreadCreate,
		PermissionThreadRead,
		PermissionThreadUpdateOwn,
		PermissionThreadDeleteOwn,
		PermissionPostCreate,
		PermissionPostRead,
		PermissionPostUpdateOwn,
		PermissionPostDeleteOwn,
		PermissionUserUpdateOwn,
		PermissionUserViewProfiles,

		// Additional moderator permissions
		PermissionThreadUpdateAny,
		PermissionThreadDeleteAny,
		PermissionThreadPin,
		PermissionThreadLock,
		PermissionPostUpdateAny,
		PermissionPostDeleteAny,
		PermissionUserBan,
		PermissionModerationViewLogs,
		PermissionModerationCreateLogs,
	},
	RoleAdmin: {
		// All permissions (including moderator + user)
		PermissionThreadCreate,
		PermissionThreadRead,
		PermissionThreadUpdateOwn,
		PermissionThreadUpdateAny,
		PermissionThreadDeleteOwn,
		PermissionThreadDeleteAny,
		PermissionThreadPin,
		PermissionThreadLock,
		PermissionPostCreate,
		PermissionPostRead,
		PermissionPostUpdateOwn,
		PermissionPostUpdateAny,
		PermissionPostDeleteOwn,
		PermissionPostDeleteAny,
		PermissionCategoryCreate,
		PermissionCategoryUpdate,
		PermissionCategoryDelete,
		PermissionUserUpdateOwn,
		PermissionUserUpdateAny,
		PermissionUserBan,
		PermissionUserViewProfiles,
		PermissionModerationViewLogs,
		PermissionModerationCreateLogs,
	},
}

// HasPermission checks if a role has a specific permission
func HasPermission(role Role, permission Permission) bool {
	permissions, exists := RolePermissions[role]
	if !exists {
		return false
	}

	for _, p := range permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// GetPermissions returns all permissions for a role
func GetPermissions(role Role) []Permission {
	return RolePermissions[role]
}
