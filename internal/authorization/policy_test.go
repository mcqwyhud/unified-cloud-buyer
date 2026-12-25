package authorization

import (
	"context"
	"errors"
	"testing"
)

func TestAuthorizeRequiresPrincipal(t *testing.T) {
	policy := Policy{Version: "1"}
	_, err := policy.Authorize(context.Background(), Request{ToolID: "purchase", Effect: EffectWrite})
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated error, got %v", err)
	}
}

func TestDefaultDecisionsFailClosedForWrites(t *testing.T) {
	policy := Policy{Version: "1"}
	ctx := WithPrincipal(context.Background(), Principal{ID: "agent-a", Type: "service"})
	cases := []struct { effect Effect; want Decision }{
		{EffectRead, DecisionAllow},
		{EffectWrite, DecisionRequireConfirmation},
		{EffectDestructive, DecisionDeny},
	}
	for _, tc := range cases {
		got, err := policy.Authorize(ctx, Request{ToolID: "resource.test", Effect: tc.effect})
		if err != nil { t.Fatal(err) }
		if got.Decision != tc.want { t.Fatalf("effect %s: got %s, want %s", tc.effect, got.Decision, tc.want) }
		if got.Principal.ID != "agent-a" || got.PolicyVersion != "1" { t.Fatalf("missing authorization audit context: %+v", got) }
	}
}

func TestSpecificRuleOverridesWildcard(t *testing.T) {
	policy := Policy{Version: "7", Rules: []Rule{
		{PrincipalID: "*", ToolID: "*", Effect: EffectWrite, Decision: DecisionDeny},
		{PrincipalID: "agent-a", ToolID: "purchase", Effect: EffectWrite, Decision: DecisionAllow},
	}}
	ctx := WithPrincipal(context.Background(), Principal{ID: "agent-a", Type: "service"})
	got, err := policy.Authorize(ctx, Request{ToolID: "purchase", Effect: EffectWrite})
	if err != nil { t.Fatal(err) }
	if got.Decision != DecisionAllow { t.Fatalf("got %s, want allow", got.Decision) }
}

func TestPolicyRejectsDuplicateAndInvalidRules(t *testing.T) {
	policy := Policy{Version: "1", Rules: []Rule{
		{PrincipalID: "agent-a", ToolID: "purchase", Effect: EffectWrite, Decision: DecisionAllow},
		{PrincipalID: "agent-a", ToolID: "purchase", Effect: EffectWrite, Decision: DecisionDeny},
	}}
	if err := policy.Validate(); err == nil { t.Fatal("expected duplicate rule error") }
}
