package differ

import "testing"

func TestSimpleDifferNoop(t *testing.T) {
	d := SimpleDiffer{}.Compute(map[string]int{"a": 1}, map[string]int{"a": 1})
	if d.Op != OpNoop {
		t.Fatalf("expected noop, got %s", d.Op)
	}
}

func TestSimpleDifferCreate(t *testing.T) {
	d := SimpleDiffer{}.Compute(map[string]int{"a": 1}, nil)
	if d.Op != OpCreate {
		t.Fatalf("expected create, got %s", d.Op)
	}
}

func TestSimpleDifferDelete(t *testing.T) {
	d := SimpleDiffer{}.Compute(nil, map[string]int{"a": 1})
	if d.Op != OpDelete {
		t.Fatalf("expected delete, got %s", d.Op)
	}
}

func TestSimpleDifferUpdate(t *testing.T) {
	d := SimpleDiffer{}.Compute(map[string]int{"a": 2}, map[string]int{"a": 1})
	if d.Op != OpUpdate {
		t.Fatalf("expected update, got %s", d.Op)
	}
}
