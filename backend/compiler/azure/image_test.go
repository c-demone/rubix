package azure

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

const galleryImage = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-img/providers/Microsoft.Compute/galleries/gal/images/hpc-node"

func resourceOf(d *ir.Diagram, id string) *ir.Resource {
	for i := range d.Resources {
		if d.Resources[i].ID == id {
			return &d.Resources[i]
		}
	}
	return nil
}

func TestImageByResourceID(t *testing.T) {
	d := fullDiagram()
	resourceOf(d, "vmss").Properties.ImageID = galleryImage + "/versions/1.2.0"
	if issues := ir.Check(d); len(issues) > 0 {
		t.Fatalf("issues: %v", issues)
	}
	main := compile(t, d).Files["main.tf"]
	vmss := main[strings.Index(main, `"vmss_compute"`):]
	vmss = vmss[:strings.Index(vmss, "\n}\n")]
	if !strings.Contains(vmss, `source_image_id = "`+galleryImage+`/versions/1.2.0"`) || strings.Contains(vmss, "source_image_reference") {
		t.Fatalf("scale set image:\n%s", vmss)
	}
}

func TestMarketplaceImageWithPlan(t *testing.T) {
	d := fullDiagram()
	for _, id := range []string{"vm", "vmss"} {
		p := &resourceOf(d, id).Properties
		p.ImageURN, p.ImagePlan, p.ImageAcceptTerms = "azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2:latest", true, true
	}
	if issues := ir.Check(d); len(issues) > 0 {
		t.Fatalf("issues: %v", issues)
	}
	main := compile(t, d).Files["main.tf"]
	for _, want := range []string{
		"publisher = \"azurecyclecloud\"\n    offer     = \"azure-cyclecloud\"\n    sku       = \"cyclecloud8-gen2\"\n    version   = \"latest\"",
		"plan {\n    name      = \"cyclecloud8-gen2\"\n    product   = \"azure-cyclecloud\"\n    publisher = \"azurecyclecloud\"",
		"depends_on = [azurerm_marketplace_agreement.terms_azurecyclecloud_azure_cyclecloud_cyclecloud8_gen2]",
	} {
		if strings.Count(main, want) != 2 {
			t.Errorf("want twice (VM and scale set): %q", want)
		}
	}
	// The terms are one subscription-wide resource, written once.
	if n := strings.Count(main, `resource "azurerm_marketplace_agreement"`); n != 1 {
		t.Errorf("%d agreements", n)
	}
}

func TestImageValidation(t *testing.T) {
	cases := map[string]ir.Properties{
		"not a managed image or Compute Gallery image ID": {ImageID: "/subscriptions/x/images/y"},
		"not both":                     {ImageID: galleryImage, ImageURN: "a:b:c:latest"},
		"expected publisher:offer:sku": {ImageURN: "a:b:c"},
		"set the image URN":            {ImagePlan: true},
		"only Marketplace images with a purchase plan": {ImageURN: "a:b:c:latest", ImageAcceptTerms: true},
	}
	for want, p := range cases {
		d := fullDiagram()
		vm := resourceOf(d, "vm")
		p.Size, p.OS, p.SSHKey = vm.Properties.Size, vm.Properties.OS, vm.Properties.SSHKey
		vm.Properties = p
		var msgs []string
		for _, is := range ir.Check(d) {
			msgs = append(msgs, is.Message)
		}
		if !strings.Contains(strings.Join(msgs, "|"), want) {
			t.Errorf("%+v: want %q in %v", p, want, msgs)
		}
	}
	for _, id := range []string{galleryImage, galleryImage + "/versions/2.0.1",
		"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Compute/images/golden"} {
		if _, err := ir.ParseImageID(id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestScaleSetEntraLogin(t *testing.T) {
	d := fullDiagram()
	p := &resourceOf(d, "vmss").Properties
	p.EntraLogin, p.IdentityType = true, ir.VMIdentitySystemAssigned
	main := compile(t, d).Files["main.tf"]
	vmss := main[strings.Index(main, `"vmss_compute"`):]
	vmss = vmss[:strings.Index(vmss, "\n}\n")]
	if !strings.Contains(vmss, "extension {\n    name                       = \"AADSSHLoginForLinux\"\n    publisher                  = \"Microsoft.Azure.ActiveDirectory\"") ||
		!strings.Contains(vmss, `"SystemAssigned`) {
		t.Fatalf("scale set:\n%s", vmss)
	}
}
