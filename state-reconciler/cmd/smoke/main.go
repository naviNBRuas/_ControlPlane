package main

import (
	"context"
	"fmt"
	"time"

	"controlplane/state-reconciler/pkg/reconciler"
)

type demoReconciler struct{}

func (demoReconciler) Reconcile(ctx context.Context, req reconciler.ReconcileRequest) (reconciler.Result, error) {
	fmt.Printf("reconcile key=%s\n", req.Key)
	// Requeue once with a delay if key contains "requeue"
	if req.Key == "requeue" {
		return reconciler.Result{Requeue: true, RequeueAfter: 50 * time.Millisecond}, nil
	}
	return reconciler.Result{}, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	ctrl := reconciler.NewController(demoReconciler{}, reconciler.WithWorkers(2))
	go ctrl.Run(ctx)

	ctrl.Enqueue("alpha")
	ctrl.Enqueue("requeue")

	<-ctx.Done()
	fmt.Println("done")
}
