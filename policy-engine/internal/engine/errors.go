package engine

import (
	"fmt"
	"strings"
)

// BundleValidationError captures all static validation errors in a bundle.
// It allows consumers to inspect individual errors programmatically.
type BundleValidationError struct {
	Errors []string
}

func (e *BundleValidationError) Error() string {
	if len(e.Errors) == 1 {
		return fmt.Sprintf("bundle validation failed: %s", e.Errors[0])
	}
	return fmt.Sprintf("bundle validation failed with %d errors: %s", len(e.Errors), strings.Join(e.Errors, "; "))
}

// CompilationError wraps errors occurring during CEL compilation of rules.
type CompilationError struct {
	PolicyName string
	RuleID     string
	Err        error
}

func (e *CompilationError) Error() string {
	return fmt.Sprintf("compile rule '%s' in policy '%s': %v", e.RuleID, e.PolicyName, e.Err)
}

func (e *CompilationError) Unwrap() error {
	return e.Err
}
