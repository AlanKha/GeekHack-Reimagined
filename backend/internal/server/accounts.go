package server

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/auth"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/gin-gonic/gin"
)

const sessionLifetime = 30 * 24 * time.Hour

func (s *Server) register(c *gin.Context) error {
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	username, email := strings.TrimSpace(body.Username), cleanEmail(body.Email)
	bad := fieldErrors{}
	bad.check(usernamePattern.MatchString(username), "username", "Use 3 to 24 letters, digits, hyphens or underscores.")
	bad.check(validEmail(email), "email", "Enter a valid email address.")
	bad.text("password", body.Password, 8, auth.MaxPasswordBytes)
	bad.check(len(body.Password) <= auth.MaxPasswordBytes, "password", "Is too long. Accented letters and emoji count more than once.")
	if err := bad.err(); err != nil {
		return err
	}

	ctx := c.Request.Context()
	hash, err := s.passwords.Hash(ctx, body.Password)
	if err != nil {
		return err
	}
	me, err := s.store.CreateUser(ctx, username, email, hash)
	if err != nil {
		return err
	}
	s.cache.Delete(ctx, keyStats)
	return s.startSession(c, http.StatusCreated, me)
}

func (s *Server) login(c *gin.Context) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	ctx, email, bad := c.Request.Context(), cleanEmail(body.Email), fieldErrors{}
	bad.text("email", email, 0, maxEmail)
	bad.text("password", body.Password, 0, auth.MaxPasswordBytes)
	if err := bad.err(); err != nil {
		return err
	}

	// An unknown email takes the same path as a wrong password: Verify burns
	// the same time on an empty hash, and the answer is identical.
	var creds models.Credentials
	if validEmail(email) {
		var err error
		creds, err = s.store.CredentialsByEmail(ctx, email)
		if err != nil && !errors.Is(err, database.ErrNotFound) {
			return err
		}
	}
	ok, err := s.passwords.Verify(ctx, creds.PasswordHash, body.Password)
	if err != nil {
		return err
	}
	if !ok {
		return errBadLogin
	}
	if creds.Me.Banned {
		return errBanned
	}
	return s.startSession(c, http.StatusOK, creds.Me)
}

func (s *Server) startSession(c *gin.Context, status int, me models.Me) error {
	token, hash := auth.NewToken()
	expires := time.Now().Add(sessionLifetime).UTC().Truncate(time.Second)
	err := s.store.CreateSession(c.Request.Context(), me.ID, hash, expires)
	if errors.Is(err, database.ErrNotFound) {
		return errBanned // banned since the credentials were read
	}
	if err != nil {
		return err
	}
	c.JSON(status, models.Session{Token: token, ExpiresAt: expires, User: me})
	return nil
}

// sessionHash returns the stored form of the request's bearer token.
func sessionHash(c *gin.Context) ([]byte, bool) {
	scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return nil, false
	}
	return auth.HashToken(token)
}

func (s *Server) authenticate(c *gin.Context) (models.Me, error) {
	hash, ok := sessionHash(c)
	if !ok {
		return models.Me{}, errUnauthenticated
	}
	me, err := s.store.SessionUser(c.Request.Context(), hash)
	if errors.Is(err, database.ErrNotFound) {
		return models.Me{}, errUnauthenticated
	}
	c.Set(keyUserID, me.ID)
	return me, err
}

func (s *Server) logout(c *gin.Context, _ models.Me) error {
	hash, _ := sessionHash(c)
	if err := s.store.DeleteSession(c.Request.Context(), hash); err != nil && !errors.Is(err, database.ErrNotFound) {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

func (s *Server) getMe(c *gin.Context, me models.Me) error {
	c.JSON(http.StatusOK, me)
	return nil
}

func (s *Server) updateMe(c *gin.Context, me models.Me) error {
	var body struct {
		Signature *string `json:"signature"`
	}
	if err := decode(c, &body); err != nil {
		return err
	}
	if body.Signature == nil {
		return fieldErrors{"signature": "Is required."}.err()
	}
	signature, bad := cleanText(*body.Signature), fieldErrors{}
	bad.text("signature", signature, 0, 200)
	if err := bad.err(); err != nil {
		return err
	}
	updated, err := s.store.UpdateSignature(c.Request.Context(), me.ID, signature)
	return reply(c, http.StatusOK, updated, err)
}
