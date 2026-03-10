package handlers

import "net/http"

// ResolveVMSizes returns all available Azure VM sizes for a given region.
// The frontend uses this to populate the dynamic VM size picker table in
// the Properties Panel (power user override of the abstract t-shirt size).
//
// Query params:
//   - region: Azure region slug (e.g. "uksouth") — defaults to credential region
//
// Response:
//
//	{
//	  "ok": true,
//	  "region": "uksouth",
//	  "vm_sizes": [
//	    { "name": "Standard_B1s", "vcpus": 1, "memory_gb": 1, "category": "B-series" },
//	    ...
//	  ]
//	}
//
// Results are cached in memory for 24 hours per region.
// STUB: resolution service not yet implemented.
func ResolveVMSizes(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "resolution service not yet implemented",
		})
	}
}

// ResolveRegions returns all Azure regions available to the configured subscription.
//
// Response:
//
//	{
//	  "ok": true,
//	  "regions": [
//	    { "name": "uksouth",    "display_name": "UK South",    "geography": "United Kingdom" },
//	    { "name": "ukwest",     "display_name": "UK West",     "geography": "United Kingdom" },
//	    ...
//	  ]
//	}
//
// STUB: resolution service not yet implemented.
// TODO: Implement other cloud providers.
func ResolveRegions(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "resolution service not yet implemented",
		})
	}
}

// ResolveOSImages returns supported OS images mapped to Rubix abstract OS names.
// Used to show human-friendly OS labels in the Properties Panel while
// keeping the IR clean with abstract names like "ubuntu-22.04".
//
// Response:
//
//	{
//	  "ok": true,
//	  "images": [
//	    {
//	      "rubix_name":   "ubuntu-22.04",
//	      "display_name": "Ubuntu 22.04 LTS",
//	      "publisher":    "Canonical",
//	      "offer":        "0001-com-ubuntu-server-jammy",
//	      "sku":          "22_04-lts-gen2",
//	      "version":      "latest"
//	    },
//	    ...
//	  ]
//	}
//
// STUB: resolution service not yet implemented.
func ResolveOSImages(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "resolution service not yet implemented",
		})
	}
}

// ResolveZones returns availability zones for a given region.
// Not all Azure regions support AZs.
//
// Query params:
//   - region: Azure region slug
//
// Response:
//
//	{
//	  "ok": true,
//	  "region": "uksouth",
//	  "zones": ["1", "2", "3"],
//	  "zones_supported": true
//	}
//
// STUB: resolution service not yet implemented.
func ResolveZones(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "resolution service not yet implemented",
		})
	}
}
