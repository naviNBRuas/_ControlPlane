package runtime

import (
	"context"
	"time"
)

// LeaderElector abstracts the leader election process.
type LeaderElector interface {
	// RunOrDie starts the leader election loop.
	// It should block until the context is canceled or leadership is lost.
	// When it acquires leadership, it calls the run function.
	// If it loses leadership, it should cancel the context passed to run.
	RunOrDie(ctx context.Context, run func(ctx context.Context))
}

// StandaloneLeaderElection is a trivial implementation that assumes it's always the leader.
type StandaloneLeaderElection struct{}

func (s *StandaloneLeaderElection) RunOrDie(ctx context.Context, run func(ctx context.Context)) {
	run(ctx)
}

// Metrics defines the observability contract.
type Metrics interface {
	RegisterReconciler(kind string)
	ReconcileDuration(kind string, duration time.Duration)
	ReconcileError(kind string)
}

// NoopMetrics is a default implementation that does nothing.
type NoopMetrics struct{}

func (n *NoopMetrics) RegisterReconciler(kind string)                       {}
func (n *NoopMetrics) ReconcileDuration(kind string, duration time.Duration) {}
func (n *NoopMetrics) ReconcileError(kind string)                            {}
