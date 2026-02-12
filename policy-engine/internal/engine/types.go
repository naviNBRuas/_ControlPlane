package engine

// Effect represents the outcome a rule enforces.
// Currently limited to allow/deny, but extensible for future effects (e.g., warn, log-only).
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Rule defines a single policy rule expressed as a CEL condition.
// When the condition evaluates to true, the rule's effect is applied.
type Rule struct {
	ID          string   `json:"id" yaml:"id"`
	Description string   `json:"description" yaml:"description"`
	Effect      Effect   `json:"effect" yaml:"effect"`
	Condition   string   `json:"condition" yaml:"condition"`
	Tags        []string `json:"tags" yaml:"tags"`
}

// Policy groups related rules under a named policy.
type Policy struct {
	Name    string `json:"name" yaml:"name"`
	Version string `json:"version" yaml:"version"`
	Rules   []Rule `json:"rules" yaml:"rules"`
}

// Bundle represents a collection of policies that can be evaluated together.
type Bundle struct {
	Policies []Policy `json:"policies" yaml:"policies"`
}

// Decision captures the result of evaluating a bundle against an input.
type Decision struct {
	Effect       Effect        `json:"effect"`
	Reason       string        `json:"reason"`
	MatchedRules []RuleOutcome `json:"matchedRules"`
}

// RuleOutcome captures the result of a single rule evaluation.
type RuleOutcome struct {
	Policy string `json:"policy"`
	RuleID string `json:"ruleId"`
	Effect Effect `json:"effect"`
	Match  bool   `json:"match"`
	Error  string `json:"error,omitempty"`
}

// EvaluationOptions control how decisions are determined when multiple rules match.
type EvaluationOptions struct {
	// DenyOverrides ensures any matching deny wins over allow (default: true).
	DenyOverrides bool
	// DefaultEffect is applied when no rule matches (default: deny).
	DefaultEffect Effect
	// IncludeTags restricts evaluation to rules containing at least one of these tags.
	IncludeTags []string
	// ExcludeTags skips rules containing any of these tags.
	ExcludeTags []string
}

// DefaultEvaluationOptions returns sensible defaults.
func DefaultEvaluationOptions() EvaluationOptions {
	return EvaluationOptions{
		DenyOverrides: true,
		DefaultEffect: EffectDeny,
	}
}
