package seed

import (
	"context"
	"embed"
	"fmt"
	"math/rand/v2"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// The demo forum is written by hand in demo/<category>.md:
//
//	=== 12d | pinned locked | 840 views | Thread title
//	--- username | 0m | thock 4, like 2
//	Markdown content of the opening post.
//	--- other_user | +35m
//	A reply, 35 minutes after the post before it.
//
// The first field is the thread's age. Flags and reactions are optional; "edited"
// and "deleted" may appear among the reactions.
//
//go:embed demo/*.md
var demoFiles embed.FS

// Demo loads the demo forum. It returns ErrNotEmpty if there is any data.
func Demo(ctx context.Context, db *database.DB) error {
	d, err := demoData(time.Now())
	if err != nil {
		return err
	}
	return load(ctx, db, d)
}

func demoData(now time.Time) (*dataset, error) {
	now = now.Truncate(time.Second)
	d := &dataset{categories: categories, users: slices.Concat(demoAccounts(now.AddDate(-2, 0, 0)), demoUsers(now))}
	// Ids, and so "newest user", follow the join date.
	slices.SortStableFunc(d.users, func(a, b user) int { return a.joined.Compare(b.joined) })
	index := map[string]int{}
	for i, u := range d.users {
		index[u.username] = i
	}

	type draft struct {
		post
		text string
	}
	var drafts []draft
	for c, cat := range categories {
		raw, err := demoFiles.ReadFile(path.Join("demo", cat.slug+".md"))
		if err != nil {
			return nil, err
		}
		for _, block := range blocks("===", string(raw)) {
			header, body, _ := strings.Cut(block, "\n")
			fields := splitFields(header, 4)
			if len(fields) != 4 {
				return nil, fmt.Errorf("%s: bad thread header %q", cat.slug, header)
			}
			age, err := parseAge(fields[0])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", header, err)
			}
			views, err := strconv.Atoi(strings.TrimSuffix(fields[2], " views"))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", header, err)
			}
			th := len(d.threads)
			d.threads = append(d.threads, thread{category: c, title: fields[3], views: views,
				pinned: strings.Contains(fields[1], "pinned"), locked: strings.Contains(fields[1], "locked")})

			at := now.Add(-age)
			for n, block := range blocks("---", body) {
				header, text, _ := strings.Cut(block, "\n")
				where := fmt.Sprintf("%s, post %d (%s)", fields[3], n+1, header)
				meta := splitFields(header, 3)
				author, ok := index[meta[0]]
				if !ok || len(meta) < 2 {
					return nil, fmt.Errorf("%s: unknown user or missing time", where)
				}
				gap, err := parseAge(strings.TrimPrefix(meta[1], "+"))
				if err != nil {
					return nil, fmt.Errorf("%s: %w", where, err)
				}
				at = at.Add(gap)
				if at.After(now) || at.Before(d.users[author].joined) {
					return nil, fmt.Errorf("%s: posted in the future or before the author joined", where)
				}
				if n == 0 {
					d.threads[th].author = author
				}
				p := post{thread: th, author: author, created: at}
				if len(meta) == 3 {
					if err := parseMarks(&p, meta[2], len(d.users)); err != nil {
						return nil, fmt.Errorf("%s: %w", where, err)
					}
				}
				drafts = append(drafts, draft{p, strings.TrimSpace(text)})
			}
		}
	}
	slices.SortStableFunc(drafts, func(a, b draft) int { return a.created.Compare(b.created) })
	for _, dr := range drafts {
		d.posts = append(d.posts, dr.post)
	}
	d.text = func(i int) string { return drafts[i].text }
	return d, nil
}

// blocks splits s at lines that start with marker and drops what precedes the first.
func blocks(marker, s string) []string {
	return strings.Split("\n"+s, "\n"+marker+" ")[1:]
}

func splitFields(s string, n int) []string {
	fields := strings.SplitN(s, "|", n)
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	return fields
}

var ageParts = regexp.MustCompile(`^(?:(\d+)d)?(?:(\d+)h)?(?:(\d+)m)?$`)

func parseAge(s string) (time.Duration, error) {
	m := ageParts.FindStringSubmatch(s)
	if m == nil || s == "" {
		return 0, fmt.Errorf("bad duration %q, want something like 2d3h15m", s)
	}
	var total time.Duration
	for i, unit := range []time.Duration{24 * time.Hour, time.Hour, time.Minute} {
		n, _ := strconv.Atoi(m[i+1]) // an absent part is zero
		total += time.Duration(n) * unit
	}
	return total, nil
}

// parseMarks reads "like 3, thock 2, edited". Who reacted is picked by a
// generator seeded from the post, so it is the same on every run.
func parseMarks(p *post, marks string, users int) error {
	rng := rand.New(rand.NewPCG(uint64(p.thread), uint64(p.author)))
	others := slices.DeleteFunc(rng.Perm(users), func(u int) bool { return u == p.author })
	for mark := range strings.SplitSeq(marks, ",") {
		kind, count, _ := strings.Cut(strings.TrimSpace(mark), " ")
		switch {
		case kind == "deleted":
			p.deleted = true
		case kind == "edited":
			at := p.created.Add(7 * time.Minute)
			p.edited = &at
		case models.ReactionType(kind).Valid():
			n, err := strconv.Atoi(count)
			if err != nil || n > len(others) {
				return fmt.Errorf("bad reaction %q", mark)
			}
			for _, u := range others[:n] {
				p.reactions = append(p.reactions, reaction{u, models.ReactionType(kind)})
			}
			others = others[n:]
		default:
			return fmt.Errorf("unknown mark %q", mark)
		}
	}
	return nil
}
