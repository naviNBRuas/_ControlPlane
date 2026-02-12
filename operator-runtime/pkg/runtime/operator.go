package runtime

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"controlplane/resource-controller/pkg/controller"
	"controlplane/resource-controller/pkg/resource"
	"controlplane/resource-controller/pkg/storage"
	"controlplane/state-reconciler/pkg/reconciler"
)

// Operator combines a resource controller with a reconciliation runtime for a specific domain.
type Operator struct {
	resourceCtrl  *controller.ResourceController
	reconcilers   map[string]reconciler.Reconciler
	controllers   map[string]*reconciler.Controller
	store         storage.Store
	logger        *log.Logger
	leaderElector LeaderElector
	metrics       Metrics
}

// OperatorOption configures the operator.
type OperatorOption func(*Operator)

// WithLogger sets an optional logger.
func WithLogger(l *log.Logger) OperatorOption {
	return func(o *Operator) {
		o.logger = l
	}
}

// WithStore supplies a custom storage backend.
func WithStore(s storage.Store) OperatorOption {
	return func(o *Operator) {
		if s != nil {
			o.store = s
		}
	}
}

// WithLeaderElector sets a custom leader elector.
func WithLeaderElector(le LeaderElector) OperatorOption {
	return func(o *Operator) {
		if le != nil {
			o.leaderElector = le
		}
	}
}

// WithMetrics sets a custom metrics provider.
func WithMetrics(m Metrics) OperatorOption {
	return func(o *Operator) {
		if m != nil {
			o.metrics = m
		}
	}
}

// NewOperator constructs an operator with embedded resource and reconciliation facilities.
func NewOperator(opts ...OperatorOption) *Operator {
	o := &Operator{
		reconcilers:   make(map[string]reconciler.Reconciler),
		controllers:   make(map[string]*reconciler.Controller),
		store:         storage.NewMemoryStore(),
		leaderElector: &StandaloneLeaderElection{},
		metrics:       &NoopMetrics{},
	}
	for _, opt := range opts {
		opt(o)
	}
	o.resourceCtrl = controller.NewResourceController(o.store)
	return o
}

type metricsMiddleware struct {
	kind     string
	delegate reconciler.Reconciler
	metrics  Metrics
}

func (m *metricsMiddleware) Reconcile(ctx context.Context, req reconciler.ReconcileRequest) (reconciler.Result, error) {
	start := time.Now()
	res, err := m.delegate.Reconcile(ctx, req)
	duration := time.Since(start)
	m.metrics.ReconcileDuration(m.kind, duration)
	if err != nil {
		m.metrics.ReconcileError(m.kind)
	}
	return res, err
}

// RegisterReconciler registers a reconciler for a resource kind.
// The reconciler will process changes for that kind.
func (op *Operator) RegisterReconciler(kind string, r reconciler.Reconciler) {
	op.RegisterReconcilerWithOptions(kind, r)
}

// RegisterReconcilerWithOptions registers a reconciler with custom controller options (e.g., worker count, backoff).
func (op *Operator) RegisterReconcilerWithOptions(kind string, r reconciler.Reconciler, opts ...reconciler.ControllerOption) {
	op.metrics.RegisterReconciler(kind)
	// Wrap with metrics middleware
	wrapped := &metricsMiddleware{
		kind:     kind,
		delegate: r,
		metrics:  op.metrics,
	}
	op.reconcilers[kind] = wrapped
	opts = append([]reconciler.ControllerOption{reconciler.WithLogger(op.logger)}, opts...)
	ctrl := reconciler.NewController(wrapped, opts...)
	op.controllers[kind] = ctrl
}

// ResourceController exposes the underlying resource controller for direct CRUD.
func (op *Operator) ResourceController() *controller.ResourceController {
	return op.resourceCtrl
}

// Run starts all registered reconcilers and blocks until the context is canceled.
func (op *Operator) Run(ctx context.Context) error {
	op.leaderElector.RunOrDie(ctx, func(ctx context.Context) {
		var wg sync.WaitGroup
		for kind, ctrl := range op.controllers {
			wg.Add(1)
			k, c := kind, ctrl
			go func() {
				defer wg.Done()
				if op.logger != nil {
					op.logger.Printf("starting reconciler for kind: %s", k)
				}
				c.Run(ctx)
			}()
		}

		// Enqueue initial reconciliation for all existing resources.
		for kind := range op.controllers {
			resources, err := op.resourceCtrl.List(ctx, kind)
			if err != nil {
				if op.logger != nil {
					op.logger.Printf("failed to list %s: %v", kind, err)
				}
				// In production, we might want to retry this loop or fail hard.
				// For now, we log and continue, but this means some existing resources
				// might not be reconciled until they are updated or the operator restarts.
				continue
			}
			for _, r := range resources {
				op.Enqueue(kind, r.Name)
			}
		}

		<-ctx.Done()
		if op.logger != nil {
			op.logger.Printf("operator shutting down")
		}
		wg.Wait()
	})
	return nil
}

// Enqueue schedules a reconciliation for the given kind/name.
func (op *Operator) Enqueue(kind, name string) {
	if ctrl, ok := op.controllers[kind]; ok {
		ctrl.Enqueue(kind + "/" + name)
	}
}

// Stats returns a shallow view of registered reconcilers for observability.
func (op *Operator) Stats() map[string]int {
	out := make(map[string]int)
	for kind, ctrl := range op.controllers {
		// Expose worker count for now.
		_ = ctrl // cannot access workers directly; return registration count
		out[kind] = 1
	}
	return out
}

// CreateResource creates a resource and enqueues reconciliation.
func (op *Operator) CreateResource(ctx context.Context, r *resource.Resource) error {
	if r.Kind == "" || r.Name == "" {
		return fmt.Errorf("kind and name are required")
	}
	if err := op.resourceCtrl.Create(ctx, r); err != nil {
		return err
	}
	op.Enqueue(r.Kind, r.Name)
	return nil
}

// UpdateResource updates a resource and enqueues reconciliation.
func (op *Operator) UpdateResource(ctx context.Context, r *resource.Resource) error {
	if r.Kind == "" || r.Name == "" {
		return fmt.Errorf("kind and name are required")
	}
	if err := op.resourceCtrl.Update(ctx, r); err != nil {
		return err
	}
	op.Enqueue(r.Kind, r.Name)
	return nil
}

// DeleteResource deletes a resource and enqueues cleanup reconciliation.
func (op *Operator) DeleteResource(ctx context.Context, kind, name string) error {
	if kind == "" || name == "" {
		return fmt.Errorf("kind and name are required")
	}
	if err := op.resourceCtrl.Delete(ctx, kind, name); err != nil {
		return err
	}
	op.Enqueue(kind, name)
	return nil
}