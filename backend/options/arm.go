// Package options serves the pick lists in the inspector from Azure: VM sizes,
// disk types and regions. With a connection it asks Azure Resource Manager
// what the subscription can use in a region; without one it uses Azure's
// public price list (VM sizes) or Rubix's built-in lists. Answers are cached
// per connection and region for a day, and a stale answer is used when Azure
// can't be reached. The same data feeds preflight (sizes offered and quota).
package options

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ARM reads Azure Resource Manager. It only ever sends GET requests.
type ARM struct {
	BaseURL string // https://management.azure.com unless testing
	HTTP    *http.Client
}

// DefaultARM is the public Azure cloud.
func DefaultARM() *ARM {
	return &ARM{BaseURL: "https://management.azure.com", HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// maxARMPages bounds a paged list (the SKU list for a region is one or two pages).
const maxARMPages = 20

// list GETs path and every nextLink page, appending each page's value to out.
func list[T any](ctx context.Context, a *ARM, token, path string) ([]T, error) {
	next := a.BaseURL + path
	var out []T
	for i := 0; next != "" && i < maxARMPages; i++ {
		if !strings.HasPrefix(next, a.BaseURL) {
			return nil, fmt.Errorf("unexpected next page %q", next) // never send the token anywhere else
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, next, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := a.HTTP.Do(req)
		if err != nil {
			return nil, fmt.Errorf("asking Azure: %w", err)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			var e struct {
				Error struct{ Code, Message string } `json:"error"`
			}
			_ = json.Unmarshal(body, &e)
			if e.Error.Message != "" {
				return nil, fmt.Errorf("Azure answered %s: %s", resp.Status, e.Error.Message)
			}
			return nil, fmt.Errorf("Azure answered %s", resp.Status)
		}
		var p struct {
			Value    []T    `json:"value"`
			NextLink string `json:"nextLink"`
		}
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, fmt.Errorf("reading Azure's answer: %w", err)
		}
		out = append(out, p.Value...)
		next = p.NextLink
	}
	return out, nil
}

// SKU is one entry of Microsoft.Compute/skus.
type SKU struct {
	ResourceType string `json:"resourceType"`
	Name         string `json:"name"`
	Family       string `json:"family"`
	LocationInfo []struct {
		Location string   `json:"location"`
		Zones    []string `json:"zones"`
	} `json:"locationInfo"`
	Capabilities []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"capabilities"`
	Restrictions []struct {
		Type            string `json:"type"` // Location | Zone
		ReasonCode      string `json:"reasonCode"`
		RestrictionInfo struct {
			Locations []string `json:"locations"`
			Zones     []string `json:"zones"`
		} `json:"restrictionInfo"`
	} `json:"restrictions"`
}

// Capability returns a named capability ("vCPUs", "MemoryGB", "GPUs") or "".
func (s SKU) Capability(name string) string {
	for _, c := range s.Capabilities {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// Restricted says why the subscription can't use the SKU in the region at
// all, or "".
func (s SKU) Restricted() string {
	for _, r := range s.Restrictions {
		if r.Type == "Location" {
			if r.ReasonCode == "NotAvailableForSubscription" {
				return "not available to this subscription here"
			}
			return "restricted here (" + r.ReasonCode + ")"
		}
	}
	return ""
}

// Zones are the availability zones the subscription can use the SKU in.
func (s SKU) Zones() []string {
	blocked := map[string]bool{}
	for _, r := range s.Restrictions {
		if r.Type == "Zone" {
			for _, z := range r.RestrictionInfo.Zones {
				blocked[z] = true
			}
		}
	}
	var out []string
	for _, li := range s.LocationInfo {
		for _, z := range li.Zones {
			if !blocked[z] {
				out = append(out, z)
			}
		}
	}
	return out
}

func (a *ARM) skus(ctx context.Context, token, subscription, region string) ([]SKU, error) {
	return list[SKU](ctx, a, token, fmt.Sprintf("/subscriptions/%s/providers/Microsoft.Compute/skus?api-version=2021-07-01&$filter=%s",
		subscription, strings.ReplaceAll(fmt.Sprintf("location eq '%s'", region), " ", "%20")))
}

// Usage is one quota counter from Microsoft.Compute/locations/{region}/usages:
// "cores" (all regular vCPUs), "lowPriorityCores" (Spot) or a family.
type Usage struct {
	Current int64 `json:"currentValue"`
	Limit   int64 `json:"limit"`
	Name    struct {
		Value string `json:"value"`
		Label string `json:"localizedValue"`
	} `json:"name"`
}

func (a *ARM) usages(ctx context.Context, token, subscription, region string) ([]Usage, error) {
	return list[Usage](ctx, a, token, fmt.Sprintf("/subscriptions/%s/providers/Microsoft.Compute/locations/%s/usages?api-version=2023-09-01",
		subscription, region))
}

// Location is one region the subscription can use.
type Location struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Metadata    struct {
		RegionType string `json:"regionType"`
		Category   string `json:"regionCategory"`
		Geography  string `json:"geographyGroup"`
	} `json:"metadata"`
	Zones []struct {
		LogicalZone string `json:"logicalZone"`
	} `json:"availabilityZoneMappings"`
}

func (a *ARM) locations(ctx context.Context, token, subscription string) ([]Location, error) {
	return list[Location](ctx, a, token, fmt.Sprintf("/subscriptions/%s/locations?api-version=2022-12-01", subscription))
}
