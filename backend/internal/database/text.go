package database

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	mdFence   = regexp.MustCompile("(?m)^\\s*(```|~~~).*$")
	mdLink    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)\s]*(?:\s+"[^"]*")?\)`)
	mdRule    = regexp.MustCompile(`(?m)^[ \t]*(?:\|?[ \t]*:?-{3,}:?[ \t]*)+\|?[ \t]*$`) // also table rulers
	mdPrefix  = regexp.MustCompile(`(?m)^[ \t]*(?:(?:>|#{1,6}|[-*+]|\d{1,3}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?|>)+`)
	mdEmStar  = regexp.MustCompile(`\*(\S(?:[^*\n]*\S)?)\*`)
	mdEmUnder = regexp.MustCompile(`(^|[\s(])_([^_\n]+)_($|[\s).,;:!?])`)

	mdStrong = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "")
)

// plainText removes the common markdown syntax and collapses whitespace. It is
// for previews only; the result is plain text and never treated as HTML.
//
// Most posts use little markdown and the expressions are slow, so each runs only
// if the text has the characters it needs.
func plainText(markdown string) string {
	s := markdown
	if strings.Contains(s, "```") || strings.Contains(s, "~~~") {
		s = mdFence.ReplaceAllString(s, "")
	}
	if strings.Contains(s, "](") {
		s = mdLink.ReplaceAllString(s, "$1")
	}
	if strings.Contains(s, "---") {
		s = mdRule.ReplaceAllString(s, "")
	}
	if hasLinePrefix(s) {
		s = mdPrefix.ReplaceAllString(s, "")
	}
	s = mdStrong.Replace(s)
	if strings.Contains(s, "*") {
		s = mdEmStar.ReplaceAllString(s, "$1")
	}
	if strings.Contains(s, "_") {
		s = mdEmUnder.ReplaceAllString(s, "$1$2$3")
	}
	return strings.Join(strings.Fields(s), " ")
}

// hasLinePrefix reports whether some line starts with a character that mdPrefix
// could match: a quote, heading, bullet or number.
func hasLinePrefix(s string) bool {
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimLeft(line, " \t")
		if line != "" && strings.IndexByte(">#-*+0123456789", line[0]) >= 0 {
			return true
		}
	}
	return false
}

const excerptLength = 160

// Excerpt returns the start of a post as plain text, cut at a word boundary.
func Excerpt(markdown string) string { return shorten(plainText(markdown)) }

func shorten(s string) string {
	if utf8.RuneCountInString(s) <= excerptLength {
		return s
	}
	cut := string([]rune(s)[:excerptLength-1])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:") + "…"
}
