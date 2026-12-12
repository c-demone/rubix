#!/usr/bin/env bash
# Regenerates backend/ir/azure_enums_gen.go: the values Azure and azurerm
# accept for Rubix's fixed pick lists. Clones (sparse, shallow) azurerm at
# the version Rubix pins and the go-azure-sdk release it uses, then runs
# backend/cmd/azure-enums. Run after bumping the azurerm version.
#
#   scripts/azure-enums.sh [azurerm version, e.g. 4.81.0]
set -euo pipefail
cd "$(dirname "$0")/.."
ver="${1:-$(sed -n 's/^const AzureEnumsFrom = "\(.*\)"/\1/p' backend/ir/azure_enums_gen.go)}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

git clone -q --depth 1 --branch "v$ver" --filter=blob:none --sparse \
  https://github.com/hashicorp/terraform-provider-azurerm.git "$tmp/azurerm"
git -C "$tmp/azurerm" sparse-checkout set internal/services
sdkver="$(sed -n 's#.*go-azure-sdk/resource-manager \(v[^ ]*\).*#\1#p' "$tmp/azurerm/go.mod")"

cd backend
dirs="$(go run ./cmd/azure-enums -azurerm "$tmp/azurerm" -list)"
git clone -q --depth 1 --branch "resource-manager/$sdkver" --filter=blob:none --sparse \
  https://github.com/hashicorp/go-azure-sdk.git "$tmp/sdk"
# shellcheck disable=SC2086
git -C "$tmp/sdk" sparse-checkout set $dirs
AZURERM_VERSION="$ver" go run ./cmd/azure-enums -azurerm "$tmp/azurerm" -sdk "$tmp/sdk" -out ir/azure_enums_gen.go
go test ./ir -run TestAzureEnums
