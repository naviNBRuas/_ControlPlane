package main

import (
	"context"
	"fmt"

	"controlplane/policy-engine/internal/engine"
)

func main() {
	b := engine.Bundle{Policies: []engine.Policy{{
		Name:    "demo",
		Version: "1",
		Rules: []engine.Rule{
			{ID: "allow-read", Effect: engine.EffectAllow, Condition: "input.action == 'read'"},
			{ID: "deny-delete", Effect: engine.EffectDeny, Condition: "input.action == 'delete'"},
		},
	}}}

	cb, err := engine.CompileBundle(b, nil)
	if err != nil {
		panic(err)
	}

	for _, action := range []string{"read", "write", "delete"} {
		dec := cb.Evaluate(context.Background(), map[string]any{"action": action}, nil)
		fmt.Printf("action=%s -> effect=%s reason=%s\n", action, dec.Effect, dec.Reason)
	}
}