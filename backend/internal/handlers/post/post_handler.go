package post

import (
	"fmt"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/authorization"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/handlers/common"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/services"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// Handler holds the datastore and service
type Handler struct {
	*common.Handler
	postService *services.PostService
}

// NewHandler creates a new handler
func NewHandler(db database.Datastore) *Handler {
	return &Handler{
		Handler:     common.NewHandler(db),
		postService: services.NewPostService(db),
	}
}

func (h *Handler) CreatePost(c *gin.Context) {
	threadID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid thread ID")
		return
	}

	var body struct {
		Content string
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

	// Use service layer for atomic operation (creates post + updates counters)
	post, err := h.postService.CreatePost(user.ID, uint(threadID), body.Content)
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to create post")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Post created", "post": post.ToSummary()})
}

func (h *Handler) GetPost(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}

	post, err := h.DB.GetPostByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Post not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"post": post})
}

func (h *Handler) UpdatePost(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}

	var body struct {
		Content string
	}

	if c.Bind(&body) != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Failed to read body")
		return
	}

	post, err := h.DB.GetPostByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Post not found")
		return
	}

	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	// Check authorization with RBAC
	checker := authorization.NewChecker()
	if !checker.CanUpdatePost(user, post) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to update this post")
		return
	}

	post.Content = body.Content
	err = h.DB.UpdatePost(post)

	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to update post")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post updated", "post": post})
}

func (h *Handler) DeletePost(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid post ID")
		return
	}

	post, err := h.DB.GetPostByID(uint(id))

	if err != nil {
		utils.RespondWithError(c, http.StatusNotFound, "Post not found")
		return
	}

	user, err := utils.GetAuthenticatedUser(c)
	if err != nil {
		utils.RespondWithError(c, http.StatusUnauthorized, err.Error())
		return
	}

	// Check authorization with RBAC
	checker := authorization.NewChecker()
	if !checker.CanDeletePost(user, post) {
		utils.RespondWithError(c, http.StatusForbidden, "You don't have permission to delete this post")
		return
	}

	// Use service layer for atomic operation (deletes post + updates counters)
	err = h.postService.DeletePost(uint(id))
	if err != nil {
		utils.RespondWithError(c, http.StatusInternalServerError, "Failed to delete post")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted"})
}

func parseUint(s string) uint {
	var i uint64
	fmt.Sscanf(s, "%d", &i)
	return uint(i)
}
