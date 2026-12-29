# Architecture

Rubix is a desktop app in two processes. **Electron** draws the editor. **rubixd**, a
single Go binary, does everything else: it checks diagrams, prices them, compiles them to
Terraform code and runs the deploys with OpenTofu (or Terraform). The two talk over HTTP on `127.0.0.1` only, and nothing
else on the machine can reach rubixd.

Everything runs on your computer except Azure, its price list, the model you pick for the
Assistant, and GitHub (for updates). This page explains each
component, how a diagram moves through them, and where to add
things. Paths are relative to the repository root.

## The big picture

![The Electron app, rubixd, and what they talk to](assets/diagrams/architecture-light.svg#only-light)
![The Electron app, rubixd, and what they talk to](assets/diagrams/architecture-dark.svg#only-dark)

The colours in the app follow the same split: Azure blue for the editor and Azure,
amber for the diagram (IR), cyan for Go, violet for Terraform and green for costs. See
[Design system](design-system.md).

## Components

### Electron: main process

`frontend/electron/main.ts`, `files.ts`, `menu.ts`

- Starts **rubixd** on launch with a random token (`RUBIX_TOKEN`) and port `0`, waits for
  `RUBIX_READY:<port>` on its output, and shows the splash screen until then. When the app
  quits, rubixd stops with it.
- Owns the windows and the native menu (File, Edit, View), and routes menu actions to the
  editor.
- Reads and writes files, and only where the user picked them: open, save, save as,
  recent files, user templates, and a recovery file for autosave in the app's data folder.
  The editor gets an opaque reference, never a path it can write to on its own.
- Opens links in the system browser; the app window never navigates away.

### Electron: preload bridge

`frontend/electron/preload.ts`

The only door between the editor and the machine. It exposes `window.rubix` with the
rubixd address and token, the file operations above and menu events. The editor runs with
`contextIsolation`, `sandbox` and no Node.js, so it can't touch the filesystem or start
processes.

### Editor (React)

`frontend/src/`

| Part | Where | What it does |
|---|---|---|
| Shell | `components/shell` | Nav rail, top bar, light/dark toggle, glass layout |
| Canvas | `components/canvas` | React Flow surface: resource boxes, containers (VNet, subnet), resource group badges and connections; the resource group view (`lib/groupView.ts`); right-click menu; drag to connect |
| Toolbox | `components/toolbox` | Resources by category, with search; drag onto the canvas |
| Inspector | `components/inspector` | Form for the selected box, generated from the schema rubixd serves; inline errors |
| Side panel | `components/shell/RightPanel.tsx` | The inspector, Review and the Assistant as tabs of one panel |
| Start screen | `components/templates`, `lib/toy.ts` | Templates, each drawn as a toy model or a map from its diagram |
| Dialogs | `components/shell/Modal.tsx` | The layer every dialog uses: Esc, Tab and focus |
| Assistant | `components/assistant`, `state/assistant.ts` | The chat, earlier chats, and proposals on the canvas |
| Review | `components/review` | Badge with counts, findings panel, Fix buttons, markers on boxes |
| Cost | `components/cost`, `pages/CostsPage.tsx` | Monthly estimate in the top bar, its breakdown, and the Costs page (estimate beside actual spend) |
| Deploy dock | `components/deploy` | Plan, Deploy, Destroy, steps and live logs |
| Connections | `pages/ConnectionsPage.tsx` | Add, sign in, test and remove connections |
| Deployments | `pages/DeploymentsPage.tsx` | Every run, with its log |
| State | `state/` | Zustand stores: `diagram` (with undo/redo), `review`, `cost`, `deploy`, `connections`, `schema`, `settings` |
| Client | `lib/api.ts`, `lib/events.ts` | Typed calls to rubixd and the deploy event stream |

The editor holds the diagram in memory as the **IR** (below). Every edit produces a new
IR; the editor never generates Terraform or decides what is valid itself. It asks rubixd.

### rubixd: the backend

`backend/`, one Go binary (`cmd/rubixd`). It listens on `127.0.0.1` only, checks the
Bearer token on every request, and allows browser origins only from the dev server.

| Package | Role |
|---|---|
| `ir` | The diagram format: resource types, properties, relationships, validation, and the schema the inspector forms are built from (`GET /schema`) |
| `graph` | Resource graph: what must exist before what, in a stable order (Kahn's algorithm); reports dependency loops |
| `netmodel` | Network model: works out from the diagram alone what Azure would do with traffic (NSGs, routes and route tables, virtual appliances and Azure Firewall, peering, NAT gateways, load balancers, public IPs) |
| `rules` | Rule engine: CEL rules in YAML packs, including Rubix's built-in rules; can ask the network model questions |
| `review` | Collects validation errors, network problems and rule findings into one report with hints and Fixes |
| `compiler/azure` | Turns the IR into Terraform for `azurerm`: one emitter per resource type, written in graph order |
| `pricing` | Monthly estimate from Azure's public retail price list, cached on disk for a week |
| `spend` | What a deployed diagram has cost, from Azure Cost Management (read-only), matched to its boxes |
| `templates` | The diagrams the start screen offers, with connectivity tests for each |
| `auth` | Connections: sign-in methods per cloud, secrets in the OS keychain, an isolated config folder per connection; short-lived lookup tokens for Resource Manager or Microsoft Graph |
| `options` | Inspector pick lists (VM sizes, disk types, regions) and preflight, from Resource Manager with the chosen connection |
| `directory` | Searches Microsoft Entra ID (Microsoft Graph, read-only) for the users, groups and apps a diagram grants roles to; a made-up directory in demo mode |
| `engine` | Settings › Engine: OpenTofu (default) or Terraform, found and version-checked (1.11 or later) at start and before every run |
| `deploy` | Runs the engine for Plan, Deploy and Destroy and streams events |
| `state` | Encrypted state: the engine's http backend on 127.0.0.1 for each run, AES-256-GCM with the data key wrapped by an OS-keychain key; `rubixd state` for break-glass |
| `assistant`, `chats` | The built-in Assistant: model providers, the agent loop, and saved chats ([how it works](assistant-internals.md)) |
| `mcp`, `agent` | The MCP server (`rubixd mcp`) and the hub that links outside agents to the open app |
| `docgen` | The design document: facts by code, prose by the model; Markdown, Word and HTML |
| `terminal` | Shells on VMs through Azure Bastion |
| `icons` | The Azure icon pack, downloaded or imported by the user |
| `versions` | Supported engine and provider versions, and the shipped lock files |
| `api` | The HTTP endpoints below |

#### API

| Endpoint | Used for |
|---|---|
| `GET /status`, `GET /schema` | Health, versions; resource types, fields and allowed connections |
| `POST /validate` | Field errors while editing |
| `POST /review` | Review panel: errors, network problems, rule findings |
| `POST /connectivity` | Check connectivity: whether traffic gets from one box to another, and why |
| `POST /spend` | What the deployed diagram has cost this month and last, by day and resource, from Azure Cost Management (read-only) |
| `POST /cost?currency=CAD` (or `USD`) | Cost estimate |
| `POST /compile` | Terraform for a diagram (preview and tests) |
| `GET /options/{field}`, `POST /preflight` | Choices from Azure in the inspector; size and quota checks before Plan |
| `GET /principals?connection=&q=` | Entra principal picker: users, groups and apps matching a name or object ID |
| `GET /templates`, `GET /templates/{id}` | Template picker |
| `GET /auth/methods`, `/connections…` | Connections page: list, create, delete, sign in, test |
| `GET /engine`, `PUT /engine` | Settings › Engine: the engine chosen, its path and version check |
| `POST /runs`, `GET /runs/{id}/events`, `POST /runs/{id}/cancel` | Plan, Deploy, Destroy and their live events (server-sent events) |
| `GET /runs`, `GET /runs/{id}/record`, `GET /deploy-log` | Deployments page: every run and its log |
| `GET /deployed/{diagram}`, `GET /deployed/{diagram}/{number}` | Deployed versions, for rolling back |
| `POST /state/info`, `/state/restore`, `/state/unlock` | Settings › State: versions kept, restore, stuck locks |
| `/packs…` | Settings › Rule packs: list, add, turn on or off, remove |
| `/icons/azure…` | The Azure icon pack: download, import, remove |
| `/terminal…` | A shell on a VM: open, stream, input, resize, close |
| `/assistant…`, `POST /docs/render` | The Assistant, its keys and chats, and the design document |
| `/agent…` | Outside agents (`rubixd mcp`), with a token of their own |
| `POST /diagnostics` | Help › Copy Diagnostics |

## The diagram (IR)

Everything revolves around one format, the **intermediate representation**: a list of
resources (type, name, properties, which container they sit in, canvas position) and a
list of edges (*protected by*, *mounts*, *reads from*, *writes to*,
*routes to*, *sends outbound traffic through*, *uses routes from*, *peered with*, …). It's cloud-neutral in shape: `compute.virtual_machine`, not
`azurerm_linux_virtual_machine`. The Azure compiler decides the Azure details.

A setting in `properties` is **shared** when it means the same, with the same values, on at least two of Azure, AWS and
Google Cloud: an address range, a port, an operating system. Otherwise it belongs to one cloud, and goes in that cloud's
section: `properties.azure` holds VM sizes, SKUs, resource IDs, Entra ID and roles, the hub, and the like. When a second
cloud comes, its settings get a section of their own and the shared ones stay as they are. In Go they're two structs,
`Properties` and `AzureProperties`; `ir.PropertyPath` says where a setting is.

A saved diagram is the IR in a `.rbx` file, written in a stable order so git diffs stay
small (see [Saving and opening](files.md)). A diagram never contains credentials: it names
a connection and pins the tenant and subscription it may deploy to.

## How a diagram flows

### While you edit

Each change goes to rubixd a moment after you stop typing. Validation, Review and the cost
estimate run side by side; none of them change the diagram.

![While you edit: validate, review and cost run in parallel](assets/diagrams/edit-loop-light.svg#only-light)
![While you edit: validate, review and cost run in parallel](assets/diagrams/edit-loop-dark.svg#only-dark)

### From diagram to Terraform code

![How a diagram becomes OpenTofu configuration](assets/diagrams/compile-light.svg#only-light)
![How a diagram becomes OpenTofu configuration](assets/diagrams/compile-dark.svg#only-dark)

Each resource type registers its emitter, its rank and what it needs to exist first
(`register(type, rank, needs, gen)`), so there is no central ordering list. Peerings are
edges, not resources: a ring of them (a hub and spokes peered with each other) would be a
dependency loop, so they're written after every resource. The address index lets the
deploy dock light up the right box as the engine works.

Rubix writes for **OpenTofu or Terraform 1.11 or later** and the **azurerm 4** provider
(`~> 4.81`; `random`, `time` and `azuread` only when a diagram needs them). Every run uses the
lock file Rubix ships ([supported versions](install.md#the-engine-opentofu-or-terraform)), so a
diagram first deployed with azurerm 3 moves to 4 on its next run, which the dock notes.

### Plan, Deploy and Destroy

![A Deploy run, from the dock to Azure](assets/diagrams/deploy-run-light.svg#only-light)
![A Deploy run, from the dock to Azure](assets/diagrams/deploy-run-dark.svg#only-dark)

Credentials reach the engine only as environment variables for that one run. Logs pass
through a redactor before they leave rubixd, and plan files are deleted after the run.
Plan is read-only and free. Destroy plans the destroy first and shows what
it would remove; you confirm by typing the diagram's name (not pasted), and rubixd
checks the name and that the reviewed list still matches before it applies that plan.

## Security model

- **Two processes, one door.** The editor has no Node.js and no filesystem; it reaches
  rubixd with a per-launch token, and rubixd listens on loopback only.
- **Encrypted state.** State holds secrets, so it's never kept in plain text ([Where state lives](state.md)).
- **Agents can only propose.** The Assistant and outside agents can't plan, deploy or destroy.
- **No secrets in diagrams.** A diagram names a connection and pins a target. Each machine
  maps the connection to its own identity, so diagrams can be shared safely.
- **Isolated connections.** Each connection has its own config folder (`AZURE_CONFIG_DIR`)
  and keychain entries. Secret fields go straight to the keychain; `connection.json` is
  readable by your user only.
- **Checked every time.** Before anything runs, rubixd confirms the signed-in identity
  matches the diagram's tenant and subscription.
- **Sign-in methods ranked.** Browser sign-in and certificates come before long-lived
  secrets; the Connections page marks the weaker ones.

See [Auth and credentials](auth.md) for the details.

## Where to add things

| You want to… | Start in | Then |
|---|---|---|
| Add an Azure resource type | `backend/ir` (type, properties, validation, `TypeInfo`; a setting only Azure has goes in `AzureProperties`) | emitter in `compiler/azure`, network model if it affects traffic, prices in `pricing`, icon in `frontend/src/components/canvas/iconKinds.ts`, its Azure type in `spend/match.go`, docs |
| Add a connection kind | `ir.Relationships` | validator rule, compiler, network model, [editing](editing.md) table |
| Add a built-in rule | `backend/rules/builtin.yaml` | a Go function in `rules/env.go` if CEL needs one, and a row in [Review](review.md#built-in-rules) (a test checks); see [Rules, functions and fixes in Go](extending-rules.md) |
| Add a template | `backend/templates/<id>.json` | its place in `templates.go`, an icon in `templateDrawings.ts`, a connectivity test, and [Templates](templates.md) |
| Add an API endpoint | `backend/api/api.go` | client in `frontend/src/lib/api.ts` |
| Add a sign-in method | `backend/auth/<cloud>` | see [Auth and credentials](auth.md) |

Every change ships with tests (Go, TypeScript and the template connectivity tests) and
updates its page here. See [Testing](testing.md).
