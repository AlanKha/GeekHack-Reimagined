package database

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestExcerpt(t *testing.T) {
	for in, want := range map[string]string{
		"plain words":                             "plain words",
		"# Title\n\nText":                         "Title Text",
		"- one\n- [x] two\n1. three":              "one two three",
		"> quoted\n\nanswer":                      "quoted answer",
		"**a** *b* _c_ ~~d~~ `e`":                 "a b c d e",
		"see [the docs](https://example.com/a_b)": "see the docs",
		"![photo](x.png) here":                    "photo here",
		"```go\nfmt.Println()\n```":               "fmt.Println()",
		"snake_case_name and 2 * 3 * 4":           "snake_case_name and 2 * 3 * 4",
		"above\n\n---\n\nbelow":                   "above below",
		"  spaced \n\n\t out ":                    "spaced out",
		"5 > 3 and 10-20 stays":                   "5 > 3 and 10-20 stays",
	} {
		assert.Equal(t, want, Excerpt(in), "%q", in)
	}

	long := Excerpt(strings.Repeat("ключ ", 100))
	assert.True(t, utf8.ValidString(long))
	assert.LessOrEqual(t, utf8.RuneCountInString(long), excerptLength)
	assert.True(t, strings.HasSuffix(long, "ключ…"))
	assert.LessOrEqual(t, utf8.RuneCountInString(Excerpt(strings.Repeat("x", 500))), excerptLength)
}
