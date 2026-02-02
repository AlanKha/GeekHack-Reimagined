package category

import (
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/authorization"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/cache"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/common"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// Handler holds the datastore and cache client
type Handler struct {
	*common.Handler
	Cache *cache.RedisClient
}

// NewHandler creates a new handler
func NewHandler(db database.Datastore, cache *cache.RedisClient) *Handler {
	return &Handler{
		Handler: common.NewHandler(db),
		Cache:   cache,
	}
}

func (h *Handler) CreateCategory(c *gin.Context) {
	// Check if user has permission to create categories (admin only)
	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	checker := authorization.NewChecker()
	if !checker.CanManageCategories(user) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to create categories")
		return
	}

	var body struct {
		Name         string
		Description  string
		Slug         string
		DisplayOrder int
	}

	if c.Bind(&body) != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Failed to read body")
		return
	}

	category := models.Category{
		Name:         body.Name,
		Description:  body.Description,
		Slug:         body.Slug,
		DisplayOrder: body.DisplayOrder,
		IsActive:     true, // Default to active
	}

	err = h.DB.CreateCategory(&category)

	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to create category")
		return
	}

	// Invalidate category list cache
	if h.Cache != nil {
		_ = h.Cache.Delete(cache.CategoryKeys().All())
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Category created", "category": category.ToSummary()})
}

func (h *Handler) GetCategories(c *gin.Context) {
	var summaries []models.CategorySummary

	// Try cache first if available
	if h.Cache != nil {
		err := h.Cache.GetOrSet(
			cache.CategoryKeys().All(),
			time.Duration(cache.CategoryTTL)*time.Second,
			&summaries,
			func() (interface{}, error) {
				// Cache miss - fetch from database
				categories, err := h.DB.GetCategories()
				if err != nil {
					return nil, err
				}

				// Convert to DTOs
				result := make([]models.CategorySummary, len(categories))
				for i, cat := range categories {
					result[i] = cat.ToSummary()
				}
				return result, nil
			},
		)

		if err != nil {
			utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get categories")
			return
		}
	} else {
		// No cache - direct database query
		categories, err := h.DB.GetCategories()
		if err != nil {
			utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get categories")
			return
		}

		summaries = make([]models.CategorySummary, len(categories))
		for i, cat := range categories {
			summaries[i] = cat.ToSummary()
		}
	}

	// Return paginated response format for frontend compatibility
	c.JSON(http.StatusOK, gin.H{
		"data":        summaries,
		"page":        1,
		"per_page":    len(summaries),
		"total":       len(summaries),
		"total_pages": 1,
	})
}

func (h *Handler) GetCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := h.DB.GetCategoryByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Category not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"category": category.ToSummary()})
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	// Check if user has permission to update categories (admin only)
	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	checker := authorization.NewChecker()
	if !checker.CanManageCategories(user) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to update categories")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var body struct {
		Name        string
		Description string
	}

	if c.Bind(&body) != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Failed to read body")
		return
	}

	category, err := h.DB.GetCategoryByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Category not found")
		return
	}

	category.Name = body.Name
	category.Description = body.Description

	err = h.DB.UpdateCategory(category)

	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to update category")
		return
	}

	// Invalidate cache
	if h.Cache != nil {
		_ = h.Cache.Delete(cache.CategoryKeys().All())
		_ = h.Cache.Delete(cache.CategoryKeys().ByID(uint(id)))
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category updated", "category": category})
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	// Check if user has permission to delete categories (admin only)
	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	checker := authorization.NewChecker()
	if !checker.CanManageCategories(user) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to delete categories")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	category, err := h.DB.GetCategoryByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Category not found")
		return
	}

	err = h.DB.DeleteCategory(category)

	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to delete category")
		return
	}

	// Invalidate cache
	if h.Cache != nil {
		_ = h.Cache.Delete(cache.CategoryKeys().All())
		_ = h.Cache.Delete(cache.CategoryKeys().ByID(uint(id)))
		// Also invalidate thread lists for this category
		_ = h.Cache.DeletePattern(cache.CategoryKeys().Threads(uint(id), 0))
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted"})
}
