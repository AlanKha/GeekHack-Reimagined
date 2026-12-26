package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// maxBody fits the longest post (20,000 characters) with every one escaped.
const maxBody = 256 << 10

const (
	maxEmail       = 254
	defaultPerPage = 20
	maxPerPage     = 100
)

var (
	usernamePattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{3,24}$`)
	slugPattern       = regexp.MustCompile(`^[a-z0-9-]{1,100}$`)
	leadingBlankLines = regexp.MustCompile(`^(?:[^\S\n]*\n)+`)
)

// decode reads exactly one JSON object with only known fields into dst.
func decode(c *gin.Context, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxBody))
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		if _, err = dec.Token(); err == io.EOF {
			return nil
		}
	}

	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(err, &tooLarge):
		return newError(http.StatusRequestEntityTooLarge, "invalid_input", "The request is too large.")
	case errors.As(err, &wrongType) && wrongType.Field != "":
		return fieldErrors{wrongType.Field: "Has the wrong type."}.err()
	case err != nil && strings.HasPrefix(err.Error(), "json: unknown field "):
		return invalid("Unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field ") + ".")
	default:
		return invalid("The request body must be a single JSON object.")
	}
}

// fieldErrors collects one message per invalid field.
type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, message string) {
	if _, seen := f[field]; !ok && !seen {
		f[field] = message
	}
}

// text checks length in characters, as the spec does, and rejects invalid
// UTF-8 and control characters. Postgres cannot store the former or NUL, and
// nobody needs the others.
func (f fieldErrors) text(field, value string, minLen, maxLen int) {
	n := utf8.RuneCountInString(value)
	f.check(n >= minLen, field, "Must be at least "+plural(minLen)+".")
	f.check(n <= maxLen, field, "Must be at most "+plural(maxLen)+".")
	f.check(utf8.ValidString(value) && !strings.ContainsFunc(value, isDisallowed), field, "Contains characters that are not allowed.")
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	e := invalid("Please check the highlighted fields.")
	e.Fields = f
	return e
}

func plural(n int) string {
	if n == 1 {
		return "1 character"
	}
	return strconv.Itoa(n) + " characters"
}

func isDisallowed(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }

// cleanLine collapses whitespace, for titles and other single-line input.
func cleanLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// cleanText normalizes line endings and trims blank lines around the text. It
// keeps the first line's indentation, which is significant in Markdown.
func cleanText(s string) string {
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s)
	s = strings.TrimRightFunc(s, unicode.IsSpace)
	return leadingBlankLines.ReplaceAllString(s, "")
}

func cleanEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && len(s) <= maxEmail && !strings.ContainsFunc(s, unicode.IsControl)
}

// The path helpers answer 404 for values that cannot name anything.

func pathID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errNotFound
	}
	return id, nil
}

func pathUsername(c *gin.Context) (string, error) {
	name := c.Param("username")
	if !usernamePattern.MatchString(name) {
		return "", errNotFound
	}
	return name, nil
}

// queryCategory returns the optional category filter.
func queryCategory(c *gin.Context) (string, error) {
	slug := c.Query("category")
	if slug != "" && !slugPattern.MatchString(slug) {
		return "", errNotFound
	}
	return slug, nil
}

func queryPage(c *gin.Context) (models.PageRequest, error) {
	bad := fieldErrors{}
	number := func(name string, fallback, limit int) int {
		raw, ok := c.GetQuery(name)
		if !ok {
			return fallback
		}
		n, err := strconv.Atoi(raw)
		bad.check(err == nil && n >= 1 && n <= limit, name, "Must be a number from 1 to "+strconv.Itoa(limit)+".")
		return n
	}
	p := models.PageRequest{
		Page:    number("page", 1, 1_000_000),
		PerPage: number("per_page", defaultPerPage, maxPerPage),
	}
	return p, bad.err()
}
