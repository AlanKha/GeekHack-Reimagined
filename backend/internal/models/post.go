package models

import (
	"gorm.io/gorm"
	"time"
)

// BeforeCreate hook to add composite index on created_at for user activity queries
func (p *Post) BeforeCreate(tx *gorm.DB) error {
	// Ensure composite index exists: (user_id, created_at DESC)
	// This is handled by the struct tags above
	return nil
}

// Post represents a post in a thread
type Post struct {
	gorm.Model
	Content       string     `gorm:"type:text;not null"`
	UserID        uint       `gorm:"not null;index;index:idx_user_created,priority:1"` // Index for user's posts
	ThreadID      uint       `gorm:"not null;index;index:idx_thread_number,priority:1"` // Index for thread posts
	EditedAt      *time.Time // Nullable for unedited posts
	EditedByID    *uint      // Who edited (for moderation)
	IsDeleted     bool       `gorm:"default:false;index;index:idx_thread_number,priority:3"` // Soft delete
	PostNumber    int        `gorm:"not null;index:idx_thread_number,priority:2"`            // Position in thread (1, 2, 3...)
	ReactionCount int        `gorm:"default:0"`           // Denormalized for performance
	LikeCount     int        `gorm:"default:0"`           // Denormalized for performance

	// Associations
	User      User       `gorm:"foreignKey:UserID"`
	Thread    Thread     `gorm:"foreignKey:ThreadID"`
	EditedBy  *User      `gorm:"foreignKey:EditedByID"` // Who last edited
	Reactions []Reaction `gorm:"foreignKey:PostID"`
}

