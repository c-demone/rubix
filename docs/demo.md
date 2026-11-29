# Getting a demo running

## One-time setup (macOS)

```sh
brew install go node terraform azure-cli jq
git fetch && git checkout feat/auth-deploy-dock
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

## Not wired yet

Connections and sign-in screens, diagram save/load, drag-from-sidebar, property
editing, cost numbers, and connecting the canvas to `/runs`.
