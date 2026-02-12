package runtime

import (
	"context"
	"sync"
	"testing"
	"time"

	"controlplane/resource-controller/pkg/resource"
	"controlplane/state-reconciler/pkg/reconciler"
)

type testReconciler struct {
	mu    sync.Mutex
	calls []string
	err   error
}

func (tr *testReconciler) Reconcile(ctx context.Context, req reconciler.ReconcileRequest) (reconciler.Result, error) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.calls = append(tr.calls, req.Key)
	return reconciler.Result{}, tr.err
}

type mockMetrics struct {
	mu        sync.Mutex
	durations map[string][]time.Duration
	errors    map[string]int
	registered []string
}

func newMockMetrics() *mockMetrics {
	return &mockMetrics{
		durations: make(map[string][]time.Duration),
		errors:    make(map[string]int),
	}
}

func (m *mockMetrics) RegisterReconciler(kind string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.registered = append(m.registered, kind)
}

func (m *mockMetrics) ReconcileDuration(kind string, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.durations[kind] = append(m.durations[kind], duration)
}

func (m *mockMetrics) ReconcileError(kind string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errors[kind]++
}

type mockLeaderElector struct {
	runCalls int
}

func (m *mockLeaderElector) RunOrDie(ctx context.Context, run func(ctx context.Context)) {
	m.runCalls++
	run(ctx)
}

func TestOperatorCreateTriggersReconcile(t *testing.T) {
	op := NewOperator()
	rec := &testReconciler{}
	op.RegisterReconciler("Widget", rec)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go op.Run(ctx)

	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
		Spec: map[string]any{"color": "blue"},
	}

	if err := op.CreateResource(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	waitForCalls(t, rec, 1, 2*time.Second)
}

func TestOperatorUpdateTriggersReconcile(t *testing.T) {
	op := NewOperator()
	rec := &testReconciler{}
	op.RegisterReconciler("Widget", rec)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go op.Run(ctx)

	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
		Spec: map[string]any{"color": "blue"},
	}

	if err := op.CreateResource(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	waitForCalls(t, rec, 1, 2*time.Second)

	fetched, _ := op.ResourceController().Get(context.Background(), "Widget", "w1")
	fetched.Spec["color"] = "green"
	if err := op.UpdateResource(context.Background(), fetched); err != nil {
		t.Fatalf("update: %v", err)
	}

	waitForCalls(t, rec, 2, 2*time.Second)
}

func TestOperatorDeleteTriggersReconcile(t *testing.T) {
	op := NewOperator()
	rec := &testReconciler{}
	op.RegisterReconciler("Widget", rec)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go op.Run(ctx)

	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
		Spec: map[string]any{"color": "blue"},
	}

	if err := op.CreateResource(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	waitForCalls(t, rec, 1, 2*time.Second)

	if err := op.DeleteResource(context.Background(), "Widget", "w1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	waitForCalls(t, rec, 2, 2*time.Second)
}

func TestRegisterWithOptions(t *testing.T) {
	op := NewOperator()
	rec := &testReconciler{}
	op.RegisterReconcilerWithOptions("Widget", rec, reconciler.WithWorkers(1))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go op.Run(ctx)

	if stats := op.Stats(); stats["Widget"] == 0 {
		t.Fatalf("expected stats to include Widget")
	}
}

func TestInputValidation(t *testing.T) {
	op := NewOperator()
	ctx := context.Background()

	err := op.CreateResource(ctx, &resource.Resource{Kind: "", Name: "foo"})
	if err == nil {
		t.Error("expected error on empty kind")
	}

	err = op.UpdateResource(ctx, &resource.Resource{Kind: "k", Name: ""})
	if err == nil {
		t.Error("expected error on empty name")
	}

	err = op.DeleteResource(ctx, "", "n")
	if err == nil {
		t.Error("expected error on empty kind")
	}
}

func TestMetricsAndLeaderElection(t *testing.T) {
	metrics := newMockMetrics()
	le := &mockLeaderElector{}
	op := NewOperator(WithMetrics(metrics), WithLeaderElector(le))
	rec := &testReconciler{}
	op.RegisterReconciler("Widget", rec)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go op.Run(ctx)

	// Wait for Run to be called via leader elector
	// Since Run is async, we can't easily sync on it without more complex mocks,
	// but we can check if it eventually processes tasks.

	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
	}
	if err := op.CreateResource(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	waitForCalls(t, rec, 1, 2*time.Second)

	if le.runCalls != 1 {
		t.Errorf("expected leader elector to be called 1 time, got %d", le.runCalls)
	}

	metrics.mu.Lock()
	durations := metrics.durations["Widget"]
	metrics.mu.Unlock()

	if len(durations) != 1 {
		t.Errorf("expected 1 metric duration, got %d", len(durations))
	}
}

func waitForCalls(t *testing.T, rec *testReconciler, want int, timeout time.Duration) {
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
	rec.mu.Lock()
	defer rec.mu.Unlock()
	t.Fatalf("expected at least %d calls, got %d", want, len(rec.calls))
}