// Package views counts thread views without a database write per page load.
package views

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const (
	window     = 30 * time.Minute // one client counts once per thread in this time
	flushEvery = 5 * time.Second

	// Memory bounds. Past maxSeen in one window the oldest views are forgotten,
	// so a flood can at worst cause some repeat counting.
	maxSeen    = 100_000
	maxPending = 10_000
)

type Store interface {
	AddViews(ctx context.Context, views map[int64]int) error
}

// Recorder deduplicates views and writes them in batches. Views buffered in a
// process that crashes are lost, which is acceptable for a view counter.
type Recorder struct {
	store Store
	stop  chan struct{}
	done  chan struct{}

	mu      sync.Mutex
	pending map[int64]int
	// Two generations of seen views: when current is full or a window old it
	// replaces previous, which evicts in O(1) without tracking an age order.
	current, previous map[view]time.Time
	rotated           time.Time
}

type view struct {
	client string
	thread int64
}

func NewRecorder(store Store) *Recorder {
	r := &Recorder{
		store:   store,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		pending: make(map[int64]int),
		current: make(map[view]time.Time),
		rotated: time.Now(),
	}
	go r.run()
	return r
}

func (r *Recorder) Record(client string, threadID int64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now, v := time.Now(), view{client, threadID}
	if r.seen(v, now) {
		return
	}
	if _, ok := r.pending[threadID]; !ok && len(r.pending) >= maxPending {
		return
	}
	if len(r.current) >= maxSeen/2 || now.Sub(r.rotated) >= window {
		r.previous, r.current, r.rotated = r.current, make(map[view]time.Time), now
	}
	r.current[v] = now
	r.pending[threadID]++
}

func (r *Recorder) seen(v view, now time.Time) bool {
	at, ok := r.current[v]
	if !ok {
		at, ok = r.previous[v]
	}
	return ok && now.Sub(at) < window
}

func (r *Recorder) run() {
	defer close(r.done)
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()
	for {
		select {
		case <-r.stop:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), flushEvery)
			if err := r.flush(ctx); err != nil {
				slog.Warn("view flush failed, will retry", "error", err)
			}
			cancel()
		}
	}
}

// Close stops the background flushes and writes whatever is left. Call it once.
func (r *Recorder) Close(ctx context.Context) error {
	close(r.stop)
	<-r.done
	return r.flush(ctx)
}

func (r *Recorder) flush(ctx context.Context) error {
	r.mu.Lock()
	batch := r.pending
	r.pending = make(map[int64]int)
	r.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}

	err := r.store.AddViews(ctx, batch)
	if err != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		for id, n := range r.pending {
			batch[id] += n
		}
		r.pending = batch
	}
	return err
}
