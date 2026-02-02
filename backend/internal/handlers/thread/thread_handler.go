package thread

import (
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/authorization"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/common"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/services"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// Handler holds the datastore and service
type Handler struct {
	*common.Handler
	threadService *services.ThreadService
}

// NewHandler creates a new handler
func NewHandler(db database.Datastore) *Handler {
	return &Handler{
		Handler:       common.NewHandler(db),
		threadService: services.NewThreadService(db),
	}
}

func (h *Handler) CreateThread(c *gin.Context) {
	var body struct {
		Title      string
		Content    string
		CategoryID uint
	}

	if c.Bind(&body) != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Failed to read body")
		return
	}

	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	// Use service layer for atomic operation (creates thread + updates counters)
	thread, err := h.threadService.CreateThread(user.ID, body.CategoryID, body.Title, body.Content)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to create thread")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Thread created", "thread": thread.ToSummary()})
}

func (h *Handler) GetThreads(c *gin.Context) {
	// Parse pagination parameters
	var params models.PaginationParams
	if err := c.ShouldBindQuery(&params); err != nil {
		// Use defaults if parsing fails
		params = models.NewPaginationParams(1, 20)
	} else {
		// Validate and apply defaults
		params = models.NewPaginationParams(params.Page, params.PerPage)
	}

	// Parse optional category filter
	var categoryID *uint
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		parsed, err := strconv.ParseUint(categoryIDStr, 10, 32)
		if err == nil {
			catID := uint(parsed)
			categoryID = &catID
		}
	}

	// Get paginated threads (using service)
	threads, total, err := h.threadService.GetThreadsPaginated(params, categoryID)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to get threads")
		return
	}

	// Convert to DTOs for optimized response
	summaries := make([]models.ThreadSummary, len(threads))
	for i, thread := range threads {
		summaries[i] = thread.ToSummary()
	}

	// Return paginated result
	result := models.NewPaginatedResult(summaries, params, total)
	c.JSON(http.StatusOK, result)
}

func (h *Handler) GetThread(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid thread ID")
		return
	}

	thread, err := h.DB.GetThreadByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Thread not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"thread": thread})
}

func (h *Handler) UpdateThread(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid thread ID")
		return
	}

	var body struct {
		Title   string
		Content string
	}

	if c.Bind(&body) != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Failed to read body")
		return
	}

	thread, err := h.DB.GetThreadByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Thread not found")
		return
	}

	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	// Check authorization with RBAC
	checker := authorization.NewChecker()
	if !checker.CanUpdateThread(user, thread) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to update this thread")
		return
	}

	thread.Title = body.Title
	thread.Content = body.Content

	err = h.DB.UpdateThread(thread)

	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to update thread")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Thread updated", "thread": thread})
}

func (h *Handler) DeleteThread(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid thread ID")
		return
	}

	thread, err := h.DB.GetThreadByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Thread not found")
		return
	}

	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	// Check authorization with RBAC
	checker := authorization.NewChecker()
	if !checker.CanDeleteThread(user, thread) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to delete this thread")
		return
	}

	// Use service layer for atomic operation (deletes thread + updates counters)
	err = h.threadService.DeleteThread(uint(id))
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to delete thread")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Thread deleted"})
}
