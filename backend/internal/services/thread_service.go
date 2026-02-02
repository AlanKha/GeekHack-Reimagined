package services

import (
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"gorm.io/gorm"
)

// ThreadService handles thread business logic
type ThreadService struct {
	db database.Datastore
}

// NewThreadService creates a new thread service
func NewThreadService(db database.Datastore) *ThreadService {
	return &ThreadService{db: db}
}

// CreateThread creates a thread and atomically updates counters
func (s *ThreadService) CreateThread(userID, categoryID uint, title, content string) (*models.Thread, error) {
	// Get the underlying *gorm.DB for transaction support
	dbClient, ok := s.db.(*database.DBClient)
	if !ok {
		return nil, gorm.ErrInvalidDB
	}

	var thread *models.Thread

	// Use transaction to ensure atomicity
	err := dbClient.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		// 1. Create the thread
		thread = &models.Thread{
			Title:        title,
			Content:      content,
			UserID:       userID,
			CategoryID:   categoryID,
			PostCount:    1, // Original post counts as 1
			ReplyCount:   0,
			LastActivity: now,
			IsActive:     true,
		}

		if err := tx.Create(thread).Error; err != nil {
			return err
		}

		// 2. Increment category thread count
		if err := tx.Model(&models.Category{}).
			Where("id = ?", categoryID).
			UpdateColumn("thread_count", gorm.Expr("thread_count + ?", 1)).
			Error; err != nil {
			return err
		}

		// 3. Increment user thread count
		if err := tx.Model(&models.User{}).
			Where("id = ?", userID).
			UpdateColumn("thread_count", gorm.Expr("thread_count + ?", 1)).
			Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return thread, nil
}

// DeleteThread deletes a thread and atomically updates counters
func (s *ThreadService) DeleteThread(threadID uint) error {
	dbClient, ok := s.db.(*database.DBClient)
	if !ok {
		return gorm.ErrInvalidDB
	}

	return dbClient.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Get the thread first
		var thread models.Thread
		if err := tx.First(&thread, threadID).Error; err != nil {
			return err
		}

		// 2. Delete the thread
		if err := tx.Delete(&thread).Error; err != nil {
			return err
		}

		// 3. Decrement category thread count
		if err := tx.Model(&models.Category{}).
			Where("id = ?", thread.CategoryID).
			UpdateColumn("thread_count", gorm.Expr("thread_count - ?", 1)).
			Error; err != nil {
			return err
		}

		// 4. Decrement user thread count
		if err := tx.Model(&models.User{}).
			Where("id = ?", thread.UserID).
			UpdateColumn("thread_count", gorm.Expr("thread_count - ?", 1)).
			Error; err != nil {
			return err
		}

		return nil
	})
}

// UpdateThread updates a thread
func (s *ThreadService) UpdateThread(thread *models.Thread) error {
	return s.db.UpdateThread(thread)
}

// GetThread retrieves a thread by ID
func (s *ThreadService) GetThread(id uint) (*models.Thread, error) {
	return s.db.GetThreadByID(id)
}

// GetThreadsPaginated retrieves paginated threads
func (s *ThreadService) GetThreadsPaginated(pagination models.PaginationParams, categoryID *uint) ([]models.Thread, int64, error) {
	return s.db.GetThreadsPaginated(pagination, categoryID)
}
