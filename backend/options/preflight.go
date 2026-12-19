package options

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
)

// Finding is one preflight result. Errors are things Azure would refuse
// (a size the region doesn't offer, or the subscription can't use); warnings
// are things that may fail (vCPU quota, which already-deployed VMs count
// against).
type Finding struct {
	Resource string `json:"resource"`
	Error    bool   `json:"error"`
	Quota    bool   `json:"quota,omitempty"` // a quota warning, not a size problem
	Message  string `json:"message"`
	// Rule and Hint are set by the state and deployer-role checks.
	Rule string `json:"rule,omitempty"`
	Hint string `json:"hint,omitempty"`
}

// Preflight checks a diagram's VMs and scale sets against what the
// diagram's subscription (or, without one, the connection's) can use: sizes offered in each region and zone,
// and regional vCPU quota. It is read-only. The error is auth.ErrNoToken (or
// a sign-in error) when the connection can't be used for lookups.
func (s *Service) Preflight(ctx context.Context, d *ir.Diagram, conn string) ([]Finding, error) {
	if s.Auth == nil || s.ARM == nil {
		return nil, auth.ErrNoToken
	}
	c, tok, err := s.token(ctx, conn)
	if err != nil {
		return nil, err
	}
	sub := subscriptionFor(d, c)
	type need struct {
		vcpus    int64
		resource []string
	}
	var out []Finding
	byRegion := map[string][]ir.Resource{}
	var regions []string
	for _, r := range d.Resources {
		if r.Type != ir.TypeVirtualMachine && r.Type != ir.TypeScaleSet {
			continue
		}
		reg := r.Region
		if reg == "" {
			reg = d.Metadata.Region
		}
		reg = cleanRegion(reg)
		if _, seen := byRegion[reg]; !seen {
			regions = append(regions, reg)
		}
		byRegion[reg] = append(byRegion[reg], r)
	}
	sort.Strings(regions)
	out = append(out, s.checkImages(ctx, d, tok, sub)...)
	for _, reg := range regions {
		skus, err := s.regionSKUs(ctx, conn, tok, sub, reg)
		if err != nil {
			return nil, err
		}
		bySize := map[string]SKU{}
		for _, k := range skus {
			if k.ResourceType == "virtualMachines" {
				bySize[strings.ToLower(k.Name)] = k
			}
		}
		needs := map[string]*need{}
		add := func(key string, n int64, who string) {
			if needs[key] == nil {
				needs[key] = &need{}
			}
			needs[key].vcpus += n
			needs[key].resource = append(needs[key].resource, who)
		}
		for _, r := range byRegion[reg] {
			size := azure.VMSize(r)
			k, ok := bySize[strings.ToLower(size)]
			if !ok {
				out = append(out, Finding{Resource: r.ID, Error: true, Message: fmt.Sprintf("%s: %s isn't offered in %s", r.Name, size, reg)})
				continue
			}
			if why := k.Restricted(); why != "" {
				out = append(out, Finding{Resource: r.ID, Error: true, Message: fmt.Sprintf("%s: %s is %s (%s)", r.Name, size, why, reg)})
				continue
			}
			if z := r.Properties.AvailabilityZone; z != "" && !contains(k.Zones(), z) {
				out = append(out, Finding{Resource: r.ID, Error: true, Message: fmt.Sprintf("%s: %s isn't available in zone %s of %s (zones: %s)",
					r.Name, size, z, reg, orNone(k.Zones()))})
			}
			count := int64(1)
			if r.Type == ir.TypeScaleSet {
				count = int64(r.Properties.Instances)
			}
			var cpus int64
			fmt.Sscan(k.Capability("vCPUs"), &cpus)
			if count == 0 || cpus == 0 {
				continue
			}
			if r.Type == ir.TypeScaleSet && r.Properties.Spot {
				add("lowPriorityCores", cpus*count, r.Name)
				continue
			}
			add(k.Family, cpus*count, r.Name)
			add("cores", cpus*count, r.Name)
		}
		if len(needs) == 0 {
			continue
		}
		usages, err := s.regionUsages(ctx, conn, tok, sub, reg)
		if err != nil {
			return nil, err
		}
		keys := make([]string, 0, len(needs))
		for k := range needs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			n := needs[key]
			for _, u := range usages {
				if !strings.EqualFold(u.Name.Value, key) {
					continue
				}
				if free := u.Limit - u.Current; n.vcpus > free {
					out = append(out, Finding{Resource: firstID(d, n.resource[0]), Quota: true, Message: fmt.Sprintf(
						"%s need %d vCPUs of %s quota in %s; %d of %d are free. VMs already deployed from this diagram count as in use, "+
							"so an update may still fit. Otherwise request more quota (Azure portal › Quotas).",
						strings.Join(n.resource, ", "), n.vcpus, quotaLabel(u), reg, max(free, 0), u.Limit)})
				}
			}
		}
	}
	return out, nil
}

func (s *Service) regionSKUs(ctx context.Context, conn, tok, sub, region string) ([]SKU, error) {
	key := cacheKey(conn + "|" + strings.ToLower(sub) + "|skus|" + region)
	if hit, ok := s.load(key); ok && s.clock().Sub(hit.Fetched) < s.ttl() {
		return hit.SKUs, nil
	}
	skus, err := s.ARM.skus(ctx, tok, sub, region)
	if err != nil {
		return nil, err
	}
	s.store(key, entry{Fetched: s.clock(), SKUs: skus})
	return skus, nil
}

// usageTTL: quota use changes as VMs come and go, so it's only reused briefly
// (enough that Review doesn't ask Azure on every edit).
const usageTTL = 10 * time.Minute

func (s *Service) regionUsages(ctx context.Context, conn, tok, sub, region string) ([]Usage, error) {
	key := cacheKey(conn + "|" + strings.ToLower(sub) + "|usages|" + region)
	if hit, ok := s.load(key); ok && s.clock().Sub(hit.Fetched) < usageTTL {
		return hit.Usages, nil
	}
	u, err := s.ARM.usages(ctx, tok, sub, region)
	if err != nil {
		return nil, err
	}
	s.store(key, entry{Fetched: s.clock(), Usages: u})
	return u, nil
}

func quotaLabel(u Usage) string {
	if u.Name.Label != "" {
		return "“" + u.Name.Label + "”"
	}
	return u.Name.Value
}

func firstID(d *ir.Diagram, name string) string {
	for _, r := range d.Resources {
		if r.Name == name {
			return r.ID
		}
	}
	return ""
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func orNone(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}
