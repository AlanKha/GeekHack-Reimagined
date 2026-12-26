package views

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	mu      sync.Mutex
	total   map[int64]int
	batches int
	err     error
}

func (f *fakeStore) AddViews(_ context.Context, views map[int64]int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.batches++
	for id, n := range views {
		f.total[id] += n
	}
	return nil
}

func (f *fakeStore) count(id int64) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.total[id]
}

func (f *fakeStore) setErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

func run(t *testing.T, test func(t *testing.T, r *Recorder, s *fakeStore)) {
	synctest.Test(t, func(t *testing.T) {
		s := &fakeStore{total: map[int64]int{}}
		r := NewRecorder(s)
		test(t, r, s)
		require.NoError(t, r.Close(t.Context()))
	})
}

func afterFlush() {
	time.Sleep(flushEvery)
	synctest.Wait()
}

func TestDedupesAndBatches(t *testing.T) {
	run(t, func(t *testing.T, r *Recorder, s *fakeStore) {
		for range 5 {
			r.Record("a", 1)
			r.Record("b", 1)
			r.Record("a", 2)
		}
		assert.Zero(t, s.count(1), "nothing is written before the flush")
		afterFlush()
		assert.Equal(t, 2, s.count(1))
		assert.Equal(t, 1, s.count(2))
		assert.Equal(t, 1, s.batches)
	})
}

func TestWindow(t *testing.T) {
	run(t, func(t *testing.T, r *Recorder, s *fakeStore) {
		time.Sleep(20 * time.Minute)
		r.Record("a", 1)
		time.Sleep(window - time.Minute)
		r.Record("b", 1) // rotates the generations
		r.Record("a", 1)
		afterFlush()
		assert.Equal(t, 2, s.count(1))
		time.Sleep(time.Minute)
		r.Record("a", 1)
		afterFlush()
		assert.Equal(t, 3, s.count(1))
	})
}

func TestCloseFlushes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &fakeStore{total: map[int64]int{}}
		r := NewRecorder(s)
		r.Record("a", 1)
		require.NoError(t, r.Close(t.Context()))
		assert.Equal(t, 1, s.count(1))
	})
}

func TestFailedFlushIsRetried(t *testing.T) {
	run(t, func(t *testing.T, r *Recorder, s *fakeStore) {
		s.setErr(errors.New("database is down"))
		r.Record("a", 1)
		afterFlush()
		r.Record("b", 1)
		s.setErr(nil)
		afterFlush()
		assert.Equal(t, 2, s.count(1))
	})
}

func TestMemoryIsBounded(t *testing.T) {
	run(t, func(t *testing.T, r *Recorder, _ *fakeStore) {
		for i := range 2 * maxSeen {
			r.Record(strconv.Itoa(i), int64(i))
			r.Record(strconv.Itoa(i), 1)
		}
		assert.LessOrEqual(t, len(r.pending), maxPending)
		assert.LessOrEqual(t, len(r.current)+len(r.previous), maxSeen)
	})
}
