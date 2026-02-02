package services

import (
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"gorm.io/gorm"
)

// PostService handles post business logic
type PostService struct {
	db database.Datastore
}

// NewPostService creates a new post service
func NewPostService(db database.Datastore) *PostService {
	return &PostService{db: db}
}

// CreatePost creates a post and atomically updates counters
func (s *PostService) CreatePost(userID, threadID uint, content string) (*models.Post, error) {
	dbClient, ok := s.db.(*database.DBClient)
	if !ok {
		return nil, gorm.ErrInvalidDB
	}

	var post *models.Post

	err := dbClient.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Get current thread to calculate post number
		var thread models.Thread
		if err := tx.First(&thread, threadID).Error; err != nil {
			return err
		}

		// 2. Create the post
		post = &models.Post{
			Content:    content,
			UserID:     userID,
			ThreadID:   threadID,
			PostNumber: thread.PostCount + 1,
			IsDeleted:  false,
		}

		if err := tx.Create(post).Error; err != nil {
			return err
		}

		// 3. Update thread counters and last activity
		now := time.Now()
		if err := tx.Model(&models.Thread{}).
			Where("id = ?", threadID).
			Updates(map[string]interface{}{
				"post_count":      gorm.Expr("post_count + ?", 1),
				"reply_count":     gorm.Expr("reply_count + ?", 1),
				"last_activity":   now,
				"last_post_id":    post.ID,
				"last_post_user_id": userID,
			}).Error; err != nil {
			return err
		}

		// 4. Increment user post count
		if err := tx.Model(&models.User{}).
			Where("id = ?", userID).
			UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).
			Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return post, nil
}

// DeletePost soft deletes a post and atomically updates counters
func (s *PostService) DeletePost(postID uint) error {
	dbClient, ok := s.db.(*database.DBClient)
	if !ok {
		return gorm.ErrInvalidDB
	}

	return dbClient.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Get the post first
		var post models.Post
		if err := tx.First(&post, postID).Error; err != nil {
			return err
		}

		// 2. Mark post as deleted (soft delete for content moderation)
		if err := tx.Model(&post).UpdateColumn("is_deleted", true).Error; err != nil {
			return err
		}

		// 3. Decrement thread counters
		if err := tx.Model(&models.Thread{}).
			Where("id = ?", post.ThreadID).
			Updates(map[string]interface{}{
				"post_count":  gorm.Expr("post_count - ?", 1),
				"reply_count": gorm.Expr("reply_count - ?", 1),
			}).Error; err != nil {
			return err
		}

		// 4. Decrement user post count
		if err := tx.Model(&models.User{}).
			Where("id = ?", post.UserID).
			UpdateColumn("post_count", gorm.Expr("post_count - ?", 1)).
			Error; err != nil {
			return err
		}

		return nil
	})
}

// UpdatePost updates a post
func (s *PostService) UpdatePost(post *models.Post) error {
	return s.db.UpdatePost(post)
}

// GetPost retrieves a post by ID
func (s *PostService) GetPost(id uint) (*models.Post, error) {
	return s.db.GetPostByID(id)
}
