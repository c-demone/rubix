// Package demo provides a sign-in-free connection for demo mode. It exists so
// the whole app can be shown without a cloud account. It is registered only
// when rubixd runs with --demo, and it carries no credentials of any kind.
package demo

import (
	"context"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Pinned identity that demo diagrams target.
const (
	Tenant = "demo-tenant"
	Scope  = "demo-subscription"
)

// Method is the demo auth method.
type Method struct{}

func (Method) Info() auth.MethodInfo {
	return auth.MethodInfo{Provider: ir.ProviderAzure, Name: "demo", Label: "Demo (no cloud account)",
		Description: "Simulated deployments. Nothing is created anywhere.", Strength: auth.StrengthNoSecret}
}
func (Method) Login(context.Context, auth.Env) error { return nil }
func (Method) Open(context.Context, auth.Env) (*auth.Session, error) {
	return &auth.Session{
		Identity: auth.Identity{Principal: "demo@rubix.local", Tenant: Tenant, Scope: Scope},
		Inputs:   map[string]string{"admin_ssh_public_key": SSHPublicKey},
	}, nil
}

// SSHPublicKey is a throwaway public key for simulated deploys. Its private
// half is not kept anywhere: demo runs create nothing, so nothing can use it.
const SSHPublicKey = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCX2bLRYPxka8KaqIq5bq/jcZX+pfN3IzMcuNCxaCGnpLrp6LxYOBvBkVnjg4hnWmUb0CxFvVK55c25z+L+5eBdgRVJMQF2vQHE4Wq2Vl1/l1Ays5EYQV5a7xmJM51izfA+day1wTDRJhJdLJiPGjwrOJaAAvH+8fsL0uwvkSYVtTiqISXWlpyfjHFQVT6ZXfByrwMCoQ/wv6yjFS1JOC0iZXhrTBudvpKr0tEjZclq9vKFgUAHEb/qreURiza6f5ypQ7n+CjOaymqFa0g1xFyAiNkymvMBkI4q4vLlvJFw0ji5SRzLGiqeF+N+6WuKzztvHFtosgilaERBCza9gHyj rubix-demo"

// Check always succeeds: the demo identity is fixed.
func (Method) Check(context.Context, auth.Env) (auth.Identity, error) {
	return auth.Identity{Principal: "demo@rubix.local", Tenant: Tenant, Scope: Scope}, nil
}

// EnsureConnection returns the demo connection, creating it on first use.
func EnsureConnection(m *auth.Manager) (auth.Connection, error) {
	cs, err := m.List()
	if err != nil {
		return auth.Connection{}, err
	}
	for _, c := range cs {
		if c.Method == "demo" {
			return c, nil
		}
	}
	return m.Create(auth.NewConnection{Name: "Demo (simulated)", Provider: ir.ProviderAzure, Method: "demo", Tenant: Tenant, Scope: Scope})
}
