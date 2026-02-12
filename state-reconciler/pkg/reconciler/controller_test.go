package reconciler

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeReconciler struct {
	mu      sync.Mutex
	calls   []string
	results map[string]Result
	errors  map[string]error
}

func (f *fakeReconciler) Reconcile(ctx context.Context, req ReconcileRequest) (Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req.Key)
	if r, ok := f.results[req.Key]; ok {
		return r, f.errors[req.Key]
	}
	return Result{}, f.errors[req.Key]
}

func TestControllerProcessesQueue(t *testing.T) {
	rec := &fakeReconciler{}
	c := NewController(rec, WithWorkers(1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.Run(ctx)

	c.Enqueue("a")
	c.Enqueue("b")

	waitForCalls(t, rec, 2, 2*time.Second)
}

func TestRequeueOnError(t *testing.T) {
	rec := &fakeReconciler{
		errors: map[string]error{"x": assertError{}},
	}
	c := NewController(rec, WithWorkers(1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.Run(ctx)
	c.Enqueue("x")

	waitForCalls(t, rec, 2, 3*time.Second) // initial + requeue
}

func TestRequeueAfterDelay(t *testing.T) {
	rec := &fakeReconciler{
		results: map[string]Result{"k": {Requeue: true, RequeueAfter: 50 * time.Millisecond}},
	}
	c := NewController(rec, WithWorkers(1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.Run(ctx)
	c.Enqueue("k")

	waitForCalls(t, rec, 2, 2*time.Second)
}

func TestBackoffOnError(t *testing.T) {
	tr := &timeReconciler{}
	c := NewController(tr, WithWorkers(1), WithBackoff(50*time.Millisecond, 200*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.Run(ctx)
	c.Enqueue("k")

	time.Sleep(180 * time.Millisecond)
	cancel()

	if len(tr.calls) < 2 {
		t.Fatalf("expected at least two reconcile attempts, got %d", len(tr.calls))
	}
	gap := tr.calls[1].Sub(tr.calls[0])
	if gap < 40*time.Millisecond {
		t.Fatalf("expected backoff >=50ms-ish, got %s", gap)
	}
}

type timeReconciler struct {
	calls []time.Time
}

func (t *timeReconciler) Reconcile(ctx context.Context, req ReconcileRequest) (Result, error) {
	t.calls = append(t.calls, time.Now())
	return Result{}, assertError{}
}

type assertError struct{}

func (assertError) Error() string { return "assert" }

func waitForCalls(t *testing.T, rec *fakeReconciler, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		rec.mu.Lock()
		got := len(rec.calls)
		rec.mu.Unlock()
		if got >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected at least %d calls, got %d", want, len(rec.calls))
}

type mockQueue struct {
	items []string
	shut  bool
	cond  *sync.Cond
	mu    sync.Mutex
}

func newMockQueue() *mockQueue {
	mq := &mockQueue{}
	mq.cond = sync.NewCond(&mq.mu)
	return mq
}
func (m *mockQueue) Add(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items = append(m.items, key)
	m.cond.Signal()
}
func (m *mockQueue) Get(ctx context.Context) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for len(m.items) == 0 && !m.shut {
		m.cond.Wait()
	}
	if len(m.items) > 0 {
		item := m.items[0]
		m.items = m.items[1:]
		return item, true
	}
	return "", false
}
func (m *mockQueue) Done(key string) {}
func (m *mockQueue) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shut = true
	m.cond.Broadcast()
}

func TestCustomQueue(t *testing.T) {
	q := newMockQueue()
	rec := &fakeReconciler{}
	c := NewController(rec, WithQueue(q), WithWorkers(1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.Run(ctx)
	c.Enqueue("custom")

	waitForCalls(t, rec, 1, 1*time.Second)
}
