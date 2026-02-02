package database

import (
	"fmt"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

// DBClient holds the database connection
type DBClient struct {
	DB *gorm.DB
}

// NewDBClient creates a new database client
func NewDBClient() (Datastore, error) {
	// Use local PostgreSQL configuration instead of Supabase
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")

	// Default to local development values if not set
	if dbHost == "" {
		dbHost = "localhost"
	}
	if dbUser == "" {
		dbUser = "geekhack"
	}
	if dbPassword == "" {
		dbPassword = "geekhack_dev_password"
	}
	if dbName == "" {
		dbName = "geekhack"
	}
	if dbPort == "" {
		dbPort = "5432"
	}

	// Use sslmode=disable for local development
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbHost, dbUser, dbPassword, dbName, dbPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	fmt.Println("Connection Opened to Database")

	// Configure connection pool for optimal performance
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns sets the maximum number of open connections to the database
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused
	sqlDB.SetConnMaxLifetime(time.Hour)

	// SetConnMaxIdleTime sets the maximum amount of time a connection may be idle
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	fmt.Println("Connection Pool Configured (MaxIdle: 10, MaxOpen: 100)")
	err = db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Thread{},
		&models.Post{},
		&models.Reaction{},
		&models.ModerationLog{},
		&models.UserSession{},
	)
	if err != nil {
		return nil, err
	}
	fmt.Println("Database Migrated")

	return &DBClient{DB: db}, nil
}

// CreateUser creates a new user
func (c *DBClient) CreateUser(user *models.User) error {
	return c.DB.Create(user).Error
}

// GetUserByEmail retrieves a user by email
func (c *DBClient) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	result := c.DB.First(&user, "email = ?", email)
	return &user, result.Error
}

// CreateThread creates a new thread
func (c *DBClient) CreateThread(thread *models.Thread) error {
	return c.DB.Create(thread).Error
}

// GetThreads retrieves all threads (deprecated - use GetThreadsPaginated)
func (c *DBClient) GetThreads() ([]models.Thread, error) {
	var threads []models.Thread
	result := c.DB.Preload("User").Find(&threads)
	return threads, result.Error
}

// GetThreadsPaginated retrieves threads with pagination and optional filtering
func (c *DBClient) GetThreadsPaginated(pagination models.PaginationParams, categoryID *uint) ([]models.Thread, int64, error) {
	var threads []models.Thread
	var total int64

	query := c.DB.Model(&models.Thread{})

	// Filter by category if provided
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	// Count total before pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and sorting (newest first, pinned threads at top)
	result := query.
		Order("pinned DESC, last_activity DESC").
		Offset(pagination.Offset()).
		Limit(pagination.Limit()).
		Preload("User").
		Find(&threads)

	return threads, total, result.Error
}

// GetThreadByID retrieves a thread by ID
func (c *DBClient) GetThreadByID(id uint) (*models.Thread, error) {
	var thread models.Thread
	result := c.DB.Preload("User").Preload("Posts.User").First(&thread, id)
	return &thread, result.Error
}

// UpdateThread updates a thread
func (c *DBClient) UpdateThread(thread *models.Thread) error {
	return c.DB.Save(thread).Error
}

// DeleteThread deletes a thread
func (c *DBClient) DeleteThread(thread *models.Thread) error {
	return c.DB.Delete(thread).Error
}

// CreatePost creates a new post
func (c *DBClient) CreatePost(post *models.Post) error {
	return c.DB.Create(post).Error
}

// GetPostByID retrieves a post by ID
func (c *DBClient) GetPostByID(id uint) (*models.Post, error) {
	var post models.Post
	result := c.DB.Preload("User").First(&post, id)
	return &post, result.Error
}

// UpdatePost updates a post
func (c *DBClient) UpdatePost(post *models.Post) error {
	return c.DB.Save(post).Error
}

// DeletePost deletes a post
func (c *DBClient) DeletePost(post *models.Post) error {
	return c.DB.Delete(post).Error
}

// GetUserByID retrieves a user by ID
func (c *DBClient) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	result := c.DB.First(&user, id)
	return &user, result.Error
}

// UpdateUser updates a user
func (c *DBClient) UpdateUser(user *models.User) error {
	return c.DB.Save(user).Error
}

// CreateCategory creates a new category
func (c *DBClient) CreateCategory(category *models.Category) error {
	return c.DB.Create(category).Error
}

// GetCategories retrieves all categories
func (c *DBClient) GetCategories() ([]models.Category, error) {
	var categories []models.Category
	result := c.DB.Find(&categories)
	return categories, result.Error
}

// GetCategoryByID retrieves a category by ID
func (c *DBClient) GetCategoryByID(id uint) (*models.Category, error) {
	var category models.Category
	result := c.DB.First(&category, id)
	return &category, result.Error
}

// UpdateCategory updates a category
func (c *DBClient) UpdateCategory(category *models.Category) error {
	return c.DB.Save(category).Error
}

// DeleteCategory deletes a category
func (c *DBClient) DeleteCategory(category *models.Category) error {
	return c.DB.Delete(category).Error
}

// CreateReaction creates a new reaction
func (c *DBClient) CreateReaction(reaction *models.Reaction) error {
	return c.DB.Create(reaction).Error
}

// GetReactionsByPostID retrieves all reactions for a post
func (c *DBClient) GetReactionsByPostID(postID uint) ([]models.Reaction, error) {
	var reactions []models.Reaction
	result := c.DB.Find(&reactions, "post_id = ?", postID)
	return reactions, result.Error
}

// CreateModerationLog creates a new moderation log
func (c *DBClient) CreateModerationLog(moderationLog *models.ModerationLog) error {
	return c.DB.Create(moderationLog).Error
}

// GetModerationLogs retrieves all moderation logs (deprecated - use GetModerationLogsPaginated)
func (c *DBClient) GetModerationLogs() ([]models.ModerationLog, error) {
	var moderationLogs []models.ModerationLog
	result := c.DB.Find(&moderationLogs)
	return moderationLogs, result.Error
}

// GetModerationLogsPaginated retrieves moderation logs with pagination
func (c *DBClient) GetModerationLogsPaginated(pagination models.PaginationParams) ([]models.ModerationLog, int64, error) {
	var moderationLogs []models.ModerationLog
	var total int64

	// Count total
	if err := c.DB.Model(&models.ModerationLog{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and sorting (newest first)
	result := c.DB.
		Order("created_at DESC").
		Offset(pagination.Offset()).
		Limit(pagination.Limit()).
		Find(&moderationLogs)

	return moderationLogs, total, result.Error
}
