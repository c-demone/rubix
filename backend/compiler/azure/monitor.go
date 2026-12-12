package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	register(ir.TypeLogAnalytics, 30, nil, plain((*compiler).genLogAnalytics))
}

func (c *compiler) genLogAnalytics(r ir.Resource) string {
	p := r.Properties
	days := p.LogRetentionDays
	if days == 0 {
		days = 30
	}
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_log_analytics_workspace" %q {
  name                = %q
  location            = %q
  resource_group_name = %s
  sku                 = "PerGB2018"
  retention_in_days   = %d
`, tfName(r.Name), r.Name, c.resolveRegion(r), c.resolveResourceGroup(r), days)
	if p.LogDailyCapGB > 0 {
		fmt.Fprintf(&b, "  daily_quota_gb      = %g\n", p.LogDailyCapGB)
	}
	b.WriteString("\n  tags = local.common_tags\n}\n")
	return b.String()
}

// logWorkspace is the workspace that collects the diagram's logs, if any.
func (c *compiler) logWorkspace() *ir.Resource {
	for i, r := range c.diagram.Resources {
		if r.Type == ir.TypeLogAnalytics && r.Properties.LogCollect != "none" {
			return &c.diagram.Resources[i]
		}
	}
	return nil
}

// diagnostic is one diagnostic setting: what it's on and what it sends.
type diagnostic struct {
	addr    string   // Terraform name of the setting
	box     string   // diagram id it belongs to
	target  string   // HCL for the resource id it's on
	logs    []string // categories; "group:allLogs" for a category group
	metrics bool     // AllMetrics (or Transaction for storage services)
	storage bool     // a storage service: metric category Transaction
}

// diagnostics lists what sends its logs to the workspace: storage accounts'
// blob services (reads, writes and deletes), SMB/NFS shares' file services,
// key vaults (audit), firewalls, Bastion hosts and NSGs.
func (c *compiler) diagnostics() []diagnostic {
	var out []diagnostic
	storageLogs := []string{"StorageRead", "StorageWrite", "StorageDelete"}
	for _, r := range c.diagram.Resources {
		n := tfName(r.Name)
		switch r.Type {
		case ir.TypeObjectStorage:
			out = append(out, diagnostic{n + "_blob", r.ID, `"${azurerm_storage_account.` + n + `.id}/blobServices/default"`, storageLogs, true, true})
		case ir.TypeFileShare:
			out = append(out, diagnostic{n + "_files", r.ID, `"${azurerm_storage_account.` + n + `_sa.id}/fileServices/default"`, storageLogs, true, true})
		case ir.TypeKeyVault:
			out = append(out, diagnostic{n, r.ID, "azurerm_key_vault." + n + ".id", []string{"group:audit"}, true, false})
		case ir.TypeFirewall:
			out = append(out, diagnostic{n, r.ID, "azurerm_firewall." + n + ".id", []string{"group:allLogs"}, true, false})
		case ir.TypeBastion:
			out = append(out, diagnostic{n, r.ID, "azurerm_bastion_host." + n + ".id", []string{"BastionAuditLogs"}, true, false})
		case ir.TypeSecurityGroup:
			out = append(out, diagnostic{n, r.ID, "azurerm_network_security_group." + n + ".id", []string{"group:allLogs"}, false, false})
		}
	}
	return out
}

// genDiagnostics sends the diagram's logs to its workspace, one diagnostic
// setting per resource that has logs.
func (c *compiler) genDiagnostics() string {
	ws := c.logWorkspace()
	if ws == nil {
		return ""
	}
	var b strings.Builder
	for _, d := range c.diagnostics() {
		fmt.Fprintf(&b, `resource "azurerm_monitor_diagnostic_setting" %q {
  name                       = %q
  target_resource_id         = %s
  log_analytics_workspace_id = azurerm_log_analytics_workspace.%s.id
`, d.addr+"_diag", "to-"+ws.Name, d.target, tfName(ws.Name))
		for _, l := range d.logs {
			if g, ok := strings.CutPrefix(l, "group:"); ok {
				fmt.Fprintf(&b, "\n  enabled_log {\n    category_group = %q\n  }\n", g)
			} else {
				fmt.Fprintf(&b, "\n  enabled_log {\n    category = %q\n  }\n", l)
			}
		}
		if d.metrics {
			m := "AllMetrics"
			if d.storage {
				m = "Transaction"
			}
			fmt.Fprintf(&b, "\n  enabled_metric {\n    category = %q\n  }\n", m)
		}
		b.WriteString("}\n\n")
	}
	return b.String()
}
