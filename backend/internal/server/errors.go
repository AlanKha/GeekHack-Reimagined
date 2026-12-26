package server

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/gate"
	"github.com/gin-gonic/gin"
)

// apiError is the Error schema plus its HTTP status. Message is shown to users.
type apiError struct {
	status     int
	retryAfter time.Duration
	Code       string            `json:"code"`
	Message    string            `json:"message"`
	Fields     map[string]string `json:"fields,omitempty"`
}

func (e *apiError) Error() string { return e.Code + ": " + e.Message }

func newError(status int, code, message string) *apiError {
	return &apiError{status: status, Code: code, Message: message}
}

func invalid(message string) *apiError {
	return newError(http.StatusBadRequest, "invalid_input", message)
}

func conflict(message string, fields map[string]string) *apiError {
	return &apiError{status: http.StatusConflict, Code: "conflict", Message: message, Fields: fields}
}

func rateLimited(message string, wait time.Duration) *apiError {
	return &apiError{status: http.StatusTooManyRequests, Code: "rate_limited", Message: message, retryAfter: wait}
}

var (
	errUnauthenticated = newError(http.StatusUnauthorized, "unauthenticated", "Log in to continue.")
	errBadLogin        = newError(http.StatusUnauthorized, "unauthenticated", "Incorrect email or password.")
	errBanned          = newError(http.StatusForbidden, "forbidden", "This account is banned.")
	errForbidden       = newError(http.StatusForbidden, "forbidden", "You are not allowed to do that.")
	errNotFound        = newError(http.StatusNotFound, "not_found", "That does not exist or was removed.")
	errNoRoute         = newError(http.StatusNotFound, "not_found", "No such endpoint.")
	errInternal        = newError(http.StatusInternalServerError, "internal", "Something went wrong. Please try again.")
	errUnavailable     = newError(http.StatusServiceUnavailable, "internal", "The service is temporarily unavailable.")
)

// toAPIError translates errors the client can act on, and hides all others.
func toAPIError(err error) *apiError {
	var known *apiError
	switch {
	case errors.As(err, &known):
		return known
	case errors.Is(err, database.ErrNotFound):
		return errNotFound
	case errors.Is(err, database.ErrUsernameTaken):
		return conflict("That username is taken.", map[string]string{"username": "Already taken."})
	case errors.Is(err, database.ErrEmailTaken):
		return conflict("That email already has an account.", map[string]string{"email": "Already registered."})
	case errors.Is(err, database.ErrThreadLocked):
		return conflict("This thread is locked.", nil)
	case errors.Is(err, database.ErrOpeningPost):
		return conflict("The opening post cannot be deleted. Delete the thread instead.", nil)
	case errors.Is(err, database.ErrHasReplies):
		return conflict("This thread has replies, so only a moderator can delete it.", nil)
	case errors.Is(err, gate.ErrBusy):
		return rateLimited("The server is busy. Please try again shortly.", 5*time.Second)
	default:
		return errInternal
	}
}

// fail writes err as the response and logs it if it is not the client's doing.
func fail(c *gin.Context, err error) {
	e := toAPIError(err)
	if e == errInternal {
		level := slog.LevelError
		if errors.Is(c.Request.Context().Err(), context.Canceled) {
			level = slog.LevelDebug // the client hung up
		}
		slog.Log(c, level, "request failed", "request_id", requestID(c), "route", c.FullPath(), "error", err)
	}
	if e.retryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(e.retryAfter.Seconds()))))
	}
	if e.status == http.StatusUnauthorized {
		c.Header("WWW-Authenticate", "Bearer")
	}
	c.AbortWithStatusJSON(e.status, gin.H{"error": e})
}
