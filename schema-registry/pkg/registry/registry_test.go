package registry

import (
	"fmt"
	"sync"
	"testing"
)

func TestRegisterAndValidate(t *testing.T) {
	r := New()
	err := r.Register(Schema{
		Kind:     "Widget",
		Version:  "v1",
		Required: []string{"name", "color"},
		Defaults: map[string]any{"shape": "square"},
	})
	if err != nil {
		t.Fatalf("unexpected error registering schema: %v", err)
	}

	merged, err := r.Validate("Widget", "v1", map[string]any{"name": "w1", "color": "blue"})
	if err != nil {
		t.Fatalf("expected validation success, got %v", err)
	}
	if merged["shape"] != "square" {
		t.Fatalf("expected default shape to merge, got %v", merged["shape"])
	}
}

func TestDuplicateRegister(t *testing.T) {
	r := New()
	_ = r.Register(Schema{Kind: "Widget", Version: "v1"})
	if err := r.Register(Schema{Kind: "Widget", Version: "v1"}); err == nil {
		t.Fatalf("expected duplicate registration to error")
	}
}

func TestMissingRequired(t *testing.T) {
	r := New()
	_ = r.Register(Schema{Kind: "Widget", Version: "v1", Required: []string{"name"}})
	if _, err := r.Validate("Widget", "v1", map[string]any{}); err == nil {
		t.Fatalf("expected missing required field error")
	}
}

func TestCompatibilityAllowsDefaultsForNewRequired(t *testing.T) {
	r := New()
	_ = r.Register(Schema{Kind: "Widget", Version: "v1", Required: []string{"name"}})
	_ = r.Register(Schema{Kind: "Widget", Version: "v2", Required: []string{"name", "color"}, Defaults: map[string]any{"color": "blue"}})

	if err := r.CheckCompatibility("Widget", "v1", "v2"); err != nil {
		t.Fatalf("expected compatibility, got %v", err)
	}
}

func TestCompatibilityFailsForBreakingRequired(t *testing.T) {
	r := New()
	_ = r.Register(Schema{Kind: "Widget", Version: "v1", Required: []string{"name"}})
	_ = r.Register(Schema{Kind: "Widget", Version: "v2", Required: []string{"name", "color"}})

	if err := r.CheckCompatibility("Widget", "v1", "v2"); err == nil {
		t.Fatalf("expected breaking change to be detected")
	}
}

func TestCompatibilityFailsForTypeChange(t *testing.T) {
	r := New()
	_ = r.Register(Schema{
		Kind:    "Widget",
		Version: "v1",
		Types:   map[string]string{"count": "int"},
	})
	_ = r.Register(Schema{
		Kind:    "Widget",
		Version: "v2",
		Types:   map[string]string{"count": "string"},
	})

	if err := r.CheckCompatibility("Widget", "v1", "v2"); err == nil {
		t.Fatalf("expected breaking type change to be detected")
	}
}

func TestTypeValidation(t *testing.T) {
	r := New()
	err := r.Register(Schema{
		Kind:    "Config",
		Version: "v1",
		Types: map[string]string{
			"port":    "int",
			"enabled": "bool",
			"host":    "string",
			"ratio":   "float64",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error registering schema: %v", err)
	}

	tests := []struct {
		name      string
		spec      map[string]any
		expectErr bool
	}{
		{
			name: "valid types",
			spec: map[string]any{
				"port":    8080,
				"enabled": true,
				"host":    "localhost",
				"ratio":   0.5,
			},
			expectErr: false,
		},
		{
			name: "invalid int (string)",
			spec: map[string]any{
				"port": "8080",
			},
			expectErr: true,
		},
		{
			name: "invalid bool (int)",
			spec: map[string]any{
				"enabled": 1,
			},
			expectErr: true,
		},
		{
			name: "valid int from float64 (json behavior)",
			spec: map[string]any{
				"port": 8080.0,
			},
			expectErr: false,
		},
		{
			name: "invalid int from float64 (decimal)",
			spec: map[string]any{
				"port": 8080.5,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.Validate("Config", "v1", tt.spec)
			if tt.expectErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestDefaultsDeepCopy(t *testing.T) {
	r := New()
	defaults := map[string]any{
		"config": map[string]string{"env": "prod"}, // nested map
	}
	r.Register(Schema{
		Kind:     "Service",
		Version:  "v1",
		Defaults: defaults,
	})

	// 1. Validate and get merged result
	merged, err := r.Validate("Service", "v1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 2. Modify the merged result
	cfg, ok := merged["config"].(map[string]string)
	if !ok {
		// It might have been deep copied as map[string]any if it went through deepCopy recursively on map[string]any
		// But in our case, the input was map[string]string.
		// Our deepCopy handles map[string]string specifically.
		// Wait, if deepCopy sees map[string]string, it returns map[string]string.
		// However, in the test setup: defaults := map[string]any{ "config": map[string]string... }
		// So "config" value is map[string]string.
		t.Fatalf("expected config to be map[string]string, got %T", merged["config"])
	}
	cfg["env"] = "dev"

	// 3. Validate again to check if original defaults were polluted
	merged2, _ := r.Validate("Service", "v1", nil)
	cfg2 := merged2["config"].(map[string]string)

	if cfg2["env"] == "dev" {
		t.Fatalf("FAILED: Deep copy failed, registry defaults were mutated!")
	}
}

func TestConcurrency(t *testing.T) {
	r := New()
	var wg sync.WaitGroup

	// Concurrent Registrations
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s := Schema{
				Kind:     "Widget",
				Version:  fmt.Sprintf("v%d", i),
				Required: []string{"name"},
			}
			r.Register(s)
		}(i)
	}

	// Concurrent Validations
	// We need at least one registered schema to validate against, so we register one upfront
	r.Register(Schema{Kind: "Static", Version: "v1", Required: []string{"foo"}})

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.Validate("Static", "v1", map[string]any{"foo": "bar"})
		}()
	}

	wg.Wait()
}
