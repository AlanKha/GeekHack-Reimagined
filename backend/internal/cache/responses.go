package cache

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// Responses keeps encoded JSON in this process, for reads whose keys come from
// the client. Unlike Cache it is bounded by size, and it is cleared as a whole.
type Responses struct {
	ttl      time.Duration
	maxBytes int
	flight   singleflight.Group

	mu         sync.Mutex
	entries    map[string]entry
	bytes      int
	generation uint64 // incremented by Clear
}

// entryOverhead is a rough allowance for the map slot and headers of one entry.
const entryOverhead = 128

func NewResponses(ttl time.Duration, maxBytes int) *Responses {
	return &Responses{ttl: ttl, maxBytes: maxBytes, entries: make(map[string]entry)}
}

// Get returns the stored JSON for key, or loads, encodes and stores it. Callers
// must not modify the result. Concurrent misses share one load, and errors are
// not stored.
func (r *Responses) Get(ctx context.Context, key string, load func(context.Context) (any, error)) ([]byte, error) {
	r.mu.Lock()
	e, ok := r.entries[key]
	generation := r.generation
	r.mu.Unlock()
	if ok && time.Now().Before(e.expires) {
		return e.data, nil
	}

	// The generation is part of the flight's name, so that a caller who arrives
	// after a write cannot join a load that may have started before it.
	data, err, _ := r.flight.Do(strconv.FormatUint(generation, 10)+" "+key, func() (any, error) {
		// Others may be waiting on this load, so it must outlive its first caller.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		value, err := load(ctx)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		r.store(key, data, generation)
		return data, nil
	})
	if err != nil {
		return nil, err
	}
	return data.([]byte), nil
}

// Clear forgets everything, including loads that are still running. Call it
// after a write has committed and before answering the client.
func (r *Responses) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.generation++
	if len(r.entries) > 0 {
		r.entries, r.bytes = make(map[string]entry), 0
	}
}

func (r *Responses) store(key string, data []byte, generation uint64) {
	size := entrySize(key, data)
	r.mu.Lock()
	defer r.mu.Unlock()
	if generation != r.generation || size > r.maxBytes {
		return
	}
	r.remove(key)
	if r.bytes+size > r.maxBytes {
		r.evict(size)
	}
	r.entries[key] = entry{data, time.Now().Add(r.ttl)}
	r.bytes += size
}

// evict makes room for size bytes. Map order is as good as random, which is
// enough here: anything popular is back after one load.
func (r *Responses) evict(size int) {
	for key := range r.entries {
		if r.bytes+size <= r.maxBytes*3/4 {
			return
		}
		r.remove(key)
	}
}

func (r *Responses) remove(key string) {
	if old, ok := r.entries[key]; ok {
		r.bytes -= entrySize(key, old.data)
		delete(r.entries, key)
	}
}

func entrySize(key string, data []byte) int { return len(key) + len(data) + entryOverhead }
