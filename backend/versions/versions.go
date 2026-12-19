// Package versions is the one place Rubix's engine and provider versions
// are set. The compiler writes required_providers from it, the engine check
// uses EngineMin, CI and the docs read it, and the lock files in locks/ pin
// the exact provider builds every run uses.
//
// To move to a new provider version: change it here, run `make lockfiles`
// (needs network, and tofu and terraform installed), `make golden`, then
// the upgrade procedure in the developer guide.
package versions

import (
	"embed"
	"io/fs"
	"strings"
)

// EngineMin is the oldest OpenTofu or Terraform Rubix runs: 1.11 brought
// ephemeral values and write-only arguments.
const EngineMin = "1.11.0"

// Provider is one provider a generated configuration may require.
type Provider struct {
	Name       string // local name: azurerm
	Source     string // hashicorp/azurerm
	Constraint string // ~> 4.81
	Why        string
}

// Providers lists every provider any diagram may need. azurerm is always
// required; the others only when a diagram uses what needs them.
var Providers = []Provider{
	{Name: "azurerm", Source: "hashicorp/azurerm", Constraint: "~> 4.81", Why: "every Azure resource"},
	{Name: "random", Source: "hashicorp/random", Constraint: "~> 3.6", Why: "generated Windows admin passwords"},
	{Name: "time", Source: "hashicorp/time", Constraint: "~> 0.11", Why: "waits for new role assignments to apply"},
	{Name: "azuread", Source: "hashicorp/azuread", Constraint: "~> 2.47", Why: "Lustre Blob integration's service principal"},
}

// Get returns a provider by local name.
func Get(name string) Provider {
	for _, p := range Providers {
		if p.Name == name {
			return p
		}
	}
	panic("versions: unknown provider " + name)
}

// Platforms are the builds each lock file holds hashes for.
var Platforms = []string{"darwin_arm64", "darwin_amd64", "linux_amd64", "linux_arm64", "windows_amd64"}

//go:embed locks
var locks embed.FS

// LockFile is the shipped .terraform.lock.hcl for an engine ("tofu" or
// "terraform"), or nil when none is shipped yet.
func LockFile(engine string) []byte {
	b, err := fs.ReadFile(locks, "locks/"+engine+".terraform.lock.hcl")
	if err != nil {
		return nil
	}
	return b
}

// RequiredProviders is the terraform block `make lockfiles` locks: every
// provider, so one lock file serves every diagram.
func RequiredProviders() string {
	var b strings.Builder
	b.WriteString("terraform {\n  required_version = \">= " + EngineMin + "\"\n\n  required_providers {\n")
	for _, p := range Providers {
		b.WriteString("    " + p.Name + " = {\n      source  = \"" + p.Source + "\"\n      version = \"" + p.Constraint + "\"\n    }\n")
	}
	b.WriteString("  }\n}\n")
	return b.String()
}
