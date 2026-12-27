package ir

// FlattenGroups rewrites a diagram that nests boxes in resource groups (every
// .rbx written before v0.9) to the form Rubix writes now: the group is a
// setting (ResourceGroup), and containers are networks and subnets only.
// Nothing about what it deploys changes, and boxes stay where they were on
// screen. The app does the same when it opens a file (frontend/src/lib/groups.ts).
func FlattenGroups(d *Diagram) {
	groups, at := map[string]bool{}, map[string]CanvasPosition{}
	for _, r := range d.Resources {
		if r.Type == TypeResourceGroup {
			groups[r.ID], at[r.ID] = true, r.Canvas
		}
	}
	by := map[string]string{} // what a belongs_to edge says
	edges := d.Edges[:0:0]
	for _, e := range d.Edges {
		if e.Relationship == RelBelongsTo && groups[e.Target] {
			by[e.Source] = e.Target
			continue
		}
		edges = append(edges, e)
	}
	d.Edges = edges
	res := make([]Resource, len(d.Resources))
	for i, r := range d.Resources {
		g := by[r.ID]
		if groups[r.ContainerID] {
			if g == "" {
				g = r.ContainerID
			}
			r.Canvas.X += at[r.ContainerID].X
			r.Canvas.Y += at[r.ContainerID].Y
			r.ContainerID = ""
		}
		if r.ResourceGroup == "" && HasGroup(r.Type) {
			r.ResourceGroup = g
		}
		res[i] = r
	}
	d.Resources = res
	// A box whose group is its network's follows the network: no need to say so.
	for i, r := range d.Resources {
		if r.ResourceGroup != "" && r.ContainerID != "" && r.ResourceGroup == ResourceGroupOf(d, r.ContainerID) {
			d.Resources[i].ResourceGroup = ""
		}
	}
}
