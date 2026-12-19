package rules

import (
	"fmt"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// Rule ids of the required-tags checks.
const (
	RuleTagsRequired = "tags.required"
	RuleTagsValue    = "tags.value"
)

// RequiredTags is a Review source for the diagram's required tags. Tags
// reach a resource from the diagram, from its resource group and from
// itself, so a tag missing from the diagram and from a resource group is
// reported once, on that group, with a Fix that adds it there (the first
// allowed value; none when any value is allowed, since only you know it). A
// tag set anywhere to a value that isn't allowed is reported where it's set.
func RequiredTags(d *ir.Diagram) []review.Finding {
	req := d.Metadata.RequiredTags
	if len(req) == 0 {
		return nil
	}
	var out []review.Finding
	allowed := func(rt ir.RequiredTag, v string) bool {
		if len(rt.Values) == 0 {
			return strings.TrimSpace(v) != ""
		}
		for _, a := range rt.Values {
			if a == v {
				return true
			}
		}
		return false
	}
	valueFinding := func(rt ir.RequiredTag, where, resource, v string) review.Finding {
		msg := fmt.Sprintf("%s sets tag %s to %q, which isn't allowed", where, rt.Name, v)
		hint := "Allowed: " + strings.Join(rt.Values, ", ") + "."
		if len(rt.Values) == 0 {
			msg, hint = fmt.Sprintf("%s sets tag %s to an empty value", where, rt.Name), "Give it a value."
		}
		return review.Finding{Rule: RuleTagsValue, Severity: review.Error, Pillar: review.Operations, Source: "Rubix",
			Resource: resource, Message: msg, Hint: hint}
	}
	for _, rt := range req {
		if v, ok := d.Metadata.Tags[rt.Name]; ok && !allowed(rt, v) {
			out = append(out, valueFinding(rt, "The diagram", "", v))
		}
	}
	for _, r := range d.Resources {
		if !ir.TaggableTypes[r.Type] {
			continue
		}
		for _, rt := range req {
			if v, ok := r.Properties.Tags[rt.Name]; ok && !allowed(rt, v) {
				out = append(out, valueFinding(rt, r.Name, r.ID, v))
			}
		}
		if r.Type != ir.TypeResourceGroup {
			continue
		}
		var missing []ir.RequiredTag
		for _, rt := range req {
			_, inDiagram := d.Metadata.Tags[rt.Name]
			_, inGroup := r.Properties.Tags[rt.Name]
			if !inDiagram && !inGroup {
				missing = append(missing, rt)
			}
		}
		if len(missing) == 0 {
			continue
		}
		names := make([]string, len(missing))
		for i, m := range missing {
			names[i] = m.Name
		}
		f := review.Finding{Rule: RuleTagsRequired, Severity: review.Error, Pillar: review.Operations, Source: "Rubix",
			Resource: r.ID, Field: "properties.tags",
			Message: fmt.Sprintf("%s and everything in it lack the required tag%s %s", r.Name, plural(len(names)), strings.Join(names, ", ")),
			Hint:    "Add them to this resource group's Tags, or to the diagram's tags (Settings › Tags) to cover every group."}
		if fix := tagsFix(r, missing); fix != nil {
			f.Fix = fix
		}
		out = append(out, f)
	}
	return out
}

// tagsFix adds the missing tags that have allowed values (the first one) to
// the group's tags.
func tagsFix(rg ir.Resource, missing []ir.RequiredTag) *review.Fix {
	tags := map[string]string{}
	for k, v := range rg.Properties.Tags {
		tags[k] = v
	}
	var added []string
	for _, m := range missing {
		if len(m.Values) > 0 {
			tags[m.Name] = m.Values[0]
			added = append(added, m.Name+" = "+m.Values[0])
		}
	}
	if len(added) == 0 {
		return nil
	}
	sort.Strings(added)
	return &review.Fix{Label: "Add " + strings.Join(added, ", ") + " to " + rg.Name,
		Ops: []review.Op{{Op: "set", Resource: rg.ID, Path: "properties.tags", Value: tags}}}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
