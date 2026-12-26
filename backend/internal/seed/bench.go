package seed

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

// benchSize describes a synthetic forum. Tests use a small one.
type benchSize struct{ users, threads, posts, largestThread int }

var fullBench = benchSize{users: 10_000, threads: 50_000, posts: 1_000_000, largestThread: 100_000}

// Bench loads 1,000,000 posts in 50,000 threads by 10,000 users.
func Bench(ctx context.Context, db *database.DB) error {
	return load(ctx, db, benchData(fullBench, time.Now()))
}

func benchData(size benchSize, now time.Time) *dataset {
	rng := rand.New(rand.NewPCG(1, 2))
	const span = 3 * 365 * 24 * time.Hour
	start := now.Add(-span).Truncate(time.Second)

	d := &dataset{categories: categories}
	d.users = append(d.users, demoAccounts(start)...)
	for i := len(d.users); i < size.users; i++ {
		name := fmt.Sprintf("bench_%05d", i)
		d.users = append(d.users, user{username: name, email: name + "@example.com", role: models.RoleUser,
			joined: start.Add(span / 4 * time.Duration(i) / time.Duration(size.users))})
	}
	// A few people write most of the posts.
	author := func() int { return int(float64(size.users) * math.Pow(rng.Float64(), 2.5)) }

	for i, n := range threadSizes(rng, size) {
		at := start.Add(time.Duration(rng.Float64() * float64(span) * 0.97))
		if i == 0 {
			at = start
		}
		d.threads = append(d.threads, thread{
			category: int(float64(len(categories)) * math.Pow(rng.Float64(), 1.5)),
			author:   author(),
			title:    benchTitle(rng),
			pinned:   rng.IntN(5000) == 0,
			locked:   rng.IntN(100) == 0,
			views:    n * (5 + rng.IntN(40)),
		})
		// Replies come quickly at first and then tail off, but never after now.
		life := min(now.Sub(at)-time.Minute, time.Duration(n)*6*time.Hour)
		times := make([]float64, n-1)
		for j := range times {
			times[j] = math.Pow(rng.Float64(), 2)
			if i == 0 {
				times[j] = rng.Float64() // the giant thread is active all along
			}
		}
		slices.Sort(times)
		d.posts = append(d.posts, post{thread: i, author: d.threads[i].author, created: at})
		for _, f := range times {
			d.posts = append(d.posts, post{thread: i, author: author(), created: at.Add(time.Second + time.Duration(f*float64(life))), deleted: rng.IntN(100) == 0})
		}
	}
	// Threads interleave on disk the way they would on a live forum.
	slices.SortStableFunc(d.posts, func(a, b post) int { return a.created.Compare(b.created) })

	kinds := []models.ReactionType{models.ReactionLike, models.ReactionLike, models.ReactionThock, models.ReactionLove, models.ReactionLaugh}
	for i := range d.posts {
		if p := &d.posts[i]; !p.deleted && rng.IntN(5) == 0 {
			first, n := rng.IntN(size.users), 1+rng.IntN(3)
			for j := range n { // distinct users
				p.reactions = append(p.reactions, reaction{(first + j*7) % size.users, kinds[rng.IntN(len(kinds))]})
			}
		}
	}
	d.text = benchText
	return d
}

// threadSizes gives one giant thread and a long tail that adds up exactly.
func threadSizes(rng *rand.Rand, size benchSize) []int {
	sizes := make([]int, size.threads)
	sizes[0] = size.largestThread
	left := size.posts - size.largestThread - (size.threads - 1)
	weights := make([]float64, size.threads)
	var sum float64
	for i := 1; i < size.threads; i++ {
		weights[i] = math.Min(math.Pow(1-rng.Float64(), -0.8), 500)
		sum += weights[i]
	}
	used := 0
	for i := 1; i < size.threads; i++ {
		extra := int(weights[i] / sum * float64(left))
		sizes[i] = 1 + extra
		used += extra
	}
	for i := 0; used < left; i, used = i+1, used+1 { // rounding remainder
		sizes[1+i%(size.threads-1)]++
	}
	return sizes
}

// Words are drawn with a skew towards the front of the list, like real language.
var benchWords = strings.Fields(`
	switch board keycaps case plate sound lube build typing layout stock desk spring foam pcb cable
	stabilizer housing stem profile brass aluminum polycarbonate tactile linear clicky silent alps topre
	soldering hotswap firmware layer thumb split ergonomic numpad spacebar legends blanks doubleshot
	dyesub resin artisan weight gasket mount tray bottom films grease krytox oring dampening rattle ping
	hollow thocky clack scratchy smooth bump travel actuation preload leaf click bar buckling membrane
	vintage retrobright yellowing restoration terminal trackpoint knob encoder oled diode stabs wire
	clip ordering shipping customs sample prototype render vendor extras proxy invoice delay update
	desoldering flux capton anodizing polish weightless burlap walnut maple oak acrylic fr4 pom nylon
	ultem polyoxymethylene beamspring capacitive hall magnetic rapid trigger polling latency bootloader`)

var benchFiller = strings.Fields(`
	the a and to of it is that my with for this on i but you not have was one so just really after before
	feels sounds looks pretty much better than what if anyone tried same think still would could every
	time weeks finally between maybe honestly first last new old different almost never always keep back`)

func skewed(rng *rand.Rand, words []string) string {
	return words[int(float64(len(words))*math.Pow(rng.Float64(), 2.2))]
}

func benchTitle(rng *rand.Rand) string {
	words := make([]string, 3+rng.IntN(5))
	for i := range words {
		words[i] = skewed(rng, benchWords)
	}
	return strings.ToUpper(words[0][:1]) + words[0][1:] + " " + strings.Join(words[1:], " ")
}

// benchText depends only on the index, so it can be generated in any order.
func benchText(i int) string {
	rng := rand.New(rand.NewPCG(3, uint64(i)))
	var b strings.Builder
	for range 1 + rng.IntN(5) {
		n := 6 + rng.IntN(14)
		for w := range n {
			if w > 0 {
				b.WriteByte(' ')
			}
			switch r := rng.IntN(100); {
			case r < 22:
				b.WriteString(skewed(rng, benchWords))
			case r < 24:
				fmt.Fprintf(&b, "gb%d", rng.IntN(20000)) // group buy numbers: each is rare
			default:
				b.WriteString(skewed(rng, benchFiller))
			}
		}
		b.WriteString(". ")
	}
	return strings.TrimSpace(b.String())
}
