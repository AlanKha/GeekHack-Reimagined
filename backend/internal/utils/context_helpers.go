package utils

import (
	"errors"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// GetAuthenticatedUser safely extracts the authenticated user from the Gin context
// Returns an error if the user is not authenticated or if the context value is invalid
func GetAuthenticatedUser(c *gin.Context) (*models.User, error) {
	userVal, exists := c.Get("user")
	if !exists {
		return nil, errors.New("user not authenticated")
	}

	user, ok := userVal.(*models.User)
	if !ok {
		return nil, errors.New("invalid user context")
	}

	return user, nil
}
