# Changelog

All notable changes to Rubix are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow
[semver](https://semver.org).

## [Unreleased]

### Added
- Settings › Deploy: SSH public key, prefilled on first launch from `~/.ssh/id_ed25519.pub`
  (then `id_ecdsa.pub`, `id_rsa.pub`). New endpoint `GET /ssh/default-key`; only `.pub` files are read.
- Settings › Currency: CAD (default) or USD for every cost in the app.

### Changed
- Deploys pass the SSH key to Terraform as `TF_VAR_admin_ssh_public_key`, so the HPC and
  web-tier templates deploy for real. A missing key fails the compile step with a pointer to
  Settings; an invalid key is refused before the run starts.
- `compiler.Result` gains `Inputs`, the Terraform variables a deploy must supply.
- Templates carry `approx_monthly_usd` (a number) instead of the `approx_cost` string.
- `docs/demo.md` points at `master`.

## [0.1.0] - first tagged release

### Added
- Glass app shell: icon rail with the Rubix mark and a sliding highlight, top bar
  with tenant status and a light/dark toggle, glass panels over the existing palette.
- Costs page (sample data until the cost backend lands).
- Release workflow: tag `v*` to build installers for macOS, Windows and Linux.
- `rubixd --version`, set at build time.
- Auth with per-connection isolation and the OS keychain; Azure, AWS and GCP methods.
- Azure compiler (resource group, VNet, subnets, NSGs, load balancer, VMs, disks,
  storage accounts, file shares) with golden and reference tests.
- Deploy pipeline with Terraform progress events, secret redaction, cancel and SSE.
- Electron shell, React Flow canvas with Azure icons, deploy dock, templates,
  demo mode.

### Fixed
- CI: `terraform validate` job wrote an invalid one-line `providers.tf`.
- Compiler: `ssh_key` was wrapped in `file()`; key text is now inlined and anything
  else uses `var.admin_ssh_public_key`.
- Compiler: a resource group without its own region got `location = ""`; it now
  falls back to the diagram region like every other resource.
