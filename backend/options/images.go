package options

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// RuleImage is the Review rule for image findings.
const RuleImage = "preflight.image"

// checkImages looks up each VM's and scale set's own image before a deploy:
// that it exists and can be seen, that it's in (or replicated to) the VM's
// region, and that a Marketplace plan's terms are accepted or will be. It's
// read-only, like the rest of preflight.
func (s *Service) checkImages(ctx context.Context, d *ir.Diagram, tok, sub string) []Finding {
	var out []Finding
	seen := map[string][]Finding{} // one lookup per image and region
	for _, r := range d.Resources {
		if (r.Type != ir.TypeVirtualMachine && r.Type != ir.TypeScaleSet) || (r.Properties.ImageID == "" && r.Properties.ImageURN == "") {
			continue
		}
		region := cleanRegion(r.Region)
		if region == "" {
			region = cleanRegion(d.Metadata.Region)
		}
		p := r.Properties
		key := p.ImageID + "|" + p.ImageURN + "|" + fmt.Sprint(p.ImagePlan, p.ImageAcceptTerms) + "|" + region
		found, done := seen[key]
		if !done {
			if p.ImageID != "" {
				found = s.checkImageID(ctx, tok, p.ImageID, region)
			} else {
				found = s.checkImageURN(ctx, tok, sub, p, region)
			}
			seen[key] = found
		}
		for _, f := range found {
			f.Resource, f.Message, f.Rule = r.ID, r.Name+": "+f.Message, RuleImage
			out = append(out, f)
		}
	}
	return out
}

func (s *Service) checkImageID(ctx context.Context, tok, id, region string) []Finding {
	ref, err := ir.ParseImageID(id)
	if err != nil {
		return nil // validation reports it
	}
	var res struct {
		Location   string `json:"location"`
		Properties struct {
			PublishingProfile struct {
				TargetRegions []struct {
					Name string `json:"name"`
				} `json:"targetRegions"`
			} `json:"publishingProfile"`
		} `json:"properties"`
	}
	api := "2023-07-03" // galleries
	if ref.Kind == ir.ImageManaged {
		api = "2024-03-01"
	}
	code, err := get(ctx, s.ARM, tok, strings.TrimSpace(id)+"?api-version="+api, &res)
	switch {
	case code == http.StatusNotFound || code == http.StatusForbidden:
		return []Finding{{Error: true, Message: "the image doesn't exist, or this connection can't read it (it needs Reader on the image or its gallery)"}}
	case err != nil:
		return []Finding{{Message: "couldn't check the image: " + err.Error()}}
	}
	switch ref.Kind {
	case ir.ImageManaged:
		if cleanRegion(res.Location) != region {
			return []Finding{{Error: true, Message: fmt.Sprintf("the managed image is in %s; a VM can only use one in its own region (%s). Copy it, or use a Compute Gallery", cleanRegion(res.Location), region)}}
		}
	case ir.ImageGalleryVersion:
		for _, t := range res.Properties.PublishingProfile.TargetRegions {
			// Galleries list display names ("Canada Central").
			if strings.ReplaceAll(cleanRegion(t.Name), " ", "") == region {
				return nil
			}
		}
		return []Finding{{Error: true, Message: fmt.Sprintf("image version %s isn't replicated to %s; add the region to its target regions in the gallery", ref.Version, region)}}
	case ir.ImageGallery:
		// The definition exists; Azure picks its latest version, which must be
		// replicated to the region and not excluded from latest.
		return []Finding{{Message: "uses the gallery image's latest version: check it's replicated to " + region + " (or name a version)"}}
	}
	return nil
}

func (s *Service) checkImageURN(ctx context.Context, tok, sub string, p ir.Properties, region string) []Finding {
	u, err := ir.ParseImageURN(p.ImageURN)
	if err != nil || sub == "" {
		return nil
	}
	path := fmt.Sprintf("/subscriptions/%s/providers/Microsoft.Compute/locations/%s/publishers/%s/artifacttypes/vmimage/offers/%s/skus/%s/versions?api-version=2024-03-01",
		sub, region, url.PathEscape(u.Publisher), url.PathEscape(u.Offer), url.PathEscape(u.SKU))
	var versions []struct {
		Name string `json:"name"`
	}
	code, err := get(ctx, s.ARM, tok, path, &versions)
	switch {
	case code == http.StatusNotFound || err == nil && len(versions) == 0:
		return []Finding{{Error: true, Message: fmt.Sprintf("Marketplace image %s isn't offered in %s", p.ImageURN, region)}}
	case err != nil:
		return []Finding{{Message: "couldn't check the Marketplace image: " + err.Error()}}
	}
	if !strings.EqualFold(u.Version, "latest") {
		ok := false
		for _, v := range versions {
			ok = ok || v.Name == u.Version
		}
		if !ok {
			return []Finding{{Error: true, Message: fmt.Sprintf("version %s of %s:%s:%s isn't offered in %s", u.Version, u.Publisher, u.Offer, u.SKU, region)}}
		}
	}
	if !p.ImagePlan {
		return nil
	}
	var terms struct {
		Properties struct {
			Accepted bool `json:"accepted"`
		} `json:"properties"`
	}
	path = fmt.Sprintf("/subscriptions/%s/providers/Microsoft.MarketplaceOrdering/offerTypes/virtualmachine/publishers/%s/offers/%s/plans/%s/agreements/current?api-version=2021-01-01",
		sub, url.PathEscape(u.Publisher), url.PathEscape(u.Offer), url.PathEscape(u.SKU))
	if _, err := get(ctx, s.ARM, tok, path, &terms); err != nil {
		return []Finding{{Message: "couldn't check the image's terms: " + err.Error()}}
	}
	switch {
	case terms.Properties.Accepted && p.ImageAcceptTerms:
		return []Finding{{Error: true, Message: "the image's terms are already accepted in this subscription, so creating the agreement again fails: turn off \"Accept the image's terms\""}}
	case !terms.Properties.Accepted && !p.ImageAcceptTerms:
		return []Finding{{Error: true, Message: fmt.Sprintf("the image's terms aren't accepted in this subscription: turn on \"Accept the image's terms\", or run az vm image terms accept --urn %s", p.ImageURN)}}
	}
	return nil
}
