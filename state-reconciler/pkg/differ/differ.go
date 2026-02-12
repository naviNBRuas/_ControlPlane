package differ

import "reflect"

// DiffOperation represents an action needed to converge actual to desired.
type DiffOperation string

const (
	OpCreate DiffOperation = "create"
	OpUpdate DiffOperation = "update"
	OpDelete DiffOperation = "delete"
	OpNoop   DiffOperation = "noop"
)

// Diff captures the difference between desired and actual.
type Diff struct {
	Op       DiffOperation
	Desired  any
	Actual   any
	Metadata map[string]any
}

// SimpleDiffer performs a straightforward deep-equal diff.
type SimpleDiffer struct{}

// Compute calculates the difference. desired==nil => delete, actual==nil => create, otherwise update if unequal.
func (s SimpleDiffer) Compute(desired, actual any) Diff {
	if desired == nil && actual == nil {
		return Diff{Op: OpNoop}
	}
	if desired == nil {
		return Diff{Op: OpDelete, Actual: actual}
	}
	if actual == nil {
		return Diff{Op: OpCreate, Desired: desired}
	}
	if reflect.DeepEqual(desired, actual) {
		return Diff{Op: OpNoop, Desired: desired, Actual: actual}
	}
	return Diff{Op: OpUpdate, Desired: desired, Actual: actual}
}
