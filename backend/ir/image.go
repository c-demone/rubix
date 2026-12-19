package ir

import (
	"fmt"
	"regexp"
	"strings"
)

// A VM or scale set boots from Rubix's built-in image for properties.os
// unless it names its own: image_id (a managed image or a Compute Gallery
// image by Azure resource ID) or image_urn (a Marketplace image). os still
// says whether it is Linux or Windows, which decides the VM's settings.

// ImageKind is what an image_id points at.
type ImageKind string

const (
	ImageManaged        ImageKind = "image"           // Microsoft.Compute/images
	ImageGallery        ImageKind = "gallery_image"   // a gallery image definition: its latest version
	ImageGalleryVersion ImageKind = "gallery_version" // one version of it
)

// ImageRef is a parsed image_id.
type ImageRef struct {
	Kind                               ImageKind
	Subscription, ResourceGroup        string
	Name, Gallery, Definition, Version string
}

var (
	reManagedImage = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f-]{36})/resourceGroups/([^/]+)/providers/Microsoft\.Compute/images/([^/]+)$`)
	reGalleryImage = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f-]{36})/resourceGroups/([^/]+)/providers/Microsoft\.Compute/galleries/([^/]+)/images/([^/]+)(?:/versions/([^/]+))?$`)
)

// ParseImageID reads a managed image or Compute Gallery image ID.
func ParseImageID(id string) (ImageRef, error) {
	id = strings.TrimSpace(id)
	if m := reManagedImage.FindStringSubmatch(id); m != nil {
		return ImageRef{Kind: ImageManaged, Subscription: m[1], ResourceGroup: m[2], Name: m[3]}, nil
	}
	if m := reGalleryImage.FindStringSubmatch(id); m != nil {
		ref := ImageRef{Kind: ImageGallery, Subscription: m[1], ResourceGroup: m[2], Gallery: m[3], Definition: m[4], Version: m[5]}
		if ref.Version != "" {
			ref.Kind = ImageGalleryVersion
		}
		return ref, nil
	}
	return ImageRef{}, fmt.Errorf("not a managed image or Compute Gallery image ID; expected " +
		"/subscriptions/<id>/resourceGroups/<group>/providers/Microsoft.Compute/images/<name> or " +
		".../galleries/<gallery>/images/<definition>[/versions/<version>]")
}

// ImageURN is a Marketplace image: publisher, offer, SKU and version, as
// `az vm image list` shows them.
type ImageURN struct{ Publisher, Offer, SKU, Version string }

var reURNPart = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ParseImageURN reads publisher:offer:sku:version (version may be latest).
func ParseImageURN(s string) (ImageURN, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 4 {
		return ImageURN{}, fmt.Errorf("expected publisher:offer:sku:version (version may be latest), as `az vm image list` shows")
	}
	for _, p := range parts {
		if !reURNPart.MatchString(p) {
			return ImageURN{}, fmt.Errorf("%q isn't a valid part of an image URN", p)
		}
	}
	return ImageURN{parts[0], parts[1], parts[2], parts[3]}, nil
}

// validateImage checks a VM's or scale set's own image settings.
func validateImage(p Properties, fail func(field, format string, args ...any)) {
	if p.ImageID != "" && p.ImageURN != "" {
		fail("image_id", "give an image resource ID or a Marketplace URN, not both")
	}
	if p.ImageID != "" {
		if _, err := ParseImageID(p.ImageID); err != nil {
			fail("image_id", "%s", err)
		}
	}
	if p.ImageURN != "" {
		if _, err := ParseImageURN(p.ImageURN); err != nil {
			fail("image_urn", "%s", err)
		}
	}
	if p.ImagePlan && p.ImageURN == "" {
		fail("image_plan", "a purchase plan is for a Marketplace image: set the image URN")
	}
	if p.ImageAcceptTerms && !p.ImagePlan {
		fail("image_accept_terms", "only Marketplace images with a purchase plan have terms to accept")
	}
}
