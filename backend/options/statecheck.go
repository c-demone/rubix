package options

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Rule ids of the state and deployer checks (shown in Review and the log).
const (
	RuleStateStorage  = "preflight.state-storage"
	RuleStateVault    = "preflight.state-vault"
	RuleDeployerRole  = "preflight.deployer-role"
	RuleStateNotFound = "preflight.state-not-found"
)

// get GETs one ARM path into out. Like list, it never sends the token to
// another host.
func get(ctx context.Context, a *ARM, token, path string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.BaseURL+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.HTTP.Do(req)
	if err != nil {
		return 0, fmt.Errorf("asking Azure: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("Azure answered %s", resp.Status)
	}
	return resp.StatusCode, json.Unmarshal(body, out)
}

type armResource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// findResource finds a resource by type and name in the subscriptions the
// connection can see, the diagram's first.
func (s *Service) findResource(ctx context.Context, tok, first, typ, name string) (string, error) {
	subs := []string{first}
	type sub struct {
		ID string `json:"subscriptionId"`
	}
	if all, err := list[sub](ctx, s.ARM, tok, "/subscriptions?api-version=2022-12-01"); err == nil {
		for _, x := range all {
			if !strings.EqualFold(x.ID, first) {
				subs = append(subs, x.ID)
			}
		}
	}
	if len(subs) > 50 {
		subs = subs[:50]
	}
	filter := url.QueryEscape(fmt.Sprintf("resourceType eq '%s' and name eq '%s'", typ, name))
	for _, id := range subs {
		if id == "" {
			continue
		}
		found, err := list[armResource](ctx, s.ARM, tok, "/subscriptions/"+id+"/resources?api-version=2021-04-01&$filter="+filter)
		if err != nil {
			continue
		}
		for _, r := range found {
			if strings.EqualFold(r.Name, name) {
				return r.ID, nil
			}
		}
	}
	return "", nil
}

// CheckState checks where a diagram's shared state lives: the storage
// account takes Entra ID only, keeps versions and soft-deleted blobs, and
// isn't open to anonymous reads; the vault has purge protection and RBAC.
// Findings with Error set stop a production Deploy. It reads only, and
// needs Reader on the account and vault (a finding says so when they can't
// be seen).
func (s *Service) CheckState(ctx context.Context, d *ir.Diagram, conn string) ([]Finding, error) {
	loc := d.Metadata.State
	if loc == nil {
		return nil, nil
	}
	if s.Auth == nil || s.ARM == nil {
		return nil, nil
	}
	c, tok, err := s.token(ctx, conn)
	if err != nil {
		return nil, err
	}
	sub := subscriptionFor(d, c)
	var out []Finding
	add := func(rule string, blocking bool, msg, hint string) {
		out = append(out, Finding{Rule: rule, Error: blocking, Message: msg, Hint: hint})
	}

	id, err := s.findResource(ctx, tok, sub, "Microsoft.Storage/storageAccounts", loc.Account)
	if err != nil {
		return nil, err
	}
	if id == "" {
		add(RuleStateNotFound, false, fmt.Sprintf("Rubix can't see the state storage account %s from this connection, so it can't check how it's set up", loc.Account),
			"Give the connection Reader on the account (or its resource group), or check the name in Settings › State.")
	} else {
		var acct struct {
			Properties struct {
				AllowSharedKeyAccess  *bool  `json:"allowSharedKeyAccess"`
				AllowBlobPublicAccess *bool  `json:"allowBlobPublicAccess"`
				PublicNetworkAccess   string `json:"publicNetworkAccess"`
				NetworkAcls           struct {
					DefaultAction string `json:"defaultAction"`
				} `json:"networkAcls"`
			} `json:"properties"`
		}
		if _, err := get(ctx, s.ARM, tok, id+"?api-version=2023-05-01", &acct); err != nil {
			return nil, err
		}
		p := acct.Properties
		if p.AllowSharedKeyAccess == nil || *p.AllowSharedKeyAccess {
			add(RuleStateStorage, true, loc.Account+" accepts storage account keys, so anyone with a key can bypass the Entra ID roles that guard state",
				"Turn shared key access off on the account (Configuration › Allow storage account key access).")
		}
		if p.AllowBlobPublicAccess != nil && *p.AllowBlobPublicAccess {
			add(RuleStateStorage, true, loc.Account+" allows anonymous blob access", "Turn anonymous blob access off.")
		}
		if !strings.EqualFold(p.PublicNetworkAccess, "Disabled") && !strings.EqualFold(p.NetworkAcls.DefaultAction, "Deny") {
			add(RuleStateStorage, false, loc.Account+" is reachable from any network; Entra ID roles still guard it",
				"Once you know where deploys run from, allow only those networks or use a private endpoint.")
		}
		var blob struct {
			Properties struct {
				IsVersioningEnabled   bool `json:"isVersioningEnabled"`
				DeleteRetentionPolicy struct {
					Enabled bool `json:"enabled"`
				} `json:"deleteRetentionPolicy"`
			} `json:"properties"`
		}
		if _, err := get(ctx, s.ARM, tok, id+"/blobServices/default?api-version=2023-05-01", &blob); err == nil {
			if !blob.Properties.IsVersioningEnabled {
				add(RuleStateStorage, true, loc.Account+" doesn't keep blob versions, so a bad state write can't be undone", "Turn on blob versioning.")
			}
			if !blob.Properties.DeleteRetentionPolicy.Enabled {
				add(RuleStateStorage, true, loc.Account+" has no soft delete for blobs, so a deleted state is gone", "Turn on soft delete for blobs (30 days is a good start).")
			}
		}
	}

	vault := vaultName(loc.Key)
	vid, err := s.findResource(ctx, tok, sub, "Microsoft.KeyVault/vaults", vault)
	if err != nil {
		return nil, err
	}
	if vid == "" {
		add(RuleStateNotFound, false, fmt.Sprintf("Rubix can't see the key vault %s from this connection, so it can't check how it's set up", vault),
			"Give the connection Reader on the vault, or check the key in Settings › State.")
	} else {
		var kv struct {
			Properties struct {
				EnablePurgeProtection   *bool `json:"enablePurgeProtection"`
				EnableRbacAuthorization *bool `json:"enableRbacAuthorization"`
			} `json:"properties"`
		}
		if _, err := get(ctx, s.ARM, tok, vid+"?api-version=2023-07-01", &kv); err != nil {
			return nil, err
		}
		if kv.Properties.EnablePurgeProtection == nil || !*kv.Properties.EnablePurgeProtection {
			add(RuleStateVault, true, vault+" has no purge protection: deleting the state key for good would make every state it protects unreadable",
				"Turn on purge protection (it can't be turned off again).")
		}
		if kv.Properties.EnableRbacAuthorization == nil || !*kv.Properties.EnableRbacAuthorization {
			add(RuleStateVault, false, vault+" uses access policies, not Azure RBAC, so the per-key Crypto User grants in the docs don't apply",
				"Switch the vault to Azure role-based access control.")
		}
	}
	return out, nil
}

// vaultName is the vault's name in a key ID.
func vaultName(key string) string {
	h := strings.TrimPrefix(key, "https://")
	if i := strings.Index(h, "."); i > 0 {
		return h[:i]
	}
	return h
}

// CheckDeployerRole says which role the connection deploys with, when the
// diagram has storage accounts: with Owner or Contributor the azurerm
// provider reads their keys into state (encrypted, but there). A warning
// only; nothing stops.
func (s *Service) CheckDeployerRole(ctx context.Context, d *ir.Diagram, conn string) ([]Finding, error) {
	storage := false
	for _, r := range d.Resources {
		storage = storage || r.Type == ir.TypeObjectStorage
	}
	if !storage || s.Auth == nil || s.ARM == nil {
		return nil, nil
	}
	c, tok, err := s.token(ctx, conn)
	if err != nil {
		return nil, err
	}
	oid := tokenClaim(tok, "oid")
	sub := subscriptionFor(d, c)
	if oid == "" || sub == "" {
		return nil, nil
	}
	type assignment struct {
		Properties struct {
			RoleDefinitionID string `json:"roleDefinitionId"`
		} `json:"properties"`
	}
	as, err := list[assignment](ctx, s.ARM, tok, "/subscriptions/"+sub+"/providers/Microsoft.Authorization/roleAssignments?api-version=2022-04-01&$filter="+url.QueryEscape("assignedTo('"+oid+"')"))
	if err != nil {
		return nil, nil // can't read assignments: say nothing rather than guess
	}
	var names []string
	for _, a := range as {
		var def struct {
			Properties struct {
				RoleName string `json:"roleName"`
			} `json:"properties"`
		}
		if _, err := get(ctx, s.ARM, tok, a.Properties.RoleDefinitionID+"?api-version=2022-04-01", &def); err == nil && def.Properties.RoleName != "" {
			names = append(names, def.Properties.RoleName)
		}
	}
	broad := ""
	for _, n := range names {
		if n == "Rubix Deployer" {
			return nil, nil
		}
		if n == "Owner" || n == "Contributor" {
			broad = n
		}
	}
	if broad == "" {
		return nil, nil
	}
	return []Finding{{Rule: RuleDeployerRole,
		Message: "This connection deploys as " + broad + ", so the azurerm provider reads this diagram's storage account keys into its state (encrypted, but there)",
		Hint:    "Deploy with the Rubix deployer role instead: it can't list storage keys, so they stay out of state. See Where state lives › Keeping secrets out of state."}}, nil
}

// tokenClaim reads a claim from a JWT without checking it: only used to
// learn which principal the token is for, never to trust it.
func tokenClaim(tok, claim string) string {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return ""
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return ""
	}
	v, _ := m[claim].(string)
	return v
}
