# Getting a demo running

## One-time setup (macOS)

```sh
brew install go node terraform azure-cli jq
git checkout master && git pull --ff-only
make backend                      # builds bin/rubixd
cd frontend && npm ci
```

You need an Azure subscription where you can create resource groups, and your
tenant id and subscription id (`az account show`).

## 1. See the app (UI with a scripted deploy)

```sh
cd frontend
npm run app          # builds the UI, bundles Electron, opens the app
# or, with hot reload:
npm run app:dev
```

The splash screen shows while Electron starts the Go backend and waits for
`RUBIX_READY`. The canvas and deploy dock you see are driven by a sample diagram
and a scripted run. They are not connected to the backend yet.

## 2. Do a real deploy through the real backend

```sh
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh plan
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh apply
TENANT=<tenant id> SUB=<subscription id> scripts/demo.sh destroy
```

This signs you in through the browser, compiles `docs/examples/rg-only.ir.json`
(a resource group, VNet and subnet, all free), runs Terraform and prints the event stream
the dock will show. Expect to find bugs on the first run; send me the output.

## Deploying a template from the app

Plan, Deploy and Destroy in the top bar run against the connection chosen next to them.
Templates with Linux VMs (HPC cluster, web tier) use the SSH public key set on the
connection (**Connections** page, **SSH key** on the card). Rubix fills it from
`~/.ssh/id_ed25519.pub` (then `id_ecdsa.pub`, then `id_rsa.pub`) when a connection is
added; only `.pub` files are read. The key reaches Terraform as
`TF_VAR_admin_ssh_public_key`. With no key set, the run stops at the compile step and
says where to add one.

The **Demo** connection needs no key: it supplies a throwaway public key, because demo
runs create nothing.

Costs are shown in the currency chosen in **Settings › Currency** (CAD by default).
Template estimates are USD list prices converted at a fixed rate until live pricing lands.

## Not wired yet

Connections and sign-in screens, diagram save/load, drag-from-sidebar, property
editing, and real cost numbers (the Costs page shows sample data).

## Demo mode (no Azure account, no Terraform)

Run the backend with `--demo` (or `RUBIX_DEMO=1`). It creates a "Demo (simulated)" connection pinned to
tenant `demo-tenant` / scope `demo-subscription` and replaces Terraform with a fake that reads the generated
`main.tf` and streams realistic plan/apply events. Nothing is created anywhere and no credentials are involved.
Set a diagram's target to that connection to use it. Make target: `make demo`.

## Offline Terraform checks

CI runs `terraform validate` and `terraform test` (with `mock_provider "azurerm"`) on every shipped template,
see `backend/templates/tftest`. To run it yourself:

    export TF_VAR_admin_ssh_public_key="$(cat ~/.ssh/id_ed25519.pub)"   # templates with Linux VMs need it
    out=$(mktemp -d); (cd backend && RUBIX_EMIT_DIR=$out go test ./templates -run TestEmit)
    for d in $out/*/; do cp -r backend/templates/tftest $d/tests; (cd $d && terraform init -backend=false && terraform test); done
