package main

import (
	"context"
	"fmt"

	"controlplane/resource-controller/pkg/controller"
	"controlplane/resource-controller/pkg/resource"
	"controlplane/resource-controller/pkg/storage"
)

func main() {
	ctx := context.Background()
	store := storage.NewMemoryStore()
	rc := controller.NewResourceController(store)

	// Validator example
	rc.RegisterValidator("Widget", func(r *resource.Resource) error {
		if r.Spec["color"] == "forbidden" {
			return fmt.Errorf("color forbidden")
		}
		return nil
	})

	w := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "blue"}}
	must(rc.Create(ctx, w))

	got, _ := rc.Get(ctx, "Widget", "w1")
	fmt.Printf("created: %+v\n", got)

	got.Spec["color"] = "green"
	must(rc.Update(ctx, got))
	updated, _ := rc.Get(ctx, "Widget", "w1")
	fmt.Printf("updated: color=%v generation=%d\n", updated.Spec["color"], updated.Generation)

	must(rc.Delete(ctx, "Widget", "w1"))
	fmt.Println("deleted w1")
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
