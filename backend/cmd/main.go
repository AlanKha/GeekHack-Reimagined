package main

import (
	"log"
	"net/http"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/cache"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/auth"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/category"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/moderation_log"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/post"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/reaction"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/thread"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/user"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	db, err := database.NewDBClient()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Redis cache (optional - gracefully degrade if unavailable)
	redisCache, err := cache.NewRedisClient()
	if err != nil {
		log.Printf("Warning: Redis cache unavailable: %v", err)
		log.Printf("Continuing without cache (performance will be degraded)")
		redisCache = nil
	}

	authHandler := auth.NewHandler(db)
	m := middleware.NewMiddleware(db)

	// Create rate limiters
	// Auth endpoints: 100 requests per minute per IP
	authRateLimiter := middleware.NewRateLimiter(100, 1*time.Minute)
	// General API: 1000 requests per minute per IP
	apiRateLimiter := middleware.NewRateLimiter(1000, 1*time.Minute)

	r := gin.Default()

	// CORS configuration - allow frontend origins
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Apply general rate limiter to all routes
	r.Use(apiRateLimiter.Middleware())

	// Auth routes with stricter rate limiting
	authRoutes := r.Group("/api")
	authRoutes.Use(authRateLimiter.Middleware())
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	r.GET("/api/validate", m.RequireAuth, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "I'm logged in"})
	})

	// Thread Routes
	threadHandler := thread.NewHandler(db)
	r.POST("/api/threads", m.RequireAuth, threadHandler.CreateThread)
	r.GET("/api/threads", threadHandler.GetThreads)
	r.GET("/api/threads/:id", threadHandler.GetThread)
	r.PUT("/api/threads/:id", m.RequireAuth, threadHandler.UpdateThread)
	r.DELETE("/api/threads/:id", m.RequireAuth, threadHandler.DeleteThread)

	// Post Routes
	postHandler := post.NewHandler(db)
	r.POST("/api/threads/:id/posts", m.RequireAuth, postHandler.CreatePost)
	r.GET("api/posts/:id", postHandler.GetPost)
	r.PUT("/api/posts/:id", m.RequireAuth, postHandler.UpdatePost)
	r.DELETE("/api/posts/:id", m.RequireAuth, postHandler.DeletePost)

	// User Routes
	userHandler := user.NewHandler(db)
	r.GET("/api/users/:id", userHandler.GetUser)
	r.PUT("/api/users/:id", m.RequireAuth, userHandler.UpdateUser)

	// Category Routes (with caching)
	categoryHandler := category.NewHandler(db, redisCache)
	r.POST("/api/categories", m.RequireAuth, categoryHandler.CreateCategory)
	r.GET("/api/categories", categoryHandler.GetCategories)
	r.GET("/api/categories/:id", categoryHandler.GetCategory)
	r.PUT("/api/categories/:id", m.RequireAuth, categoryHandler.UpdateCategory)
	r.DELETE("/api/categories/:id", m.RequireAuth, categoryHandler.DeleteCategory)

	// Reaction Routes
	reactionHandler := reaction.NewHandler(db)
	r.POST("/api/posts/:id/reactions", m.RequireAuth, reactionHandler.CreateReaction)
	r.GET("/api/posts/:id/reactions", reactionHandler.GetReactions)

	// Moderation Log Routes
	moderationLogHandler := moderation_log.NewHandler(db)
	r.POST("/api/moderation-logs", m.RequireAuth, moderationLogHandler.CreateModerationLog)
	r.GET("/api/moderation-logs", m.RequireAuth, moderationLogHandler.GetModerationLogs)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
