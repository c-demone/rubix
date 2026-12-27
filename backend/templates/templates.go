// Package templates ships starter diagrams embedded in the binary.
// The flagship is an HPC cluster, since that is what Rubix is built to draw.
package templates

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/c-demone/rubix/backend/ir"
)

//go:embed *.json
var files embed.FS

// Template is a ready-made diagram plus what a user must still fill in.
type Template struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Group is the heading it's listed under on the start screen.
	Group string `json:"group"`
	// Summary is one short line; Description is the whole story.
	Summary     string   `json:"summary"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	// Needs lists values the template cannot know, such as the user's SSH key.
	Needs []string `json:"needs"`
	// ApproxMonthlyUSD is a rough list-price estimate in USD (0 = free). The
	// app converts it to the currency chosen in Settings.
	ApproxMonthlyUSD float64    `json:"approx_monthly_usd"`
	Diagram          ir.Diagram `json:"diagram"`
}

// order is how the start screen lists them: simplest first, then HPC (what
// Rubix is built to draw), then what a platform team sets up once.
var order = []string{
	"network-starter", "small-business-web-app", "web-tier",
	"hpc-cluster", "secure-hpc-landing-zone", "cyclecloud",
	"deployer-role", "state-personal", "state-enterprise",
}

// All returns every template in the start screen's order.
func All() ([]Template, error) {
	ents, err := files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var out []Template
	for _, e := range ents {
		b, err := files.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		var t Template
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		return slices.Index(order, out[i].ID) < slices.Index(order, out[j].ID)
	})
	return out, nil
}

// Get returns one template by id.
func Get(id string) (Template, bool) {
	all, _ := All()
	for _, t := range all {
		if t.ID == id {
			return t, true
		}
	}
	return Template{}, false
}

// Ordered reports whether a template has a place in the start screen's order.
func Ordered(id string) bool { return slices.Contains(order, id) }
