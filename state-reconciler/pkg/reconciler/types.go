package reconciler

import (
	"context"
	"time"
)

// ReconcileRequest identifies a reconciliation target.
type ReconcileRequest struct {
	Key string
}

// Result indicates how the controller should proceed after a reconcile attempt.
type Result struct {
	Requeue      bool
	RequeueAfter time.Duration
}

// Reconciler performs domain-specific reconciliation.
type Reconciler interface {
	Reconcile(ctx context.Context, req ReconcileRequest) (Result, error)
}

// WorkQueue is a minimal interface for controller queues.
type WorkQueue interface {
	Add(key string)
	Get(ctx context.Context) (key string, ok bool)
	Done(key string)
	Shutdown()
}
