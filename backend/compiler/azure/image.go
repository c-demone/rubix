package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// imageHCL is the image part of a VM or scale set: source_image_id for a
// managed or gallery image, else source_image_reference (Rubix's image for
// properties.os, or a Marketplace URN) with its plan when it has one. extra
// is any resource to write beside it: the Marketplace terms agreement, once
// per image per diagram.
func (c *compiler) imageHCL(r ir.Resource) (body, extra string) {
	p := r.Properties
	if p.ImageID != "" {
		return fmt.Sprintf("\n  source_image_id = %q\n", strings.TrimSpace(p.ImageID)), ""
	}
	img, ok := osImageMap[p.OS]
	if !ok {
		img = osImageMap["ubuntu-22.04"]
	}
	var urn ir.ImageURN
	if p.ImageURN != "" {
		u, err := ir.ParseImageURN(p.ImageURN)
		if err == nil { // validation reports a bad URN
			urn = u
			img = azureImage{Publisher: u.Publisher, Offer: u.Offer, SKU: u.SKU, Version: u.Version}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `
  source_image_reference {
    publisher = %q
    offer     = %q
    sku       = %q
    version   = %q
  }
`, img.Publisher, img.Offer, img.SKU, img.Version)
	if !p.ImagePlan || urn.Publisher == "" {
		return b.String(), ""
	}
	// A plan's name is the image SKU and its product the offer.
	fmt.Fprintf(&b, `
  plan {
    name      = %q
    product   = %q
    publisher = %q
  }
`, urn.SKU, urn.Offer, urn.Publisher)
	if !p.ImageAcceptTerms {
		return b.String(), ""
	}
	agreement := tfName("terms-" + urn.Publisher + "-" + urn.Offer + "-" + urn.SKU)
	fmt.Fprintf(&b, "\n  depends_on = [azurerm_marketplace_agreement.%s]\n", agreement)
	if c.agreements == nil {
		c.agreements = map[string]bool{}
	}
	if c.agreements[agreement] {
		return b.String(), ""
	}
	c.agreements[agreement] = true
	return b.String(), fmt.Sprintf(`
# The publisher's terms for %s, accepted for the whole subscription. If
# they were accepted before (az vm image terms show), turn off "Accept the
# image's terms" or import this: Azure refuses to create it twice.
resource "azurerm_marketplace_agreement" %q {
  publisher = %q
  offer     = %q
  plan      = %q
}
`, p.ImageURN, agreement, urn.Publisher, urn.Offer, urn.SKU)
}
