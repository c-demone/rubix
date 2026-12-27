package spend

import (
	"math"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// demoDaily are round figures a day for demo mode, in CAD.
var demoDaily = map[ir.ResourceType]float64{
	ir.TypeVirtualMachine: 2.4, ir.TypeScaleSet: 21, ir.TypeBlockStorage: 1.6, ir.TypeObjectStorage: 0.15, ir.TypeFileShare: 1.9,
	ir.TypeLustre: 64, ir.TypeLoadBalancer: 0.9, ir.TypeNATGateway: 1.6, ir.TypeFirewall: 41, ir.TypeBastion: 6.4,
	ir.TypePrivateEndpoint: 0.33, ir.TypeKeyVault: 0.02, ir.TypeLogAnalytics: 0.3,
}

// demoCharges makes up three weeks of spend for a diagram, the same each time.
func demoCharges(d *ir.Diagram, now time.Time) []charge {
	byID := map[string]ir.Resource{}
	for _, r := range d.Resources {
		byID[r.ID] = r
	}
	var out []charge
	for i, r := range d.Resources {
		rate, ok := demoDaily[r.Type]
		if !ok {
			continue
		}
		id := "/subscriptions/demo/resourceGroups/" + groupOf(r, byID) + "/providers/" + kinds[r.Type] + "/" + azureName(r)
		for back := 1; back <= 21; back++ {
			date := day(now).AddDate(0, 0, -back)
			wave := 1 + 0.12*math.Sin(float64(back+i))
			if wd := date.Weekday(); wd == time.Saturday || wd == time.Sunday {
				wave *= 0.72
			}
			if back == 1 {
				wave *= 0.6 // Azure is still adding to the latest day
			}
			out = append(out, charge{date: date, resource: id, amount: rate * wave})
		}
	}
	return out
}
