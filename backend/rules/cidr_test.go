package rules

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// --8<-- [start:test]
func TestWithin(t *testing.T) {
	cases := []struct {
		inner, outer string
		want         bool
	}{
		{"10.20.0.0/16", "10.0.0.0/8", true},    // a smaller range inside
		{"10.0.0.0/8", "10.0.0.0/8", true},      // the same range
		{"10.20.0.4", "10.0.0.0/8", true},       // one address
		{"10.0.0.0/7", "10.0.0.0/8", false},     // wider: also covers 11.x
		{"203.0.113.0/24", "10.0.0.0/8", false}, // somewhere else
		{"0.0.0.0/0", "10.0.0.0/8", false},      // everywhere
		{"*", "10.0.0.0/8", false},              // everywhere, as Azure writes it
		{"VirtualNetwork", "10.0.0.0/8", false}, // a service tag
		{"fd00::/64", "10.0.0.0/8", false},      // IPv6 is never inside IPv4
	}
	for _, c := range cases {
		got, err := within(c.inner, c.outer)
		if err != nil || got != c.want {
			t.Errorf("within(%s, %s) = %v, %v; want %v", c.inner, c.outer, got, err, c.want)
		}
	}
	if _, err := within("office", "10.0.0.0/8"); err == nil {
		t.Error("accepted an address that isn't one")
	}
}

// --8<-- [end:test]

// Through CEL: a typo in a range shows as a rule that couldn't be checked, and
// a wrong argument type is caught when the pack loads.
func TestCIDRWithinInARule(t *testing.T) {
	check := func(when string) ([]review.Finding, error) {
		e, err := New(&Pack{Name: "t", Rules: []Rule{{ID: "t.t", Title: "t", Severity: review.Error, Pillar: review.Security,
			AppliesTo: []ir.ResourceType{ir.TypeVPC}, When: when, Message: "m"}}})
		if err != nil {
			return nil, err
		}
		return e.Check(web()), nil
	}
	if fs, err := check(`cidr_within(resource.properties.cidr_block, "10.0.0.0/8")`); err != nil || len(fs) != 1 || fs[0].Severity != review.Error {
		t.Errorf("got %+v, %v", fs, err)
	}
	if fs, err := check(`cidr_within(resource.properties.cidr_block, "10.0.0/8")`); err != nil || len(fs) != 1 || !strings.Contains(fs[0].Message, "couldn't be checked") {
		t.Errorf("bad range: got %+v, %v", fs, err)
	}
	// A value that isn't text reaches CEL as "no such overload", not a crash.
	if fs, err := check(`cidr_within(resource.properties, "10.0.0.0/8")`); err != nil || len(fs) != 1 || !strings.Contains(fs[0].Message, "couldn't be checked") {
		t.Errorf("wrong type: got %+v, %v", fs, err)
	}
	if _, err := check(`cidr_within(8, "10.0.0.0/8")`); err == nil {
		t.Error("a number compiled as a range")
	}
}
