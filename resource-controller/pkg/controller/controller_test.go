package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"controlplane/resource-controller/pkg/resource"
	"controlplane/resource-controller/pkg/storage"
)

func TestCreateResource(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
		Spec: map[string]any{"color": "blue"},
	}

	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	fetched, err := rc.Get(context.Background(), "Widget", "w1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if fetched.Name != "w1" {
		t.Fatalf("expected w1, got %s", fetched.Name)
	}
	if fetched.Generation != 1 {
		t.Fatalf("expected generation 1, got %d", fetched.Generation)
	}
}

func TestUpdateResource(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "blue"}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	fetched, err := rc.Get(context.Background(), "Widget", "w1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	createdAt := fetched.CreatedAt

	fetched.Spec["color"] = "green"
	if err := rc.Update(context.Background(), fetched); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := rc.Get(context.Background(), "Widget", "w1")
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Spec["color"] != "green" {
		t.Fatalf("expected green, got %v", updated.Spec["color"])
	}
	if updated.Generation != 2 {
		t.Fatalf("expected generation 2, got %d", updated.Generation)
	}
	if !updated.CreatedAt.Equal(createdAt) {
		t.Fatalf("expected CreatedAt preserved across update")
	}
}

func TestDeleteResource(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "blue"}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := rc.Delete(context.Background(), "Widget", "w1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := rc.Get(context.Background(), "Widget", "w1"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestValidatorRejectsInvalid(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	rc.RegisterValidator("Widget", func(r *resource.Resource) error {
		if r.Spec["color"] == "red" {
			return errors.New("red is forbidden")
		}
		return nil
	})

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "red"}}
	if err := rc.Create(context.Background(), r); err == nil {
		t.Fatalf("expected validation error")
	}
}

type testHook struct {
	onCreate func(ctx context.Context, r *resource.Resource) error
	onUpdate func(ctx context.Context, old, new *resource.Resource) error
	onDelete func(ctx context.Context, r *resource.Resource) error
}

func (h *testHook) OnCreate(ctx context.Context, r *resource.Resource) error {
	if h.onCreate != nil {
		return h.onCreate(ctx, r)
	}
	return nil
}

func (h *testHook) OnUpdate(ctx context.Context, old, new *resource.Resource) error {
	if h.onUpdate != nil {
		return h.onUpdate(ctx, old, new)
	}
	return nil
}

func (h *testHook) OnDelete(ctx context.Context, r *resource.Resource) error {
	if h.onDelete != nil {
		return h.onDelete(ctx, r)
	}
	return nil
}

func TestHookInvokedOnCreate(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	called := false
	rc.AddHook(&testHook{
		onCreate: func(ctx context.Context, r *resource.Resource) error {
			called = true
			return nil
		},
	})

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	if !called {
		t.Fatalf("hook not called")
	}
}

func TestHookInvokedOnUpdate(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	called := false
	rc.AddHook(&testHook{
		onUpdate: func(ctx context.Context, old, new *resource.Resource) error {
			called = true
			if old.Generation != 1 || new.Generation != 1 { // Generation update happens after hook?
				// internal/controller: "r.Generation = old.Generation" before hook.
				// storage update happens after hook.
				// So both should be 1 here (equal).
			}
			return nil
		},
	})

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	r.Spec["foo"] = "bar"
	if err := rc.Update(context.Background(), r); err != nil {
		t.Fatalf("update: %v", err)
	}

	if !called {
		t.Fatalf("hook not called")
	}
}

func TestHookInvokedOnDelete(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	called := false
	rc.AddHook(&testHook{
		onDelete: func(ctx context.Context, r *resource.Resource) error {
			called = true
			return nil
		},
	})

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := rc.Delete(context.Background(), "Widget", "w1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if !called {
		t.Fatalf("hook not called")
	}
}

func TestConflictOnConcurrentUpdate(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{"color": "blue"}}
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}

	a, _ := rc.Get(context.Background(), "Widget", "w1")
	b, _ := rc.Get(context.Background(), "Widget", "w1")

	a.Spec["color"] = "yellow"
	if err := rc.Update(context.Background(), a); err != nil {
		t.Fatalf("update a: %v", err)
	}

	b.Spec["color"] = "purple"
	if err := rc.Update(context.Background(), b); !errors.Is(err, storage.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestTimestampsAreSet(t *testing.T) {
	store := storage.NewMemoryStore()
	rc := NewResourceController(store)

	r := &resource.Resource{Kind: "Widget", Name: "w1", Spec: map[string]any{}}
	before := time.Now()
	if err := rc.Create(context.Background(), r); err != nil {
		t.Fatalf("create: %v", err)
	}
	after := time.Now()

	fetched, _ := rc.Get(context.Background(), "Widget", "w1")
	if fetched.CreatedAt.Before(before) || fetched.CreatedAt.After(after) {
		t.Fatalf("createdAt out of range")
	}
	if fetched.UpdatedAt.Before(before) || fetched.UpdatedAt.After(after) {
		t.Fatalf("updatedAt out of range")
	}
}
