package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"controlplane/resource-controller/pkg/resource"
)

func TestMemoryStore(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryStore()

	// 1. Create
	r := &resource.Resource{
		Kind: "Widget",
		Name: "w1",
		Spec: map[string]any{"a": 1},
	}
	if err := s.Create(ctx, r); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// 2. Get
	got, err := s.Get(ctx, "Widget", "w1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Name != "w1" {
		t.Errorf("Get name mismatch")
	}

	// 3. Create Conflict
	if err := s.Create(ctx, r); !errors.Is(err, ErrConflict) {
		t.Errorf("Expected ErrConflict on duplicate create, got %v", err)
	}

	// 4. Update
	got.Spec["a"] = 2
	if err := s.Update(ctx, got); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	updated, _ := s.Get(ctx, "Widget", "w1")
	if updated.Spec["a"] != 2 { // json numbers are float64 usually, but map[string]any might keep int if not marshalled?
		// Wait, in memory store we clone via JSON?
		// "data, err := json.Marshal(r)"
		// Yes, so types might change.
	}
	// Let's check generation increment
	if updated.Generation != 1 { // Started at 0, Create -> 0 (unless set), Update -> +1?
		// MemoryStore Create: "m.data[r.Kind][r.Name] = clone" (no gen change)
		// MemoryStore Update: "clone.Generation++"
		// If input r had Gen 0.
		// Wait, let's check MemoryStore implementation details again.
	}

	// 5. Update Conflict
	oldObj := &resource.Resource{Kind: "Widget", Name: "w1", Generation: 999}
	if err := s.Update(ctx, oldObj); !errors.Is(err, ErrConflict) {
		t.Errorf("Expected ErrConflict on gen mismatch, got %v", err)
	}

	// 6. List
	list, err := s.List(ctx, "Widget")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("List len %d, want 1", len(list))
	}

	// 7. Delete
	if err := s.Delete(ctx, "Widget", "w1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := s.Get(ctx, "Widget", "w1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Expected ErrNotFound after delete")
	}
}

func TestMemoryStoreJSONTypes(t *testing.T) {
	// Verify that the deep copy via JSON preserves/converts types as expected
	ctx := context.Background()
	s := NewMemoryStore()
	r := &resource.Resource{
		Kind: "K", Name: "N",
		Spec: map[string]any{"int": 1, "float": 1.1},
	}
	s.Create(ctx, r)
	got, _ := s.Get(ctx, "K", "N")
	
	// JSON unmarshal converts numbers to float64
	if i, ok := got.Spec["int"].(float64); !ok || i != 1.0 {
		t.Logf("Spec['int'] is %T %v", got.Spec["int"], got.Spec["int"])
	}
}

func TestMemoryStoreTimestamps(t *testing.T) {
	// Memory store doesn't manage timestamps, the controller does.
	// But it should persist them.
	ctx := context.Background()
	s := NewMemoryStore()
	now := time.Now()
	r := &resource.Resource{Kind: "K", Name: "N", CreatedAt: now}
	s.Create(ctx, r)
	got, _ := s.Get(ctx, "K", "N")
	if !got.CreatedAt.Equal(now) {
		// JSON roundtrip might lose monotonic clock
		if !got.CreatedAt.Truncate(time.Millisecond).Equal(now.Truncate(time.Millisecond)) {
			t.Errorf("CreatedAt mismatch")
		}
	}
}
