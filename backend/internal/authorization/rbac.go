package authorization

import (
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// Checker provides authorization checking methods
type Checker struct{}

// NewChecker creates a new authorization checker
func NewChecker() *Checker {
	return &Checker{}
}

// CanUpdateThread checks if a user can update a specific thread
func (c *Checker) CanUpdateThread(user *models.User, thread *models.Thread) bool {
	role := Role(user.Role)

	// Owner can update their own thread
	if user.ID == thread.UserID && HasPermission(role, PermissionThreadUpdateOwn) {
		return true
	}

	// Moderators/Admins can update any thread
	if HasPermission(role, PermissionThreadUpdateAny) {
		return true
	}

	return false
}

// CanDeleteThread checks if a user can delete a specific thread
func (c *Checker) CanDeleteThread(user *models.User, thread *models.Thread) bool {
	role := Role(user.Role)

	// Owner can delete their own thread
	if user.ID == thread.UserID && HasPermission(role, PermissionThreadDeleteOwn) {
		return true
	}

	// Moderators/Admins can delete any thread
	if HasPermission(role, PermissionThreadDeleteAny) {
		return true
	}

	return false
}

// CanUpdatePost checks if a user can update a specific post
func (c *Checker) CanUpdatePost(user *models.User, post *models.Post) bool {
	role := Role(user.Role)

	// Owner can update their own post
	if user.ID == post.UserID && HasPermission(role, PermissionPostUpdateOwn) {
		return true
	}

	// Moderators/Admins can update any post
	if HasPermission(role, PermissionPostUpdateAny) {
		return true
	}

	return false
}

// CanDeletePost checks if a user can delete a specific post
func (c *Checker) CanDeletePost(user *models.User, post *models.Post) bool {
	role := Role(user.Role)

	// Owner can delete their own post
	if user.ID == post.UserID && HasPermission(role, PermissionPostDeleteOwn) {
		return true
	}

	// Moderators/Admins can delete any post
	if HasPermission(role, PermissionPostDeleteAny) {
		return true
	}

	return false
}

// CanManageCategories checks if a user can manage categories
func (c *Checker) CanManageCategories(user *models.User) bool {
	role := Role(user.Role)
	return HasPermission(role, PermissionCategoryCreate) ||
		HasPermission(role, PermissionCategoryUpdate) ||
		HasPermission(role, PermissionCategoryDelete)
}

// CanPinThread checks if a user can pin/unpin threads
func (c *Checker) CanPinThread(user *models.User) bool {
	role := Role(user.Role)
	return HasPermission(role, PermissionThreadPin)
}

// CanLockThread checks if a user can lock/unlock threads
func (c *Checker) CanLockThread(user *models.User) bool {
	role := Role(user.Role)
	return HasPermission(role, PermissionThreadLock)
}

// CanBanUser checks if a user can ban other users
func (c *Checker) CanBanUser(user *models.User) bool {
	role := Role(user.Role)
	return HasPermission(role, PermissionUserBan)
}

// CanViewModerationLogs checks if a user can view moderation logs
func (c *Checker) CanViewModerationLogs(user *models.User) bool {
	role := Role(user.Role)
	return HasPermission(role, PermissionModerationViewLogs)
}
