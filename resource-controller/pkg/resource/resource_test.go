package resource

import (
	"reflect"
	"testing"
	"time"
)

func TestResourceValidate(t *testing.T) {
	tests := []struct {
		name    string
		r       *Resource
		wantErr bool
	}{
		{
			name:    "valid resource",
			r:       &Resource{Kind: "K", Name: "N"},
			wantErr: false,
		},
		{
			name:    "missing kind",
			r:       &Resource{Name: "N"},
			wantErr: true,
		},
		{
			name:    "missing name",
			r:       &Resource{Kind: "K"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.r.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestResourceClone(t *testing.T) {
	now := time.Now().Truncate(0) // Strip monotonic clock for DeepEqual compatibility
	r := &Resource{
		Kind:       "K",
		Name:       "N",
		Generation: 1,
		Spec:       map[string]any{"foo": "bar"},
		Status:     map[string]any{"state": "ready"},
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// However, Truncate(0) might not be enough if it's already got one?
	// The issue is that time.Now() has monotonic clock. JSON marshal strips it.
	// So we should compare the clone to a version of r that has it stripped,
	// or just check fields individually using .Equal for times.
	
	clone, err := r.Clone()
	if err != nil {
		t.Fatalf("Clone() error = %v", err)
	}

	// Check time fields separately using Equal (which handles monotonic differences)
	if !clone.CreatedAt.Equal(r.CreatedAt) {
		t.Errorf("CreatedAt mismatch")
	}
	if !clone.UpdatedAt.Equal(r.UpdatedAt) {
		t.Errorf("UpdatedAt mismatch")
	}

	// For the rest, we can zero out times and use DeepEqual
	rCopy := *r
	cloneCopy := *clone
	rCopy.CreatedAt = time.Time{}
	rCopy.UpdatedAt = time.Time{}
	cloneCopy.CreatedAt = time.Time{}
	cloneCopy.UpdatedAt = time.Time{}

	if !reflect.DeepEqual(&rCopy, &cloneCopy) {
		t.Errorf("Clone() = %v, want %v (ignoring timestamps)", clone, r)
	}

	// Modify clone to ensure deep copy
	clone.Spec["foo"] = "baz"
	if r.Spec["foo"] == "baz" {
		t.Error("Clone() did not deep copy Spec")
	}
}
