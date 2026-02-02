package cache

import "fmt"

// Cache key generation functions
// Centralized to ensure consistency and easy invalidation

// CategoryKeys generates cache keys for categories
func CategoryKeys() struct {
	All      func() string
	ByID     func(id uint) string
	BySlug   func(slug string) string
	Threads  func(id uint, page int) string
	Pattern  func() string
} {
	return struct {
		All      func() string
		ByID     func(id uint) string
		BySlug   func(slug string) string
		Threads  func(id uint, page int) string
		Pattern  func() string
	}{
		All:      func() string { return "categories:all" },
		ByID:     func(id uint) string { return fmt.Sprintf("category:%d", id) },
		BySlug:   func(slug string) string { return fmt.Sprintf("category:slug:%s", slug) },
		Threads:  func(id uint, page int) string { return fmt.Sprintf("threads:category:%d:page:%d", id, page) },
		Pattern:  func() string { return "category:*" },
	}
}

// ThreadKeys generates cache keys for threads
func ThreadKeys() struct {
	ByID     func(id uint) string
	All      func(page int) string
	Pattern  func() string
} {
	return struct {
		ByID     func(id uint) string
		All      func(page int) string
		Pattern  func() string
	}{
		ByID:     func(id uint) string { return fmt.Sprintf("thread:%d", id) },
		All:      func(page int) string { return fmt.Sprintf("threads:all:page:%d", page) },
		Pattern:  func() string { return "thread*" },
	}
}

// UserKeys generates cache keys for users
func UserKeys() struct {
	ByID     func(id uint) string
	ByEmail  func(email string) string
	Pattern  func() string
} {
	return struct {
		ByID     func(id uint) string
		ByEmail  func(email string) string
		Pattern  func() string
	}{
		ByID:     func(id uint) string { return fmt.Sprintf("user:%d", id) },
		ByEmail:  func(email string) string { return fmt.Sprintf("user:email:%s", email) },
		Pattern:  func() string { return "user:*" },
	}
}

// Cache TTL constants
const (
	// CategoryTTL - categories change rarely
	CategoryTTL = 30 * 60 // 30 minutes

	// ThreadListTTL - thread lists update frequently
	ThreadListTTL = 5 * 60 // 5 minutes

	// ThreadDetailTTL - thread details with posts
	ThreadDetailTTL = 2 * 60 // 2 minutes

	// UserTTL - user profiles
	UserTTL = 60 * 60 // 1 hour
)
