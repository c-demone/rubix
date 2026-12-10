package options

// Built-in lists for when Azure can't be asked: demo mode, no connection and
// no price list, or a connection whose method can't look things up.

// builtInSizes are common sizes, general purpose to HPC and GPU.
func builtInSizes(prices map[string]float64) []Option {
	sizes := []Option{
		{Value: "Standard_B1ls", VCPUs: 1, MemoryGB: 0.5}, {Value: "Standard_B1s", VCPUs: 1, MemoryGB: 1},
		{Value: "Standard_B2s", VCPUs: 2, MemoryGB: 4}, {Value: "Standard_B4ms", VCPUs: 4, MemoryGB: 16},
		{Value: "Standard_B8ms", VCPUs: 8, MemoryGB: 32},
		{Value: "Standard_D2s_v5", VCPUs: 2, MemoryGB: 8}, {Value: "Standard_D4s_v5", VCPUs: 4, MemoryGB: 16},
		{Value: "Standard_D8s_v5", VCPUs: 8, MemoryGB: 32}, {Value: "Standard_D16s_v5", VCPUs: 16, MemoryGB: 64},
		{Value: "Standard_D32s_v5", VCPUs: 32, MemoryGB: 128},
		{Value: "Standard_E8s_v5", VCPUs: 8, MemoryGB: 64}, {Value: "Standard_E16s_v5", VCPUs: 16, MemoryGB: 128},
		{Value: "Standard_F8s_v2", VCPUs: 8, MemoryGB: 16}, {Value: "Standard_F16s_v2", VCPUs: 16, MemoryGB: 32},
		{Value: "Standard_HB120rs_v3", VCPUs: 120, MemoryGB: 448}, {Value: "Standard_HB176rs_v4", VCPUs: 176, MemoryGB: 768},
		{Value: "Standard_HC44rs", VCPUs: 44, MemoryGB: 352}, {Value: "Standard_HX176rs", VCPUs: 176, MemoryGB: 1408},
		{Value: "Standard_NC24ads_A100_v4", VCPUs: 24, MemoryGB: 220, GPUs: 1},
		{Value: "Standard_ND96asr_v4", VCPUs: 96, MemoryGB: 900, GPUs: 8},
	}
	for i := range sizes {
		sizes[i].Hourly = prices[sizes[i].Value]
		sizes[i].NoSpot = noSpot(sizes[i].Value, "")
		sizes[i].Label = sizeLabel(sizes[i])
	}
	return sizes
}

// builtInDisks are the managed disk types Rubix deploys.
func builtInDisks() []Option {
	return []Option{
		{Value: "Premium_LRS", Label: "Premium SSD (LRS)"},
		{Value: "StandardSSD_LRS", Label: "Standard SSD (LRS)"},
		{Value: "Standard_LRS", Label: "Standard HDD (LRS)"},
		{Value: "Premium_ZRS", Label: "Premium SSD (ZRS)"},
		{Value: "StandardSSD_ZRS", Label: "Standard SSD (ZRS)"},
	}
}

// builtInRegions are Azure's public regions (no sovereign clouds).
func builtInRegions() []Option {
	pairs := []string{
		"australiaeast", "Australia East", "brazilsouth", "Brazil South", "canadacentral", "Canada Central",
		"canadaeast", "Canada East", "centralindia", "Central India", "centralus", "Central US",
		"eastasia", "East Asia", "eastus", "East US", "eastus2", "East US 2", "francecentral", "France Central",
		"germanywestcentral", "Germany West Central", "italynorth", "Italy North", "japaneast", "Japan East",
		"koreacentral", "Korea Central", "mexicocentral", "Mexico Central", "northcentralus", "North Central US",
		"northeurope", "North Europe", "norwayeast", "Norway East", "polandcentral", "Poland Central",
		"southafricanorth", "South Africa North", "southcentralus", "South Central US", "southeastasia", "Southeast Asia",
		"spaincentral", "Spain Central", "swedencentral", "Sweden Central", "switzerlandnorth", "Switzerland North",
		"uaenorth", "UAE North", "uksouth", "UK South", "ukwest", "UK West", "westeurope", "West Europe",
		"westus", "West US", "westus2", "West US 2", "westus3", "West US 3",
	}
	out := make([]Option, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Option{Value: pairs[i], Label: pairs[i+1] + " · " + pairs[i]})
	}
	return out
}
