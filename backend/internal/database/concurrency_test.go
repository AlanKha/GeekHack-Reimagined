package database_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/models"
)

func TestConcurrentRepliesAreNumberedWithoutGaps(t *testing.T) {
	const writers, each = 60, 5
	f := newForum(t, 10)
	th := f.thread(0, "Busy thread")

	numbers := make([][]int, writers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			<-start
			for i := range each {
				p, err := f.CreatePost(f.ctx, f.users[w%len(f.users)].ID, th.ID, fmt.Sprintf("writer %d reply %d", w, i))
				if !assert.NoError(t, err) {
					return
				}
				numbers[w] = append(numbers[w], p.PostNumber)
			}
		})
	}
	close(start)
	wg.Wait()

	got := slices.Sorted(slices.Values(slices.Concat(numbers...)))
	require.Len(t, got, writers*each)
	for i, n := range got {
		require.Equal(t, i+2, n)
	}

	// Later numbers must not carry earlier timestamps.
	var disordered int
	require.NoError(t, f.SQL().QueryRow(`
		SELECT count(*) FROM posts a JOIN posts b ON b.thread_id = a.thread_id AND b.post_number = a.post_number + 1
		WHERE b.created_at < a.created_at`).Scan(&disordered))
	assert.Zero(t, disordered)
}

func TestLockingIsCheckedUnderTheRowLock(t *testing.T) {
	f := newForum(t, 4)
	th := f.thread(0, "About to be locked")

	var wg sync.WaitGroup
	for w := range 20 {
		wg.Go(func() {
			for {
				_, err := f.CreatePost(f.ctx, f.users[w%4].ID, th.ID, "one more")
				if errors.Is(err, database.ErrThreadLocked) {
					return
				}
				if !assert.NoError(t, err) {
					return
				}
			}
		})
	}
	locked, err := f.UpdateThread(f.ctx, th.ID, database.ThreadPatch{Locked: ptr(true)}, nil)
	require.NoError(t, err)
	wg.Wait()

	after, err := f.Thread(f.ctx, th.ID)
	require.NoError(t, err)
	assert.Equal(t, locked.PostCount, after.PostCount, "nothing may be added once the lock is visible")
}

func TestConcurrentDoubleClicks(t *testing.T) {
	f := newForum(t, 3)
	p := f.opening(f.thread(0, "Click me").ID)

	click := func(n int, fn func(i int) error) {
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() { assert.NoError(t, fn(i)) })
		}
		wg.Wait()
	}
	click(30, func(int) error {
		_, err := f.SetReaction(f.ctx, f.users[1].ID, p.ID, models.ReactionThock)
		return err
	})
	assert.Equal(t, models.ReactionCounts{Thock: 1}, f.opening(p.ThreadID).Reactions)
	assert.Equal(t, 1, f.user(0).Reputation)

	click(30, func(i int) error { // different users and types at once, some clearing
		var err error
		switch i % 3 {
		case 0:
			_, err = f.SetReaction(f.ctx, f.users[1].ID, p.ID, models.ReactionLove)
		case 1:
			_, err = f.SetReaction(f.ctx, f.users[2].ID, p.ID, models.ReactionLike)
		case 2:
			_, err = f.ClearReaction(f.ctx, f.users[1].ID, p.ID)
		}
		return err
	})
	click(10, func(int) error {
		_, err := f.ClearReaction(f.ctx, f.users[1].ID, p.ID)
		return err
	})
	assert.Equal(t, models.ReactionCounts{Like: 1}, f.opening(p.ThreadID).Reactions)
}

func TestConcurrentRegistrationsOfOneName(t *testing.T) {
	f := newForum(t, 0)
	var created, taken atomic.Int32
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			_, err := f.CreateUser(f.ctx, "Wanted", fmt.Sprintf("w%d@example.com", i), "hash")
			switch {
			case err == nil:
				created.Add(1)
			case errors.Is(err, database.ErrUsernameTaken):
				taken.Add(1)
			default:
				assert.NoError(t, err)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, 1, created.Load())
	assert.EqualValues(t, 19, taken.Load())
}

// TestRandomWorkload runs every kind of write at once on a few hot rows. Any
// deadlock surfaces as an unexpected error, and any lost update as a violated
// invariant.
func TestRandomWorkload(t *testing.T) {
	const workers, steps = 24, 80
	f := newForum(t, 8)

	var mu sync.Mutex
	var threads, posts []int64
	remember := func(list *[]int64, id int64) {
		mu.Lock()
		defer mu.Unlock()
		*list = append(*list, id)
	}
	recall := func(rng *rand.Rand, list *[]int64) int64 {
		mu.Lock()
		defer mu.Unlock()
		return anyOf(rng, *list)
	}
	for i := range 4 {
		th := f.thread(i, fmt.Sprintf("Seed thread %d", i))
		remember(&threads, th.ID)
		remember(&posts, f.opening(th.ID).ID)
	}

	expected := []error{database.ErrNotFound, database.ErrThreadLocked, database.ErrOpeningPost, database.ErrHasReplies}
	var succeeded atomic.Int32
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			rng := rand.New(rand.NewPCG(42, uint64(w)))
			for range steps {
				user := anyOf(rng, f.users).ID
				threadID, postID := recall(rng, &threads), recall(rng, &posts)
				var audit *database.Audit
				if rng.IntN(2) == 0 {
					audit = &database.Audit{ModeratorID: f.users[0].ID, Reason: "random"}
				}
				var err error
				switch n := rng.IntN(100); {
				case n < 35:
					var p models.Post
					if p, err = f.CreatePost(f.ctx, user, threadID, "A reply"); err == nil {
						remember(&posts, p.ID)
					}
				case n < 42:
					var th models.Thread
					if th, err = f.CreateThread(f.ctx, user, anyOf(rng, []string{"switches", "keycaps"}), "Another thread", "Text"); err == nil {
						remember(&threads, th.ID)
					}
				case n < 65:
					_, err = f.SetReaction(f.ctx, user, postID, anyOf(rng, []models.ReactionType{"like", "love", "laugh", "thock"}))
				case n < 72:
					_, err = f.ClearReaction(f.ctx, user, postID)
				case n < 80:
					err = f.DeletePost(f.ctx, postID, audit)
				case n < 83:
					err = f.DeleteThread(f.ctx, threadID, audit)
				case n < 88:
					_, err = f.UpdatePost(f.ctx, postID, fmt.Sprintf("Edited %d", rng.Int()), audit)
				case n < 92:
					_, err = f.UpdateThread(f.ctx, threadID, database.ThreadPatch{Locked: ptr(rng.IntN(4) == 0), Pinned: ptr(rng.IntN(2) == 0)}, audit)
				case n < 96:
					err = f.AddViews(f.ctx, map[int64]int{threadID: 1, recall(rng, &threads): 2, recall(rng, &threads): 3})
				default:
					err = f.SetBanned(f.ctx, user, rng.IntN(2) == 0, database.Audit{ModeratorID: f.users[0].ID, Reason: "random"})
				}
				if err == nil {
					succeeded.Add(1)
				} else if !slices.ContainsFunc(expected, func(e error) bool { return errors.Is(err, e) }) {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
	wg.Wait()
	assert.Greater(t, succeeded.Load(), int32(workers*steps/3), "the workload should mostly do real work")
	// newForum checks the invariants when the test ends.
}
