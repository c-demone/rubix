package azure

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Where a diagram's Azure budget lives.
const (
	budgetNone         = ""
	budgetGroup        = "resource-group" // the diagram's only resource group
	budgetSubscription = "subscription"   // filtered to the diagram's resource groups
)

// budgetScope says where the Azure budget goes: none without an email to
// alert (Rubix still warns in the app), the resource group when the diagram
// has one, else the subscription filtered to the diagram's resource groups,
// so one budget covers everything the diagram deploys.
func (c *compiler) budgetScope() string {
	b := c.diagram.Metadata.Budget
	if b == nil || len(b.Emails) == 0 || b.Monthly <= 0 {
		return budgetNone
	}
	switch len(c.resourceGroups()) {
	case 0:
		return budgetNone
	case 1:
		return budgetGroup
	}
	return budgetSubscription
}

func (c *compiler) resourceGroups() []ir.Resource {
	var out []ir.Resource
	for _, r := range c.diagram.Resources {
		if r.Type == ir.TypeResourceGroup {
			out = append(out, r)
		}
	}
	return out
}

var budgetUnsafe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// budgetName is the Azure budget's name: rubix-<diagram>, letters, digits,
// - and _ only, at most 63 characters.
func (c *compiler) budgetName() string {
	n := "rubix-" + strings.Trim(budgetUnsafe.ReplaceAllString(c.diagram.Metadata.Name, "-"), "-")
	if len(n) > 63 {
		n = n[:63]
	}
	return n
}

// genBudget writes the diagram's Azure budget with email alerts at 80% and
// 100% of actual spend (and 100% forecast if asked). The start is the month
// it's first created; Azure won't change it afterwards, so later deploys
// leave it alone.
func (c *compiler) genBudget() string {
	scope := c.budgetScope()
	if scope == budgetNone {
		return ""
	}
	b := c.diagram.Metadata.Budget
	rgs := c.resourceGroups()
	emails := make([]string, len(b.Emails))
	for i, e := range b.Emails {
		emails[i] = strconv.Quote(e)
	}
	var w strings.Builder
	fmt.Fprintf(&w, "# Monthly budget for %s, in the subscription's billing currency (%s in Rubix).\n", c.diagram.Metadata.Name, b.Currency)
	if scope == budgetGroup {
		fmt.Fprintf(&w, "resource \"azurerm_consumption_budget_resource_group\" \"budget\" {\n  name              = %q\n  resource_group_id = azurerm_resource_group.%s.id\n", c.budgetName(), tfName(rgs[0].Name))
	} else {
		names := make([]string, len(rgs))
		for i, r := range rgs {
			names[i] = "azurerm_resource_group." + tfName(r.Name) + ".name"
		}
		fmt.Fprintf(&w, "resource \"azurerm_consumption_budget_subscription\" \"budget\" {\n  name            = %q\n  subscription_id = data.azurerm_subscription.current.id\n", c.budgetName())
		fmt.Fprintf(&w, "\n  filter {\n    dimension {\n      name   = \"ResourceGroupName\"\n      values = [%s]\n    }\n  }\n", strings.Join(names, ", "))
	}
	fmt.Fprintf(&w, "\n  amount     = %s\n  time_grain = \"Monthly\"\n\n  time_period {\n    start_date = formatdate(\"YYYY-MM-01'T'00:00:00Z\", timestamp())\n  }\n", strconv.FormatFloat(b.Monthly, 'f', -1, 64))
	alert := func(threshold int, kind string) {
		fmt.Fprintf(&w, "\n  notification {\n    enabled        = true\n    threshold      = %d\n    threshold_type = %q\n    operator       = \"GreaterThanOrEqualTo\"\n    contact_emails = [%s]\n  }\n", threshold, kind, strings.Join(emails, ", "))
	}
	alert(80, "Actual")
	alert(100, "Actual")
	if b.Forecast {
		alert(100, "Forecasted")
	}
	w.WriteString("\n  # The start is fixed once the budget exists.\n  lifecycle {\n    ignore_changes = [time_period]\n  }\n}\n\n")
	return w.String()
}
