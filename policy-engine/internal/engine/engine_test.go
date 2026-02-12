package engine

import (
	"context"
	"testing"
)

func TestAllowMatch(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules: []Rule{{
				ID:          "allow-read-alice",
				Description: "Alice can read",
				Effect:      EffectAllow,
				Condition:   "input.user == 'alice' && input.action == 'read'",
			}},
		}},
	}

	if err := ValidateBundle(b); err != nil {
		t.Fatalf("validate: %v", err)
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{"user": "alice", "action": "read"}, nil)
	if dec.Effect != EffectAllow {
		t.Fatalf("expected allow, got %s (reason: %s)", dec.Effect, dec.Reason)
	}
}

func TestDenyOverridesAllow(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules: []Rule{
				{ID: "deny-bob-write", Effect: EffectDeny, Condition: "input.user == 'bob' && input.action == 'write'"},
				{ID: "allow-write", Effect: EffectAllow, Condition: "input.action == 'write'"},
			},
		}},
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{"user": "bob", "action": "write"}, nil)
	if dec.Effect != EffectDeny {
		t.Fatalf("expected deny, got %s (reason: %s)", dec.Effect, dec.Reason)
	}
}

func TestDefaultDenyOnNoMatch(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules:   []Rule{{ID: "allow-read", Effect: EffectAllow, Condition: "input.action == 'read'"}},
		}},
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{"action": "delete"}, nil)
	if dec.Effect != EffectDeny {
		t.Fatalf("expected default deny, got %s (reason: %s)", dec.Effect, dec.Reason)
	}
}

func TestNonBoolExpressionIsError(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules:   []Rule{{ID: "bad", Effect: EffectAllow, Condition: "'not-bool'"}},
		}},
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{"action": "read"}, nil)
	if dec.Effect != EffectDeny {
		t.Fatalf("expected deny due to non-bool expression, got %s (reason: %s)", dec.Effect, dec.Reason)
	}

	if len(dec.MatchedRules) != 1 || dec.MatchedRules[0].Error == "" {
		t.Fatalf("expected rule error to be recorded")
	}
}

func TestInvalidEffectIsCaptured(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules:   []Rule{{ID: "invalid", Effect: "audit", Condition: "true"}},
		}},
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile should not hard fail: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{}, nil)
	if dec.Effect != EffectDeny {
		t.Fatalf("expected default deny when rule invalid, got %s", dec.Effect)
	}
}

func TestIncludeExcludeTags(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules: []Rule{
				{ID: "allow-read", Effect: EffectAllow, Condition: "true", Tags: []string{"read"}},
				{ID: "deny-debug", Effect: EffectDeny, Condition: "true", Tags: []string{"debug"}},
			},
		}},
	}

	opts := DefaultEvaluationOptions()
	opts.IncludeTags = []string{"read"}
	opts.ExcludeTags = []string{"debug"}

	cb, err := CompileBundle(b, &opts)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	dec := cb.Evaluate(context.Background(), map[string]any{}, nil)
	if dec.Effect != EffectAllow {
		t.Fatalf("expected allow when only read rule evaluated, got %s", dec.Effect)
	}
}

func TestDataIsAccessible(t *testing.T) {
	b := Bundle{
		Policies: []Policy{{
			Name:    "authz",
			Version: "1",
			Rules: []Rule{{
				ID:        "allow-known-user",
				Effect:    EffectAllow,
				Condition: "input.user in data.known_users",
			}},
		}},
	}

	cb, err := CompileBundle(b, nil)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	data := map[string]any{
		"known_users": []string{"alice", "bob"},
	}

	// Should allow
	dec := cb.Evaluate(context.Background(), map[string]any{"user": "alice"}, data)
	if dec.Effect != EffectAllow {
		t.Fatalf("expected allow for alice, got %s", dec.Effect)
	}

	// Should deny
	dec = cb.Evaluate(context.Background(), map[string]any{"user": "charlie"}, data)
	if dec.Effect != EffectDeny {
		t.Fatalf("expected deny for charlie, got %s", dec.Effect)
	}
}