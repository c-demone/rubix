package rules

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func TestRequiredTags(t *testing.T) {
	d := web()
	d.Metadata.RequiredTags = []ir.RequiredTag{{Name: "CostCenter"}, {Name: "Environment", Values: []string{"dev", "prod"}}}
	got := byRule(RequiredTags(d))
	f, ok := got["tags.required@rg"]
	if !ok || !strings.Contains(f.Message, "CostCenter, Environment") {
		t.Fatalf("missing: %+v", got)
	}
	if f.Fix == nil || f.Fix.Label != "Add Environment = dev to rg-web" || f.Fix.Ops[0].Path != "properties.tags" {
		t.Fatalf("fix: %+v", f.Fix)
	}
	// The diagram's tags cover every group; a bad value is reported where it's set.
	d.Metadata.Tags = map[string]string{"CostCenter": "1234", "Environment": "staging"}
	got = byRule(RequiredTags(d))
	if _, ok := got["tags.required@rg"]; ok {
		t.Fatalf("still missing: %+v", got)
	}
	if v, ok := got["tags.value@"]; !ok || !strings.Contains(v.Message, `"staging"`) || !strings.Contains(v.Hint, "dev, prod") {
		t.Fatalf("value: %+v", got)
	}
	// A group's own tag counts too.
	d.Metadata.Tags = map[string]string{"CostCenter": "1234"}
	d.Resources[0].Properties.Tags = map[string]string{"Environment": "prod"}
	if fs := RequiredTags(d); len(fs) != 0 {
		t.Fatalf("expected none: %+v", fs)
	}
	d.Metadata.RequiredTags = nil
	if RequiredTags(d) != nil {
		t.Fatal("findings without required tags")
	}
}
