package middleware

import (
	"net/http"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/authorization"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

// RequirePermission returns a middleware that checks if the user has a specific permission
func (m *Middleware) RequirePermission(permission authorization.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get authenticated user from context (set by RequireAuth middleware)
		user, err := utils.GetAuthenticatedUser(c)
		if err != nil {
			utils.RespondWithError(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		// Check if user's role has the required permission
		role := authorization.Role(user.Role)
		if !authorization.HasPermission(role, permission) {
			utils.RespondWithError(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole returns a middleware that checks if the user has a specific role or higher
func (m *Middleware) RequireRole(requiredRole authorization.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := utils.GetAuthenticatedUser(c)
		if err != nil {
			utils.RespondWithError(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		role := authorization.Role(user.Role)

		// Admin can do anything
		if role == authorization.RoleAdmin {
			c.Next()
			return
		}

		// Moderator can access moderator-only routes
		if requiredRole == authorization.RoleModerator && role == authorization.RoleModerator {
			c.Next()
			return
		}

		// User role check
		if requiredRole == authorization.RoleUser && role == authorization.RoleUser {
			c.Next()
			return
		}

		utils.RespondWithError(c, http.StatusForbidden, "Insufficient role")
		c.Abort()
	}
}

// AuthorizeThreadOwnerOrModerator checks if user owns the thread or is a moderator/admin
func (m *Middleware) AuthorizeThreadOwnerOrModerator(thread *models.Thread) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := utils.GetAuthenticatedUser(c)
		if err != nil {
			utils.RespondWithError(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		checker := authorization.NewChecker()

		// Store whether user is authorized in context for handler to use
		c.Set("is_authorized", checker.CanDeleteThread(user, thread))
		c.Next()
	}
}
