# tflint configuration for the Terraform Rubix generates (CI tier 3).
# Run from the repo root: tflint --init, then tflint --chdir <dir> --config .tflint.hcl

config {
  # Generated code: report problems in the files themselves, not in modules.
  call_module_type = "none"
}

plugin "terraform" {
  enabled = true
  preset  = "recommended"
}

# Azure-specific rules: invalid VM sizes, SKUs, regions and names, checked
# against the azurerm provider's own schemas.
plugin "azurerm" {
  enabled = true
  version = "0.29.0"
  source  = "github.com/terraform-linters/tflint-ruleset-azurerm"
}
