package rules

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// Lesson 4 of the training tells people its exercise has three problems, and
// that each can be fixed.
func TestLesson4Exercise(t *testing.T) {
	raw, err := os.ReadFile("../../examples/training/lesson-04-exercise.rbx")
	if err != nil {
		t.Fatal(err)
	}
	var d ir.Diagram
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"net.rdp-from-internet@vm-web2": true, "net.public-ip-on-compute@vm-web2": true, "storage.public-blob-access@st": true}
	rep := review.Run(&d, builtinEngine(t).Source())
	for _, f := range rep.Findings {
		if f.Severity == review.Info {
			continue
		}
		key := f.Rule + "@" + f.Resource
		if !want[key] {
			t.Errorf("unexpected finding %s: %s", key, f.Message)
		} else if f.Fix == nil {
			t.Errorf("%s has no fix", key)
		}
		delete(want, key)
	}
	for k := range want {
		t.Errorf("missing %s", k)
	}
}
