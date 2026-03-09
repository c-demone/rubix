package handlers

import "net/http"

// Cost runs `infracost breakdown` against the last plan.json and returns
// per-resource cost estimates.
//
// Response shape (mirrors frontend CostBreakdown type in ir.ts):
//
//	{
//	  "total_monthly":  142.50,
//	  "total_hourly":   0.195,
//	  "currency":       "USD",
//	  "last_updated_at": "2025-07-01T12:00:00Z",
//	  "by_resource": [
//	    {
//	      "resource_id":   "vm-1",
//	      "resource_name": "web-server",
//	      "monthly_cost":  80.00,
//	      "hourly_cost":   0.11,
//	      "components": [
//	        { "name": "Compute", "unit": "hours", "monthly_cost": 75.00 },
//	        { "name": "OS disk", "unit": "months", "monthly_cost": 5.00 }
//	      ]
//	    }
//	  ]
//	}
//
// STUB: infracost runner not yet implemented.
func Cost(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "infracost runner not yet implemented",
		})
	}
}
