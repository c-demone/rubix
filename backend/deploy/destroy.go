package deploy

import (
	"sort"
	"strings"
)

// DestroyItem is one resource a destroy would remove.
type DestroyItem struct {
	Addr   string `json:"addr"`
	Type   string `json:"type"`              // Terraform resource type, such as azurerm_storage_account
	NodeID string `json:"node_id,omitempty"` // the diagram box it belongs to
	// Data: it holds data that's gone with it (disks, storage, shares,
	// Lustre, key vaults and their secrets, databases).
	Data bool `json:"data,omitempty"`
	// Replace: a deploy deletes it and creates it again (a change Azure
	// can't make in place). Never set for Destroy.
	Replace bool `json:"replace,omitempty"`
}

// dataTypes are the Terraform types whose deletion loses data.
var dataTypes = map[string]bool{
	"azurerm_managed_disk":               true,
	"azurerm_storage_account":            true,
	"azurerm_storage_share":              true,
	"azurerm_storage_container":          true,
	"azurerm_managed_lustre_file_system": true,
	"azurerm_key_vault":                  true,
	"azurerm_key_vault_secret":           true,
	"azurerm_key_vault_key":              true,
	"azurerm_postgresql_flexible_server": true,
	"azurerm_netapp_volume":              true,
	"aws_s3_bucket":                      true,
	"aws_ebs_volume":                     true,
	"aws_db_instance":                    true,
	"google_storage_bucket":              true,
	"google_compute_disk":                true,
	"google_sql_database_instance":       true,
}

// DestroyList describes the addresses a destroy plan removes: resources that
// hold data first, then by type and address.
func DestroyList(addrs []string, index map[string]string) []DestroyItem {
	out := make([]DestroyItem, 0, len(addrs))
	for _, a := range addrs {
		t := resourceType(a)
		out = append(out, DestroyItem{Addr: a, Type: t, NodeID: index[a], Data: dataTypes[t]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Data != out[j].Data {
			return out[i].Data
		}
		if out[i].Type != out[j].Type {
			return out[i].Type < out[j].Type
		}
		return out[i].Addr < out[j].Addr
	})
	return out
}

// resourceType is the type part of a Terraform address
// (azurerm_storage_account.st, module.x.aws_s3_bucket.b, data. skipped).
func resourceType(addr string) string {
	parts := strings.Split(addr, ".")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "module" || parts[i] == "data" {
			i++
			continue
		}
		return strings.SplitN(parts[i], "[", 2)[0]
	}
	return ""
}

// diffAddrs: addresses in got but not want, and in want but not got.
func diffAddrs(want, got []string) (added, gone []string) {
	w, g := map[string]bool{}, map[string]bool{}
	for _, a := range want {
		w[a] = true
	}
	for _, a := range got {
		g[a] = true
		if !w[a] {
			added = append(added, a)
		}
	}
	for _, a := range want {
		if !g[a] {
			gone = append(gone, a)
		}
	}
	return added, gone
}
