package reconciler

import (
	"context"
	"sync"
)

// memoryQueue is a simple deduplicating FIFO queue.
type memoryQueue struct {
	mu       sync.Mutex
	items    []string
	set      map[string]struct{}
	cond     *sync.Cond
	shutting bool
}

func newMemoryQueue() *memoryQueue {
	mq := &memoryQueue{set: make(map[string]struct{})}
	mq.cond = sync.NewCond(&mq.mu)
	return mq
}

func (q *memoryQueue) Add(key string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.shutting {
		return
	}
	if _, exists := q.set[key]; exists {
		return
	}
	q.set[key] = struct{}{}
	q.items = append(q.items, key)
	q.cond.Signal()
}

func (q *memoryQueue) Get(ctx context.Context) (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for {
		if len(q.items) > 0 {
			key := q.items[0]
			q.items = q.items[1:]
			delete(q.set, key)
			return key, true
		}
		if q.shutting {
			return "", false
		}
		// Note: sync.Cond.Wait() is not context-aware.
		// We rely on Shutdown() to Broadcast() and wake us up.
		// We check ctx.Err() after waking up as a best-effort,
		// but the primary mechanism for loop exit is Shutdown().
		if ctx.Err() != nil {
			return "", false
		}
		q.cond.Wait()
	}
}

func (q *memoryQueue) Done(string) {
	// No-op for memory queue; kept for interface symmetry.
}

func (q *memoryQueue) Shutdown() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.shutting = true
	q.cond.Broadcast()
}