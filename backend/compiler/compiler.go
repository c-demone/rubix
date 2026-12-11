// Package compiler turns a validated IR diagram into Terraform files.
// Each cloud provides its own implementation behind this interface, so adding
// AWS or GCP means adding a package and one line in New.
package compiler

import (
	"fmt"

	"github.com/c-demone/rubix/backend/ir"
)

// Result is the output of a compile.
type Result struct {
	// Files maps a file name (main.tf, providers.tf, ...) to its contents.
	Files map[string]string
	// Index maps a Terraform address (azurerm_virtual_machine.vm_login) to the
	// IR resource id that produced it. The UI uses it to light up the right
	// box while a deploy runs.
	Index map[string]string
	// Inputs lists Terraform variables the config declares without a default.
	// The deploy pipeline must supply each one as TF_VAR_<name>.
	Inputs []string
}

// InputSSHPublicKey is the variable a compiler declares when a Linux VM has no
// key text of its own. Rubix fills it from the SSH key in Settings.
const InputSSHPublicKey = "admin_ssh_public_key"

// Compiler is implemented once per cloud.
type Compiler interface {
	Compile(d *ir.Diagram) (*Result, error)
}

// Protection says how a production diagram's protections are written for
// one run. The zero value writes them all: delete locks on resource groups
// and prevent_destroy on what holds data.
type Protection struct {
	// NoPreventDestroy leaves prevent_destroy out everywhere, so a plan can
	// show what a change would delete instead of failing on it. rubixd then
	// refuses those deletes itself unless they're reviewed and released.
	NoPreventDestroy bool
	// NoLocks leaves the delete locks out (inside a change window).
	NoLocks bool
	// Release lists data-holding addresses written without prevent_destroy,
	// so a change window can delete them; everything else keeps it.
	Release map[string]bool
}

// ProtectedCompiler is implemented by compilers that write production
// protections and can leave some out for one run.
type ProtectedCompiler interface {
	CompileProtected(d *ir.Diagram, p Protection) (*Result, error)
}

// CompileWith compiles with p when the compiler supports it, else as usual.
func CompileWith(c Compiler, d *ir.Diagram, p Protection) (*Result, error) {
	if pc, ok := c.(ProtectedCompiler); ok {
		return pc.CompileProtected(d, p)
	}
	return c.Compile(d)
}

// Checker is implemented by compilers that can find problems ir.Check cannot
// see, because they depend on what the generated code references (for
// example dependency loops). POST /validate adds these issues to ir.Check's.
type Checker interface {
	Check(d *ir.Diagram) []ir.Issue
}

// Issues returns ir.Check's issues plus the provider compiler's own, if it
// has any. Provider-specific checks only run on an otherwise valid diagram,
// so a half-built diagram is not reported twice.
func Issues(d *ir.Diagram) []ir.Issue {
	issues := ir.Check(d)
	if len(issues) > 0 {
		return issues
	}
	if c, err := New(d.Metadata.Provider); err == nil {
		if ck, ok := c.(Checker); ok {
			issues = append(issues, ck.Check(d)...)
		}
	}
	return issues
}

// Factory builds a Compiler.
type Factory func() Compiler

var registry = map[ir.Provider]Factory{}

// Register makes a provider's compiler available. Called from each provider
// package's init or from main.
func Register(p ir.Provider, f Factory) { registry[p] = f }

// New returns the compiler for a provider.
func New(p ir.Provider) (Compiler, error) {
	if f, ok := registry[p]; ok {
		return f(), nil
	}
	switch p {
	case ir.ProviderAWS, ir.ProviderGCP:
		return nil, fmt.Errorf("the %s compiler is not implemented yet", p)
	}
	return nil, fmt.Errorf("unsupported provider %q", p)
}
