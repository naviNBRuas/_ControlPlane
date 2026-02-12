package reconciler

import (
	"context"
	"log"
	"sync"
	"time"
)

// Controller coordinates reconcile workers on a queue.
type Controller struct {
	reconciler Reconciler
	queue      WorkQueue
	workers    int
	logger     *log.Logger
	requeueFn  func(key string, after time.Duration)

	backoffBase time.Duration
	backoffMax  time.Duration
	backoffs    map[string]time.Duration
}

// ControllerOption configures a controller.
type ControllerOption func(*Controller)

// WithWorkers sets the worker count (default: 2).
func WithWorkers(n int) ControllerOption {
	return func(c *Controller) {
		if n > 0 {
			c.workers = n
		}
	}
}

// WithLogger sets an optional logger.
func WithLogger(l *log.Logger) ControllerOption {
	return func(c *Controller) {
		c.logger = l
	}
}

// WithBackoff configures exponential backoff for failed reconciliations.
func WithBackoff(base, max time.Duration) ControllerOption {
	return func(c *Controller) {
		if base > 0 {
			c.backoffBase = base
		}
		if max > 0 {
			c.backoffMax = max
		}
	}
}

// WithQueue supplies a custom queue implementation.
func WithQueue(q WorkQueue) ControllerOption {
	return func(c *Controller) {
		if q != nil {
			c.queue = q
		}
	}
}

// NewController constructs a controller with sensible defaults.
func NewController(r Reconciler, opts ...ControllerOption) *Controller {
	c := &Controller{
		reconciler:  r,
		queue:       newMemoryQueue(),
		workers:     2,
		backoffBase: time.Second,
		backoffMax:  30 * time.Second,
		backoffs:    make(map[string]time.Duration),
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.requeueFn == nil {
		c.requeueFn = func(key string, after time.Duration) {
			if after <= 0 {
				c.queue.Add(key)
				return
			}
			time.AfterFunc(after, func() { c.queue.Add(key) })
		}
	}
	return c
}

// Enqueue adds a reconcile request.
func (c *Controller) Enqueue(key string) {
	c.queue.Add(key)
}

// Run starts worker goroutines and blocks until the context is canceled.
func (c *Controller) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 0; i < c.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.workerLoop(ctx)
		}()
	}

	<-ctx.Done()
	// Drain: allow workers to exit when context canceled.
	c.queue.Shutdown()
	wg.Wait()
}

func (c *Controller) workerLoop(ctx context.Context) {
	for {
		key, ok := c.queue.Get(ctx)
		if !ok {
			return
		}
		c.process(ctx, key)
	}
}

func (c *Controller) process(ctx context.Context, key string) {
	defer c.queue.Done(key)

	res, err := c.reconciler.Reconcile(ctx, ReconcileRequest{Key: key})
	if err != nil && c.logger != nil {
		c.logger.Printf("reconcile error for %s: %v", key, err)
	}

	if err != nil || res.Requeue {
		delay := res.RequeueAfter
		if delay <= 0 {
			delay = c.nextBackoff(key)
		} else {
			// Explicit delay overrides backoff tracking
			c.resetBackoff(key)
		}
		c.requeueFn(key, delay)
	} else {
		c.resetBackoff(key)
	}
}

func (c *Controller) nextBackoff(key string) time.Duration {
	current := c.backoffBase
	if val, ok := c.backoffs[key]; ok {
		current = val * 2
		if current > c.backoffMax {
			current = c.backoffMax
		}
	}
	c.backoffs[key] = current
	return current
}

func (c *Controller) resetBackoff(key string) {
	delete(c.backoffs, key)
}
