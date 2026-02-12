package engine

import (
	"context"
	"fmt"

	"github.com/google/cel-go/cel"
)

// CompiledBundle is a prepared, reusable evaluation plan for a bundle.
type CompiledBundle struct {
	compiled []compiledRule
	opts     EvaluationOptions
}

type compiledRule struct {
	policyName string
	rule       Rule
	program    cel.Program
	err        error
}

// CompileBundle validates the bundle and compiles CEL programs for all rules.
func CompileBundle(b Bundle, opts *EvaluationOptions) (*CompiledBundle, error) {
	options := DefaultEvaluationOptions()
	if opts != nil {
		options = *opts
	}

	if options.DefaultEffect == "" {
		options.DefaultEffect = EffectDeny
	}

	// Single CEL environment shared across rules; we expose `input` and `data` as dynamic types.
	env, err := cel.NewEnv(
		cel.Variable("input", cel.DynType),
		cel.Variable("data", cel.DynType),
	)
	if err != nil {
		return nil, fmt.Errorf("build CEL environment: %w", err)
	}

	var compiled []compiledRule
	for _, policy := range b.Policies {
		for _, rule := range policy.Rules {
			if rule.Effect != EffectAllow && rule.Effect != EffectDeny {
				compiled = append(compiled, compiledRule{policyName: policy.Name, rule: rule, err: fmt.Errorf("invalid effect: %s", rule.Effect)})
				continue
			}

			ast, iss := env.Parse(rule.Condition)
			if iss != nil && iss.Err() != nil {
				compiled = append(compiled, compiledRule{policyName: policy.Name, rule: rule, err: &CompilationError{
					PolicyName: policy.Name,
					RuleID:     rule.ID,
					Err:        fmt.Errorf("parse condition: %w", iss.Err()),
				}})
				continue
			}

			checked, iss := env.Check(ast)
			if iss != nil && iss.Err() != nil {
				compiled = append(compiled, compiledRule{policyName: policy.Name, rule: rule, err: &CompilationError{
					PolicyName: policy.Name,
					RuleID:     rule.ID,
					Err:        fmt.Errorf("type-check condition: %w", iss.Err()),
				}})
				continue
			}

			prog, err := env.Program(checked)
			if err != nil {
				compiled = append(compiled, compiledRule{policyName: policy.Name, rule: rule, err: &CompilationError{
					PolicyName: policy.Name,
					RuleID:     rule.ID,
					Err:        fmt.Errorf("compile condition: %w", err),
				}})
				continue
			}

			compiled = append(compiled, compiledRule{policyName: policy.Name, rule: rule, program: prog})
		}
	}

	return &CompiledBundle{compiled: compiled, opts: options}, nil
}

// Evaluate runs the compiled bundle against the provided input and data.
// Input is exposed as `input` and data as `data` (both dynamic types).
func (c *CompiledBundle) Evaluate(ctx context.Context, input, data any) Decision {
	matchedAllows := 0
	matchedDenies := 0
	outcomes := make([]RuleOutcome, 0, len(c.compiled))

	activation := map[string]any{
		"input": input,
		"data":  data,
	}

	for _, cr := range c.compiled {
		if !shouldEvaluate(cr.rule, c.opts) {
			continue
		}
		if cr.err != nil {
			outcomes = append(outcomes, RuleOutcome{
				Policy: cr.policyName,
				RuleID: cr.rule.ID,
				Effect: cr.rule.Effect,
				Match:  false,
				Error:  cr.err.Error(),
			})
			continue
		}

		val, _, err := cr.program.ContextEval(ctx, activation)
		if err != nil {
			outcomes = append(outcomes, RuleOutcome{
				Policy: cr.policyName,
				RuleID: cr.rule.ID,
				Effect: cr.rule.Effect,
				Match:  false,
				Error:  fmt.Sprintf("eval: %v", err),
			})
			continue
		}

		boolVal, ok := val.Value().(bool)
		if !ok {
			outcomes = append(outcomes, RuleOutcome{
				Policy: cr.policyName,
				RuleID: cr.rule.ID,
				Effect: cr.rule.Effect,
				Match:  false,
				Error:  fmt.Sprintf("condition did not return bool (got %T)", val.Value()),
			})
			continue
		}

		if boolVal {
			if cr.rule.Effect == EffectAllow {
				matchedAllows++
			} else if cr.rule.Effect == EffectDeny {
				matchedDenies++
			}
		}

		outcomes = append(outcomes, RuleOutcome{
			Policy: cr.policyName,
			RuleID: cr.rule.ID,
			Effect: cr.rule.Effect,
			Match:  boolVal,
		})
	}

	effect, reason := decide(matchedAllows, matchedDenies, c.opts)
	return Decision{
		Effect:       effect,
		Reason:       reason,
		MatchedRules: outcomes,
	}
}

func shouldEvaluate(r Rule, opts EvaluationOptions) bool {
	// Exclude tag check
	if len(opts.ExcludeTags) > 0 {
		for _, tag := range r.Tags {
			for _, ex := range opts.ExcludeTags {
				if tag == ex {
					return false
				}
			}
		}
	}
	if len(opts.IncludeTags) == 0 {
		return true
	}
	for _, tag := range r.Tags {
		for _, inc := range opts.IncludeTags {
			if tag == inc {
				return true
			}
		}
	}
	return false
}

func decide(allows, denies int, opts EvaluationOptions) (Effect, string) {
	if denies > 0 && (opts.DenyOverrides || allows == 0) {
		return EffectDeny, fmt.Sprintf("deny (%d matching deny rule%s)", denies, pluralize(denies))
	}
	if allows > 0 {
		return EffectAllow, fmt.Sprintf("allow (%d matching allow rule%s)", allows, pluralize(allows))
	}
	return opts.DefaultEffect, fmt.Sprintf("default %s (no matching rules)", opts.DefaultEffect)
}

func pluralize(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// ValidateBundle performs basic static validation without compiling CEL.
func ValidateBundle(b Bundle) error {
	var errs []string
	for i, p := range b.Policies {
		if p.Name == "" {
			errs = append(errs, fmt.Sprintf("policy[%d] missing name", i))
		}
		for j, r := range p.Rules {
			if r.ID == "" {
				errs = append(errs, fmt.Sprintf("policy[%s].rules[%d] missing id", p.Name, j))
			}
			if r.Condition == "" {
				errs = append(errs, fmt.Sprintf("policy[%s].rules[%s] missing condition", p.Name, r.ID))
			}
			if r.Effect != EffectAllow && r.Effect != EffectDeny {
				errs = append(errs, fmt.Sprintf("policy[%s].rules[%s] invalid effect %q", p.Name, r.ID, r.Effect))
			}
		}
	}
	if len(errs) > 0 {
		return &BundleValidationError{Errors: errs}
	}
	return nil
}
