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
func lockedMajor(dir, provider string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".terraform.lock.hcl"))
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`provider "registry\.terraform\.io/` + regexp.QuoteMeta(provider) + `" \{\s*version\s*=\s*"(\d+)\.`)
	if m := re.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}
