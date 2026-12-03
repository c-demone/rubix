terraform {
  required_version = ">= 1.5.0"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.100"
    }
  }
}

provider "azurerm" {
  features {}
}

# Existing networks in subscription 11111111-2222-3333-4444-555555555555.
provider "azurerm" {
  alias                      = "sub_11111111"
  subscription_id            = "11111111-2222-3333-4444-555555555555"
  skip_provider_registration = true
  features {}
}

# Existing networks in subscription aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee.
provider "azurerm" {
  alias                      = "sub_aaaaaaaa"
  subscription_id            = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
  skip_provider_registration = true
  features {}
}
