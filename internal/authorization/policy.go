package authorization

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Effect string

const (
	EffectRead        Effect = "read"
	EffectWrite       Effect = "write"
	EffectDestructive Effect = "destructive"
)

type Decision string

const (
	DecisionAllow               Decision = "allow"
	DecisionRequireConfirmation Decision = "require_confirmation"
	DecisionDeny                Decision = "deny"
)

type Principal struct {
	ID   string `yaml:"id" json:"id"`
	Type string `yaml:"type" json:"type"`
}

type principalContextKey struct{}

// WithPrincipal is intended only for a trusted adapter after authenticating
// the caller. Never populate it from ordinary tool input.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	if !ok || strings.TrimSpace(principal.ID) == "" || strings.TrimSpace(principal.Type) == "" {
		return Principal{}, false
	}
	return principal, true
}

type Rule struct {
	PrincipalID string   `yaml:"principal_id" json:"principal_id"`
	ToolID      string   `yaml:"tool_id" json:"tool_id"`
	Effect      Effect   `yaml:"effect" json:"effect"`
	Decision    Decision `yaml:"decision" json:"decision"`
}

type Policy struct {
	Version string `yaml:"version" json:"version"`
	Rules   []Rule `yaml:"rules" json:"rules"`
}

type Request struct {
	ToolID string
	Effect Effect
}

type Result struct {
	Principal Principal
	Decision  Decision
	PolicyVersion string
}

var ErrUnauthenticated = errors.New("authenticated principal is required")

func (p Policy) Validate() error {
	if strings.TrimSpace(p.Version) == "" {
		return errors.New("policy version is required")
	}
	seen := make(map[string]struct{}, len(p.Rules))
	for i, rule := range p.Rules {
		if strings.TrimSpace(rule.PrincipalID) == "" || strings.TrimSpace(rule.ToolID) == "" {
			return fmt.Errorf("policy rule %d requires principal_id and tool_id", i)
		}
		if !validEffect(rule.Effect) {
			return fmt.Errorf("policy rule %d has invalid effect %q", i, rule.Effect)
		}
		if !validDecision(rule.Decision) {
			return fmt.Errorf("policy rule %d has invalid decision %q", i, rule.Decision)
		}
		key := rule.PrincipalID + "\x00" + rule.ToolID + "\x00" + string(rule.Effect)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate policy rule for principal %q, tool %q and effect %q", rule.PrincipalID, rule.ToolID, rule.Effect)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// Authorize fails closed when identity or policy is invalid. Exact rules take
// precedence over principal and tool wildcards. Destructive defaults to deny.
func (p Policy) Authorize(ctx context.Context, request Request) (Result, error) {
	principal, ok := PrincipalFromContext(ctx)
	if !ok {
		return Result{}, ErrUnauthenticated
	}
	if err := p.Validate(); err != nil {
		return Result{}, fmt.Errorf("invalid authorization policy: %w", err)
	}
	if strings.TrimSpace(request.ToolID) == "" || !validEffect(request.Effect) {
		return Result{}, errors.New("valid tool id and effect are required")
	}

	bestScore := -1
	decision := defaultDecision(request.Effect)
	for _, rule := range p.Rules {
		if rule.Effect != request.Effect {
			continue
		}
		if rule.PrincipalID != "*" && rule.PrincipalID != principal.ID {
			continue
		}
		if rule.ToolID != "*" && rule.ToolID != request.ToolID {
			continue
		}
		score := 0
		if rule.PrincipalID != "*" { score += 2 }
		if rule.ToolID != "*" { score += 1 }
		if score > bestScore {
			bestScore = score
			decision = rule.Decision
		}
	}
	return Result{Principal: principal, Decision: decision, PolicyVersion: p.Version}, nil
}

func defaultDecision(effect Effect) Decision {
	switch effect {
	case EffectRead:
		return DecisionAllow
	case EffectWrite:
		return DecisionRequireConfirmation
	default:
		return DecisionDeny
	}
}

func validEffect(effect Effect) bool {
	return effect == EffectRead || effect == EffectWrite || effect == EffectDestructive
}

func validDecision(decision Decision) bool {
	return decision == DecisionAllow || decision == DecisionRequireConfirmation || decision == DecisionDeny
}
