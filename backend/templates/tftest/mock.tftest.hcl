# Offline check: plans the generated config against a mocked azurerm provider.
# No Azure account, no network calls to Azure. Requires Terraform 1.7+.
mock_provider "azurerm" {}

run "plan_generated_config" {
  command = plan
}
