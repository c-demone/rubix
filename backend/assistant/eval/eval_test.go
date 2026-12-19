package eval

import (
	"context"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/assistant"
)

// TestScripted runs the eval set against the scripted model: every case
// must reach a clean proposal, and Rubix's checks must have sent the flawed
// first draft back (the loop works).
func TestScripted(t *testing.T) {
	for _, c := range Cases {
		t.Run(c.Name, func(t *testing.T) {
			r := Run(context.Background(), assistant.Scripted{}, c)
			if !r.Passed {
				t.Fatalf("%s failed: %v\nreply:\n%s", c.Name, r.Problems, r.Reply)
			}
			if r.Drafts != 1 || r.Proposals != 1 {
				t.Errorf("drafts sent back %d, proposals shown %d; want 1 and 1", r.Drafts, r.Proposals)
			}
			if !strings.Contains(r.Reply, "sent my first draft back") || !strings.Contains(r.Reply, "checks are clean") {
				t.Errorf("reply: %s", r.Reply)
			}
			if r.Rounds > 5 {
				t.Errorf("%d rounds", r.Rounds)
			}
		})
	}
}

// TestGradeCatchesExposure: the grader fails a design that exposes SSH.
func TestGradeCatchesExposure(t *testing.T) {
	p, _ := assistant.PlanFor("web app")
	d, err := p.Draft(Run0(), true)
	if err != nil {
		t.Fatal(err)
	}
	if probs := Grade(Reviewer(), d, Cases[0]); len(probs) == 0 {
		t.Fatal("a draft with SSH open to the internet passed")
	}
}
