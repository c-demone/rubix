# Rubix — Project Context Document
*Updated: March 2025 | Paste this at the start of any new Claude session*

---

## What We're Building

**Rubix** - a desktop application for solutions architects to visually design cloud architectures (like Visio/draw.io), then deploy that infrastructure with one click. The diagram IS the infrastructure - they can never diverge.

**Tagline:** "Draw your architecture. See what it costs. Deploy it."
**Positioning:** Built by a solutions architect for solutions architects.

---

## Name & Branding

- **Name:** Rubix (not CloudCanvas - that was the working name)
- **Logo:** Hexagon with 6 rainbow-coloured triangular segments, dark inner hex, isometric 3D cube centre, lowercase "rubix" wordmark. Geometric, clean, scales well.
- **Colour scheme:** Dark theme, Azure blue (#0078d4) as primary accent
- **Font stack:** Bebas Neue (display) + DM Mono (mono/UI) + Instrument Serif (italic accents)
- **Logo files:** Need to be properly vectorized via Inkscape (brew install --cask inkscape)

---

## Technology Stack (Locked In)

| Concern | Decision |
|---|---|
| Desktop framework | Electron |
| Frontend language | TypeScript |
| Frontend build | Vite |
| Canvas/diagram | React Flow (xyflow) - NOT react-diagrams |
| UI components | shadcn/ui |
| Charts/dashboard | shadcn charts (wraps Recharts) |
| State management | Zustand + Immer |
| Backend language | Go |
| HTTP router | chi |
| Provisioning | Terraform / OpenTofu HCL |
| Cost estimation | Infracost CLI (Apache 2.0 - forkable if needed) |
| Cloud target (PoC) | Azure only (azurerm provider) |
| Testing (PoC) | Real Azure sandbox subscription (NOT LocalStack - Azure support too weak) |
| Config format | TOML (credentials) |
| IR format | JSON |

---

## Architecture - 6 Layers

```
Layer 1: Electron Shell
  - Main process, window manager, IPC bridge, filesystem
  - Spawns Go binary on startup
  - Credentials at ~/.rubix/credentials.toml

Layer 2: React Frontend (Renderer)
  - Canvas Editor (React Flow)
  - Resource Sidebar (Azure SVG icons)
  - Properties Panel (React Hook Form)
  - Cost Dashboard (shadcn charts)
  - Credentials Panel (Azure service principal)
  - Deploy Controls (Plan/Apply/Destroy + SSE log stream)
  - Export Canvas (PNG/SVG → paste into PowerPoint)

Layer 3: IR (Intermediate Representation)
  - diagram.ir.json — the source of truth
  - Cloud-agnostic graph: nodes = resources, edges = relationships
  - Zustand store in memory + persisted to disk
  - Undo/redo via Immer snapshots

Layer 4: Go Backend (single binary)
  - REST API (chi router, localhost only)
  - IR Compiler (IR JSON → Terraform HCL)
  - Terraform Orchestrator (init/plan/apply/destroy)
  - Infracost Runner (cost estimates)
  - Credential Manager (reads TOML, injects provider block)
  - Resolution Service (Azure API: VM sizes, regions, OS images, AZs - 24hr cache)

Layer 5: Terraform
  - HCL generated from IR via Go templates
  - terraform plan → plan.json (read by Infracost + UI diff)
  - terraform apply → real Azure infrastructure
  - State file managed per diagram

Layer 6: Azure
  - azurerm provider
  - 8 IaaS resource types (see below)
```

---

## Provisioning Pipeline

```
Canvas Edit → IR Updated (Zustand) → POST /compile → HCL Generated
→ terraform plan → plan.json
→ infracost breakdown → Cost Dashboard
→ terraform apply (on user confirm) → Real Azure
```

---

## Azure Resource Types (PoC - 8 total)

| IR Type | Azure Resource | Notes |
|---|---|---|
| `management.resource_group` | `azurerm_resource_group` | Required container, renders as bounding box on canvas |
| `compute.virtual_machine` | `azurerm_linux_virtual_machine` | Dynamic OS/size from Azure API |
| `network.vpc` | `azurerm_virtual_network` | VNet, user-defined CIDR |
| `network.subnet` | `azurerm_subnet` | Nested inside VNet visually |
| `network.security_group` | `azurerm_network_security_group` | Ingress/egress rules |
| `network.load_balancer` | `azurerm_lb` / `azurerm_application_gateway` | Type property decides which |
| `storage.block` | `azurerm_managed_disk` | ssd/hdd/archive abstract type map |
| `storage.object` | `azurerm_storage_account` | Hot/Cool/Archive tiers |

---

## IR Schema (Designed - ready to code)

```json
{
  "$schema": "http://json-schema.org/draft-07/schema",
  "version": "1.0.0",
  "metadata": {
    "id": "uuid-v4",
    "name": "My Architecture",
    "description": "",
    "provider": "azure",
    "region": "uksouth",
    "created_at": "ISO8601",
    "updated_at": "ISO8601"
  },
  "resources": [
    {
      "id": "uuid",
      "type": "compute.virtual_machine",
      "name": "web-server",
      "provider": "azure",
      "region": "uksouth",
      "properties": {
        "os": "ubuntu-22.04",
        "os_arch": "x86_64",
        "public_ip": true,
        "ssh_key": "~/.ssh/id_rsa.pub",
        "user_data": "",
        "root_volume_gb": 20,
        "azure": { "size": "Standard_B1s" }
      },
      "canvas": { "x": 400, "y": 300 },
      "provider_override": {}
    }
  ],
  "edges": [
    {
      "id": "uuid",
      "source": "resource-id",
      "target": "resource-id",
      "relationship": "deployed_in",
      "properties": {}
    }
  ]
}
```

### Edge Relationship Types
| Relationship | Meaning | Compiler action |
|---|---|---|
| `belongs_to` | subnet → vnet, resource → resource_group | Sets parent ID reference |
| `deployed_in` | vm/lb → subnet | Sets subnet_id |
| `protected_by` | vm → nsg | Sets NSG association |
| `mounts` | vm → managed disk | Creates disk attachment |
| `reads_from` | vm → storage account | Note only (IAM later) |
| `routes_to` | load_balancer → vm | Adds vm to backend pool |
| `peered_with` | vnet ↔ vnet (either direction) | Writes a peering on each VNet |

### Size Map (legacy t-shirt sizes → Azure VM sizes)
Since v0.5 `properties.azure.size` holds the exact Azure size (`Standard_D2s_v5`). Older diagrams
with a t-shirt size, or an exact size in `provider_override.size`, still compile and are
rewritten as the exact size when opened.
```
tiny   → Standard_B1ls
small  → Standard_B1s
medium → Standard_B2s
large  → Standard_B4ms
xlarge → Standard_B8ms
```
The size picker shows the live list from Azure, with family filters.

### Dynamic Resolution (fetched from Azure API, 24hr cache)
- OS images → Azure publisher/offer/sku refs, version: "latest"
- VM sizes → Microsoft.Compute/locations/{region}/vmSizes
- Regions → Microsoft.Subscription/locations
- AZs → Microsoft.Compute/locations/{region}/availabilityZoneMappings

### Storage Type Map
```
ssd     → Premium_LRS
hdd     → Standard_LRS  
archive → StandardSSD_LRS
```

### Object Storage Class Map
```
standard   → Hot
infrequent → Cool
archive    → Archive
```

---

## Resolution Config (lives in data/resolution_config.json)

OS resolution strategy - never hardcode AMI IDs or image versions:
- Azure uses static_ref with version: "latest" 
- Supported OS: ubuntu-22.04, ubuntu-24.04, windows-2022, debian-12
- arch variants: x86_64, arm64

---

## Go Backend REST API

```
POST /compile       IR JSON → returns HCL
POST /plan          runs terraform plan → returns diff
POST /apply         runs terraform apply → SSE log stream
POST /destroy       runs terraform destroy → SSE log stream
GET  /cost          runs infracost → returns cost JSON
GET  /status        health check
GET  /resolve/:resource  returns live Azure options (vm sizes, regions etc)
```

All bound to localhost only. No auth needed.

---

## Credentials Format (~/.rubix/credentials.toml)

```toml
[azure]
subscription_id = ""
tenant_id       = ""
client_id       = ""
client_secret   = ""
region          = "uksouth"
```

---

## Cross-Platform Rules (write correctly from day one)

```go
// Always use these - never hardcode paths or shell assumptions
filepath.Join()           // not string + "/"
os.UserHomeDir()          // not os.Getenv("HOME")
exec.Command()            // not shell strings
```

```typescript
// Electron
app.getPath('appData')    // not hardcoded paths
path.join()               // not string concatenation
```

Binary detection on startup:
```typescript
// electron/backend-process.ts
const platform = process.platform  // darwin / win32 / linux
const arch = process.arch           // arm64 / x64
// Resolves correct binary path + .exe suffix on Windows
// Falls back to PATH in dev mode
```

---

## Directory Structure

```
rubix/
├── backend/
│   ├── main.go
│   ├── go.mod
│   ├── api/
│   │   ├── server.go
│   │   └── handlers/         (compile, plan, apply, destroy, cost, status)
│   ├── ir/
│   │   ├── schema.go         ← START HERE
│   │   ├── resources.go
│   │   ├── edges.go
│   │   └── validate.go
│   ├── compiler/
│   │   ├── compiler.go
│   │   └── azure/
│   │       ├── compiler.go
│   │       ├── compute.go
│   │       ├── networking.go
│   │       └── storage.go
│   ├── resolution/
│   │   └── azure/
│   ├── terraform/
│   │   ├── runner.go
│   │   ├── state.go
│   │   └── stream.go
│   ├── infracost/
│   │   ├── runner.go
│   │   └── parser.go
│   ├── credentials/
│   │   ├── store.go
│   │   └── inject.go
│   ├── config/
│   │   └── resolution.go
│   └── templates/
│       └── azure/            (.tmpl files per resource)
├── frontend/
│   ├── electron/
│   │   ├── main.ts
│   │   ├── preload.ts
│   │   ├── backend-process.ts
│   │   └── ipc/
│   └── src/
│       ├── components/
│       │   ├── canvas/
│       │   ├── sidebar/
│       │   ├── properties/
│       │   ├── toolbar/
│       │   ├── cost/
│       │   ├── credentials/
│       │   └── terminal/
│       ├── store/
│       ├── hooks/
│       ├── types/
│       └── utils/
├── data/
│   ├── resolution_config.json
│   └── resource_registry.json
└── docs/
    └── assets/images/logo/
```

---

## Build Phases / Coding Order

```
1.  IR Schema          ← STARTING NOW
    Go structs (backend/ir/)
    TypeScript types (frontend/src/types/ir.ts)
    Validation logic
    Unit tests

2.  Go project setup
    main.go, chi router, stub endpoints

3.  Azure IR Compiler
    IR → azurerm HCL, one resource at a time
    Unit tested thoroughly

4.  Credential Manager
    Read/write credentials.toml
    Inject azurerm provider block

5.  Terraform Orchestrator
    Init, Plan, Apply, Destroy
    SSE log streaming

6.  Infracost Runner
    Run against plan.json, parse JSON

7.  Resolution Service
    Azure API calls, 24hr disk cache

8.  Electron Shell
    Main process, IPC bridge, spawn Go binary

9.  React Canvas
    React Flow, basic nodes + edges, save/load

10. Properties Panel
    Forms per resource type, dynamic dropdowns

11. Cost Dashboard
    shadcn charts, per-resource breakdown

12. Deploy Controls + Log Stream
    Plan/Apply/Destroy, SSE terminal

13. Credentials UI
    Azure service principal form

14. Export + Polish
    PNG/SVG export, end-to-end testing
```

---

## Product Roadmap

```
PoC  (now → July 2025)     Azure IaaS, 8 resources, deploy pipeline,
                            cost dashboard, PNG export, open source
                            Demo to colleagues before baby arrives July 22

V1   (Aug–Nov 2025)         AWS + GCP, landing zone awareness,
                            richer catalog, community, private beta
                            Building during parental leave (3-4 months)

V1.5 (early 2026)           AI prompt → diagram → deploy (Claude API)
                            Governance guardrails, drift detection,
                            import existing infra

V2   (2026+)                Enterprise: team collab, multi-cloud mgmt,
                            on-premise deploy, advanced AI
```

---

## Competitive Landscape

- **Brainboard** - closest competitor, weak Azure, poor UX
- **Cloudcraft** - diagrams only, no deployment
- **Pulumi** - code-first, developer audience not architects
- **Terraformer** - import only, no visual layer

**Rubix differentiators:**
- Azure-first (competitors are AWS-first)
- Enterprise landing zone awareness
- Local-first (diagrams never leave your machine)
- Built by SA for SA
- AI prompt → diagram coming in V1.5

---

## Developer Setup (Mac)

```bash
brew install git go gh
brew install hashicorp/tap/terraform
brew install infracost
brew install --cask inkscape    # for logo vectorization
nvm install 20 && nvm use 20
infracost auth login
gh auth login
```

VS Code extensions: golang.go, vscode-eslint, prettier,
tailwindcss, typescript-next, terraform, Claude Code (Pro)

---

## Key Design Decisions

1. IR is the source of truth - everything derives from it
2. Cloud-agnostic IR from day one, Azure implementation first
3. Terraform as compilation target - never call cloud APIs directly
4. Real Azure sandbox for testing - not LocalStack
5. Infracost for cost estimation - Apache 2.0, forkable if needed
6. Go backend as single bundled binary
7. Cross-platform code from day one (filepath.Join etc)
8. Mac-only PoC, Windows added in V1
9. Desktop app only - no hosting, diagrams stay local
10. Resource Group is a container node on canvas (Azure-specific)