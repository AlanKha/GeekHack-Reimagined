package services

import (
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// UserService handles user business logic
type UserService struct {
	db database.Datastore
}

// NewUserService creates a new user service
func NewUserService(db database.Datastore) *UserService {
	return &UserService{db: db}
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id uint) (*models.User, error) {
	return s.db.GetUserByID(id)
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	return s.db.GetUserByEmail(email)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(user *models.User) error {
	return s.db.UpdateUser(user)
}

// CreateUser creates a new user
func (s *UserService) CreateUser(user *models.User) error {
	return s.db.CreateUser(user)
}
