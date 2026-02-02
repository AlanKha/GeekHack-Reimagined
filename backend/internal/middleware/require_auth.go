package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Middleware holds the datastore
type Middleware struct {
	DB database.Datastore
}

// NewMiddleware creates a new middleware
func NewMiddleware(db database.Datastore) *Middleware {
	return &Middleware{DB: db}
}

func (m *Middleware) RequireAuth(c *gin.Context) {
	var tokenString string
	// Check for token in cookie
	cookie, err := c.Cookie("Authorization")
	if err == nil {
		tokenString = cookie
	} else {
		// Check for token in header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Printf("[AUTH] missing Authorization header/cookie (%s %s)", c.Request.Method, c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization token missing"})
			return
		}
		// Split the header to get the token part
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			log.Printf("[AUTH] malformed Authorization header '%s' (%s %s)", authHeader, c.Request.Method, c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "malformed authorization header"})
			return
		}
		tokenString = parts[1]
	}

	// Get JWT_SECRET from environment variables
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Printf("[AUTH] JWT_SECRET not configured (%s %s)", c.Request.Method, c.Request.URL.Path)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "JWT_SECRET not configured"})
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		log.Printf("[AUTH] token parse error: %v (%s %s)", err, c.Request.Method, c.Request.URL.Path)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	if !token.Valid {
		log.Printf("[AUTH] token invalid (%s %s)", c.Request.Method, c.Request.URL.Path)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if ok {
		// Check token expiration (library already validates, this is just extra & more explicit logging)
		if exp, hasExp := claims["exp"].(float64); hasExp {
			if float64(time.Now().Unix()) > exp {
				log.Printf("[AUTH] token expired (%s %s)", c.Request.Method, c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token expired"})
				return
			}
		}

		subject, _ := claims["sub"].(string)
		if subject == "" {
			log.Printf("[AUTH] token missing subject (%s %s)", c.Request.Method, c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token subject missing"})
			return
		}

		// Parse user ID from subject (JWT now uses user ID instead of email)
		userID, err := strconv.ParseUint(subject, 10, 32)
		if err != nil {
			log.Printf("[AUTH] invalid user ID in subject '%s' (%s %s)", subject, c.Request.Method, c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token subject"})
			return
		}

		// Find the user by ID
		user, err := m.DB.GetUserByID(uint(userID))
		if err != nil || user == nil || user.ID == 0 {
			log.Printf("[AUTH] user not found for ID %d (%s %s)", userID, c.Request.Method, c.Request.URL.Path)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		// Attach the user to the request context
		c.Set("user", user)

		log.Printf("[AUTH] authorized user %s (id=%d) (%s %s)", user.Email, user.ID, c.Request.Method, c.Request.URL.Path)
		// Continue to the next handler
		c.Next()
	} else {
		log.Printf("[AUTH] token claims not MapClaims (%s %s)", c.Request.Method, c.Request.URL.Path)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
	}
}
