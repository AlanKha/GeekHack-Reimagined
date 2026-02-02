package services

import (
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// CategoryService handles category business logic
type CategoryService struct {
	db database.Datastore
}

// NewCategoryService creates a new category service
func NewCategoryService(db database.Datastore) *CategoryService {
	return &CategoryService{db: db}
}

// CreateCategory creates a new category
func (s *CategoryService) CreateCategory(name, description, slug string, displayOrder int) (*models.Category, error) {
	category := &models.Category{
		Name:         name,
		Description:  description,
		Slug:         slug,
		DisplayOrder: displayOrder,
		IsActive:     true,
	}

	if err := s.db.CreateCategory(category); err != nil {
		return nil, err
	}

	return category, nil
}

// UpdateCategory updates a category
func (s *CategoryService) UpdateCategory(category *models.Category) error {
	return s.db.UpdateCategory(category)
}

// DeleteCategory deletes a category
func (s *CategoryService) DeleteCategory(categoryID uint) error {
	category, err := s.db.GetCategoryByID(categoryID)
	if err != nil {
		return err
	}

	return s.db.DeleteCategory(category)
}

// GetCategory retrieves a category by ID
func (s *CategoryService) GetCategory(id uint) (*models.Category, error) {
	return s.db.GetCategoryByID(id)
}

// GetCategories retrieves all categories
func (s *CategoryService) GetCategories() ([]models.Category, error) {
	return s.db.GetCategories()
}
