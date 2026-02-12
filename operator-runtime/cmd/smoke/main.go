package main

import (
	"context"
	"fmt"
	"time"

	"controlplane/operator-runtime/pkg/runtime"
	"controlplane/resource-controller/pkg/resource"
	"controlplane/state-reconciler/pkg/reconciler"
)

type demoReconciler struct{ calls []string }

func (d *demoReconciler) Reconcile(ctx context.Context, req reconciler.ReconcileRequest) (reconciler.Result, error) {
	d.calls = append(d.calls, req.Key)
	fmt.Printf("reconcile %s\n", req.Key)
	return reconciler.Result{}, nil
}

func main() {
	op := runtime.NewOperator()
	rec := &demoReconciler{}
	op.RegisterReconciler("Widget", rec)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	go op.Run(ctx)

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "blue"}}
	if err := op.CreateResource(context.Background(), r); err != nil {
		panic(err)
	}

	fetched, _ := op.ResourceController().Get(context.Background(), "Widget", "w1")
	fetched.Spec["color"] = "green"
	if err := op.UpdateResource(context.Background(), fetched); err != nil {
		panic(err)
	}

	if err := op.DeleteResource(context.Background(), "Widget", "w1"); err != nil {
		panic(err)
	}

	<-ctx.Done()
	fmt.Println("done")
}
