// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R7", [Engine, lock files and state on this computer],
  materials: [The browser sign-in connection on your subscription; `network-starter` and real-test 01 (free resources only); the v0.7.0 build and Terraform 1.11 for the upgrade checks; Homebrew. About ninety minutes. Session 0: nothing that costs money.],
  lab([With `tofu` not on the Mac, open Rubix from the Finder and press Plan.],
    see: [A notice over the canvas and a refused Plan, both saying what to install; Settings › Engine shows it.]),
  lab([Install OpenTofu, press *Check again*, and Plan `network-starter`.],
    cmd: ```sh
brew install opentofu
tofu version      # 1.11 or later
```,
    see: [A ✓ with the version and path; the run folder has the shipped lock file; init installs exactly azurerm 4.81.0.],
    record: [The OpenTofu version and path Rubix shows.]),
  lab([Deploy `network-starter` and check it against Azure; then Destroy.],
    cmd: ```sh
az resource list -g rg-starter -o table
az group exists -n rg-starter     # after Destroy: false
```,
    see: [Exactly the diagram's resources; then `false`.]),
  lab([Upgrade check: with the v0.7.0 build and Terraform, deploy real-test 01. Install the build under test and Plan it; then switch the engine to OpenTofu and Plan again.],
    see: [The first Plan says the state was encrypted; `terraform.tfstate` is gone from the run folder; both Plans show no changes; old `state-backups` files are now `.rbxstate`.]),
  lab([Read the state store from Terminal.],
    cmd: ```sh
rubixd state list
rubixd state pull <key> --decrypt | grep -c '"resources"'   # 1: it decrypts; nothing printed
grep -l "password\|primary_access_key" ~/Library/Application\ Support/Rubix/state/*.rbxstate   # nothing
```,
    see: [The keys listed; the decrypted state parses; no match in the stored files. Decrypted state holds secrets: read it on screen only, never paste it.],
    record: [Whether macOS asked for the keychain, and when.]),
  lab([Deploy 01, cancel mid-apply, then Deploy again. Point Terraform at an old or wrong binary and Plan. Destroy 01.],
    see: [No stuck lock on the second run; a clear message and a refused run for the bad binary; `az group exists` prints `false`.]),
)
