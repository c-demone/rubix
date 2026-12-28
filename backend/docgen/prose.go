package docgen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/c-demone/rubix/backend/assistant"
)

// Sections the model writes prose for, in document order.
var Sections = []string{"overview", "architecture", "network", "security", "cost", "operate"}

// Prose is the model's words, by section.
type Prose map[string]string

// Doc is a design document: the facts, the prose, and what the number
// check took out.
type Doc struct {
	Facts   Facts    `json:"facts"`
	Prose   Prose    `json:"prose"`
	Dropped []string `json:"dropped,omitempty"` // sentences removed for numbers not in the facts
	Writer  string   `json:"writer"`            // "model" or "demo"
}

const system = `You write the prose of an Azure architecture design document for Rubix. You get the design's facts as JSON: resources, networks and subnets, NSG rules, network flows worked out by Rubix's network model, Review's findings, the cost estimate and how it's deployed. Tables with every number are printed beside your text.

Answer with one JSON object and nothing else, with these keys, each a few short paragraphs of plain text (no headings, no tables, no Markdown except "- " bullet lines):
- overview: what the design is for and its main parts, for a reader who hasn't seen the diagram.
- architecture: how it works, following a request or job through the parts.
- network: how traffic gets in, between the tiers, and out; what's private.
- security: the posture (exposure, identities, secrets, private endpoints) and what Review's findings mean; say plainly if errors or warnings remain.
- cost: what drives the cost and where it could be lower, by resource name.
- operate: how it's deployed and run (Plan and Deploy in Rubix, state, budget, logs, access through Bastion), and what a team must provide (the inputs).

Rules: use only what the facts say; never invent resources, settings, ports or prices. Don't write numbers (counts, prices, sizes, ports, addresses): name things instead and let the tables carry the figures. Any sentence with a number that isn't in the facts is removed. Use the resources' names as written.`

// Write asks the model for the prose and checks it.
func Write(ctx context.Context, p assistant.Provider, f Facts) (Doc, error) {
	b, _ := json.Marshal(f)
	private := assistant.NewPrivate() // IDs and email addresses don't go to the provider
	r, err := p.Turn(ctx, system, []assistant.Message{{Role: assistant.User, Text: "Design facts:\n" + private.Hide(string(b))}}, nil)
	if err != nil {
		return Doc{}, err
	}
	prose, err := parse(string(private.Restore([]byte(r.Text))))
	if err != nil {
		return Doc{}, err
	}
	doc := Doc{Facts: f, Prose: prose, Writer: "model"}
	doc.Prose, doc.Dropped = CheckNumbers(prose, f)
	return doc, nil
}

func parse(text string) (Prose, error) {
	i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if i < 0 || j < i {
		return nil, errors.New("the model didn't answer with the document's sections; try again or another model")
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(text[i:j+1]), &raw); err != nil {
		return nil, fmt.Errorf("the model's answer wasn't readable JSON: %w", err)
	}
	p := Prose{}
	for _, s := range Sections {
		switch v := raw[s].(type) {
		case string:
			p[s] = strings.TrimSpace(v)
		case []any: // a list of paragraphs
			var parts []string
			for _, x := range v {
				parts = append(parts, fmt.Sprint(x))
			}
			p[s] = strings.Join(parts, "\n\n")
		}
	}
	if p["overview"] == "" {
		return nil, errors.New("the model left out the overview; try again")
	}
	return p, nil
}

var (
	numRe = regexp.MustCompile(`\d[\d.,/]*`)
)

// sentences splits text at a full stop, question or exclamation mark that
// ends a word (not the point in 140.50), and at line breaks, keeping both.
func sentences(text string) []string {
	var out []string
	start := 0
	rs := []rune(text)
	for i := 0; i < len(rs); i++ {
		end := rs[i] == '\n'
		if (rs[i] == '.' || rs[i] == '!' || rs[i] == '?') && (i+1 == len(rs) || rs[i+1] == ' ' || rs[i+1] == '\n') {
			end = true
			if i+1 < len(rs) && rs[i+1] == ' ' {
				i++
			}
		}
		if end {
			out = append(out, string(rs[start:i+1]))
			start = i + 1
		}
	}
	if start < len(rs) {
		out = append(out, string(rs[start:]))
	}
	return out
}

// allowedNumbers is every number that appears in the facts, as written.
func allowedNumbers(f Facts) map[string]bool {
	b, _ := json.Marshal(f)
	ok := map[string]bool{}
	for _, n := range numRe.FindAllString(string(b), -1) {
		ok[strings.TrimRight(n, ".,/")] = true
	}
	// Totals and prices as people write them.
	if f.Cost != nil {
		for _, v := range []float64{f.Cost.Monthly, f.Cost.Budget} {
			ok[fmt.Sprintf("%.0f", v)], ok[fmt.Sprintf("%.2f", v)] = true, true
			ok[commas(v)] = true
		}
		for _, l := range f.Cost.Lines {
			ok[fmt.Sprintf("%.0f", l.Monthly)], ok[fmt.Sprintf("%.2f", l.Monthly)] = true, true
		}
	}
	return ok
}

func commas(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// CheckNumbers removes every sentence with a number that isn't in the facts
// (inside a word, like vm-web-1 or Standard_D8s_v5, a digit is part of a name
// and is checked as the whole word). It returns the prose kept and the
// sentences removed.
func CheckNumbers(p Prose, f Facts) (Prose, []string) {
	ok := allowedNumbers(f)
	names := map[string]bool{}
	for _, r := range f.Resources {
		names[strings.ToLower(r.Name)] = true
	}
	out, dropped := Prose{}, []string(nil)
	for k, text := range p {
		var b strings.Builder
		for _, s := range sentences(text) {
			if bad := badNumber(s, ok, names); bad != "" {
				dropped = append(dropped, strings.TrimSpace(s))
				continue
			}
			b.WriteString(s)
		}
		out[k] = strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(b.String(), "\n\n"))
	}
	return out, dropped
}

var wordRe = regexp.MustCompile(`[\p{L}\p{N}_./:-]*\d[\p{L}\p{N}_./:-]*`)

func badNumber(s string, ok, names map[string]bool) string {
	for _, w := range wordRe.FindAllString(s, -1) {
		w = strings.TrimRight(w, ".,:;-/")
		if names[strings.ToLower(w)] || ok[w] {
			continue
		}
		// A word that's only a number (or a price, a port range, a CIDR) must be in the facts.
		if regexp.MustCompile(`^[\d.,/:-]+$`).MatchString(w) {
			return w
		}
		// Letters and digits together (D8s_v5, IPv4, tcp/443, A4): a name or unit;
		// its numeric part must still be a fact.
		for _, n := range numRe.FindAllString(w, -1) {
			n = strings.TrimRight(n, ".,/")
			if !ok[n] && !strings.Contains(strings.ToLower(w), "ipv") {
				return w
			}
		}
	}
	return ""
}

// DemoProse writes the prose without a model, from the facts, for demo mode.
func DemoProse(f Facts) Prose {
	names := func(cat string) []string {
		var out []string
		for _, r := range f.Resources {
			if strings.EqualFold(r.Category, cat) && !strings.Contains(strings.ToLower(r.Type), "resource group") {
				out = append(out, r.Name)
			}
		}
		return out
	}
	list := func(xs []string) string {
		switch len(xs) {
		case 0:
			return "none"
		case 1:
			return xs[0]
		}
		return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
	}
	p := Prose{}
	desc := f.Description
	if desc == "" {
		desc = "This document describes the design as drawn in Rubix."
	}
	p["overview"] = fmt.Sprintf("%s\n\nIt runs in %s as a %s environment. Its compute is %s; its storage and data services are %s.",
		desc, f.Region, f.Environment, list(names("compute")), list(append(names("storage"), names("data")...)))
	var front []string
	for _, in := range f.Inbound {
		front = append(front, in.Via)
	}
	if len(front) > 0 {
		p["architecture"] = fmt.Sprintf("Requests from the internet arrive at %s and are passed to %s. Those servers read and write the services listed under Network flows over the virtual network.", list(dedupe(front)), list(names("compute")))
	} else {
		p["architecture"] = fmt.Sprintf("Nothing in the design takes traffic from the internet. People and jobs reach %s from inside the network, and they use the services listed under Network flows.", list(names("compute")))
	}
	var nets []string
	for _, n := range f.Networks {
		nets = append(nets, n.Name)
	}
	p["network"] = fmt.Sprintf("The design's network is %s, split into subnets by role, each with its own network security group where it needs one. The tables below list every subnet, NSG rule and flow, as Rubix's network model works them out.", list(nets))
	sec := "Review finds no errors or warnings."
	if f.Review.Errors+f.Review.Warnings > 0 {
		sec = "Review still finds errors or warnings, listed below; deal with them before deploying to production."
	}
	p["security"] = sec + " " + map[bool]string{true: "Some resources are reachable from the internet; each entry point is listed under Network flows with the rule that opens it.", false: "Nothing is reachable from the internet."}[len(f.Inbound) > 0]
	if f.Cost != nil && len(f.Cost.Lines) > 0 {
		p["cost"] = fmt.Sprintf("The estimate comes from Azure's retail price list. %s costs the most; the table lists every priced resource. Services billed by use are not in the total.", f.Cost.Lines[0].Name)
	} else {
		p["cost"] = "Azure's price list couldn't be reached when this was written, so the estimate is missing; open the cost panel in Rubix to price it."
	}
	p["operate"] = "Deploy it from Rubix: run Plan to see what will change, then Deploy. Rubix keeps the deployment's state encrypted and records every run on the Deployments page. Fill in the inputs listed below first."
	return p
}

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
