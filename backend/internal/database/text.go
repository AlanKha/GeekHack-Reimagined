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
	mdStrong  = regexp.MustCompile("\\*\\*|__|~~|`")
	mdEmStar  = regexp.MustCompile(`\*(\S(?:[^*\n]*\S)?)\*`)
	mdEmUnder = regexp.MustCompile(`(^|[\s(])_([^_\n]+)_($|[\s).,;:!?])`)
)

// plainText removes the common markdown syntax and collapses whitespace. It is
// for previews only; the result is plain text and never treated as HTML.
func plainText(markdown string) string {
	s := mdFence.ReplaceAllString(markdown, "")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdRule.ReplaceAllString(s, "")
	s = mdPrefix.ReplaceAllString(s, "")
	s = mdStrong.ReplaceAllString(s, "")
	s = mdEmStar.ReplaceAllString(s, "$1")
	s = mdEmUnder.ReplaceAllString(s, "$1$2$3")
	return strings.Join(strings.Fields(s), " ")
}

const excerptLength = 160

// Excerpt returns the start of a post as plain text, cut at a word boundary.
func Excerpt(markdown string) string {
	s := plainText(markdown)
	if utf8.RuneCountInString(s) <= excerptLength {
		return s
	}
	cut := string([]rune(s)[:excerptLength-1])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:") + "…"
}
