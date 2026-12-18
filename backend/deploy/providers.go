package deploy

import (
	"os"
	"path/filepath"
	"regexp"
)

// ProviderMajor is the azurerm major version the compiler writes (~> 4.x).
const ProviderMajor = "4"

// lockedMajor is the major version of provider (e.g. "hashicorp/azurerm")
// in a working directory's .terraform.lock.hcl, or "" when there's none.
// OpenTofu and Terraform share the file but lock from their own registries
// (registry.opentofu.org, registry.terraform.io); a diagram that has run
// with both has an entry for each, and an older major in either counts.
func lockedMajor(dir, provider string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".terraform.lock.hcl"))
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`provider "registry\.(?:terraform\.io|opentofu\.org)/` + regexp.QuoteMeta(provider) + `" \{\s*version\s*=\s*"(\d+)\.`)
	found := ""
	for _, m := range re.FindAllSubmatch(b, -1) {
		if found = string(m[1]); found != ProviderMajor {
			return found
		}
	}
	return found
}
