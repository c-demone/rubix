# Rubix — Product Roadmap

> **Current status:** PoC in active development  
> **PoC demo target:** Before July 22, 2025  
> **V1 target:** November 2025 (parental leave build)

---

## What We Have Now (PoC)

The PoC proves the core thesis: **a diagram can be the infrastructure**.

### IR Schema ✅
- Cloud-agnostic Intermediate Representation (IR) in JSON
- 9 resource types: ResourceGroup, VirtualMachine, VPC, Subnet,
  SecurityGroup, LoadBalancer, BlockStorage, ObjectStorage, FileShare
- Full VM properties: size, OS, auth, zones, identity, extensions, ultra disk
- Full block storage: abstract DiskType + explicit provider SKUs (Azure/AWS/GCP)
- Full object storage: storage classes, replication, account kinds, TLS
- Full file share: SMB/NFS, SKUs across Azure/AWS/GCP, access tiers, backup
- Container hierarchy: ResourceGroup → VPC → Subnet → resources
- CIDR validation on VPC and Subnet (catches host bits set, invalid ranges)
- Security rule validation (port ranges, IP/CIDR, direction, action)
- Edge relationship semantics (belongs_to, deployed_in, protected_by, mounts,
  reads_from, routes_to)
- Provider override: power users can set specific instance types/SKUs directly

### Azure Compiler (in progress)
- IR → azurerm Terraform HCL
- 8 Azure resource types
- T-shirt size → Azure VM size mapping
- Abstract disk type → Azure managed disk SKU mapping
- Abstract storage class → Azure tier mapping
- Go templates per resource type

### Infrastructure Pipeline (in progress)
- Credential manager (credentials.toml)
- Terraform orchestrator (init/plan/apply/destroy)
- Infracost cost estimation
- SSE log streaming to frontend

### UI (in progress)
- Electron desktop app
- React Flow canvas with container nodes
- Properties Panel per resource
- Cost Dashboard (shadcn charts)
- Deploy controls + live log terminal
- PNG/SVG export

---

## What Is Intentionally Deferred to V1

The PoC is Azure-only and covers the happy path. The following are known
gaps that are out of scope for the PoC but fully planned for V1.

---

### 1. AWS Provider

**What's missing:**
- AWS IR compiler (IR → aws provider HCL)
- Resource type mappings:
  - `compute.virtual_machine` → `aws_instance`
  - `network.vpc` → `aws_vpc`
  - `network.subnet` → `aws_subnet`
  - `network.security_group` → `aws_security_group`
  - `network.load_balancer` → `aws_lb` / `aws_alb`
  - `storage.block` → `aws_ebs_volume`
  - `storage.object` → `aws_s3_bucket`
  - `storage.fileshare` → `aws_efs_file_system`
  - `management.resource_group` → no equivalent (maps to tags + account)
- AWS credential manager (Access Key ID / Secret / region)
- AWS resolution service (EC2 instance types, AMI IDs, AZs)
- AMI resolution: abstract OS → AMI ID via SSM Parameter Store
  (`/aws/service/canonical/ubuntu/server/22.04/stable/...`)

**IR impact:** The IR schema already has `provider: "aws"` and all the
AWS DiskSKU / FileShareSKU constants. The compiler is what's missing.

---

### 2. GCP Provider

**What's missing:**
- GCP IR compiler (IR → google provider HCL)
- Resource type mappings:
  - `compute.virtual_machine` → `google_compute_instance`
  - `network.vpc` → `google_compute_network`
  - `network.subnet` → `google_compute_subnetwork`
  - `network.security_group` → `google_compute_firewall`
  - `network.load_balancer` → `google_compute_forwarding_rule`
  - `storage.block` → `google_compute_disk`
  - `storage.object` → `google_storage_bucket`
  - `storage.fileshare` → `google_filestore_instance`
- GCP credential manager (service account JSON key file)
- GCP resolution service (machine types, regions, zones)
- GCP image resolution (abstract OS → self_link)

---

### 3. Enterprise Landing Zone Awareness

The PoC deploys into a blank Azure subscription. Real enterprise Azure
environments have landing zones with pre-existing structure:

**What's missing:**
- Management Group hierarchy awareness
- Pre-existing VNet / hub-spoke topology detection
- Policy (Azure Policy) constraint awareness — some resource types or
  regions may be blocked by policy
- Existing subnet injection — deploy VMs into subnets that already exist
  rather than always creating new ones
- Naming convention enforcement (e.g. `rg-<workload>-<env>-<region>`)
- Tag policy enforcement (required tags per resource)
- Private endpoint support for storage resources
- ~~Azure Firewall / Route Table integration~~ — done in v0.4

**Why deferred:** Requires significant Azure Resource Graph querying and
per-customer configuration. Not needed to prove the core thesis.

---

### 4. IAM / Identity

The PoC creates resources but does not configure identity or access control.

**What's missing:**
- Azure: Role assignments (`azurerm_role_assignment`)
  - VM system-assigned identity → storage account (reads_from edge)
  - VM system-assigned identity → key vault
- AWS: IAM roles and instance profiles
  - EC2 instance profile for S3 access
  - IAM policy generation from reads_from edges
- GCP: Service account binding
- Cross-resource identity: the `reads_from` edge currently generates a
  comment in HCL. In V1 it generates actual IAM bindings.

---

### 5. Kubernetes / Container Workloads

**What's missing:**
- `compute.kubernetes_cluster` resource type
  - Azure: `azurerm_kubernetes_cluster` (AKS)
  - AWS: `aws_eks_cluster`
  - GCP: `google_container_cluster`
- Node pool configuration
- Kubernetes namespace / workload resources (V2 scope)

---

### 6. Database Resources

**What's missing:**
- `data.relational_database` resource type
  - Azure: `azurerm_mssql_server` + `azurerm_mssql_database`
  - AWS: `aws_db_instance` (RDS)
  - GCP: `google_sql_database_instance`
- `data.nosql_database` resource type
  - Azure: `azurerm_cosmosdb_account`
  - AWS: `aws_dynamodb_table`
  - GCP: `google_firestore_database`
- `data.cache` resource type
  - Azure: `azurerm_redis_cache`
  - AWS: `aws_elasticache_cluster`

---

### 7. Serverless / PaaS Resources

**What's missing:**
- `compute.function` resource type
  - Azure: `azurerm_linux_function_app`
  - AWS: `aws_lambda_function`
  - GCP: `google_cloudfunctions_function`
- `compute.container_instance` resource type
  - Azure: `azurerm_container_group` (ACI)
  - AWS: `aws_ecs_task_definition`
- `network.dns` resource type
  - Azure: `azurerm_dns_zone`
  - AWS: `aws_route53_zone`
- `network.cdn` resource type
  - Azure: `azurerm_cdn_frontdoor_profile`
  - AWS: `aws_cloudfront_distribution`

---

### 8. Drift Detection

Once infrastructure is deployed, the real world can diverge from the diagram.

**What's missing:**
- `terraform plan` diff comparison against current state
- Visual diff on canvas: highlight resources that have drifted (yellow = changed,
  red = destroyed outside Rubix, green = new outside Rubix)
- Reconcile: pull real state back into diagram
- Schedule: periodic drift check (configurable, runs terraform plan silently)

---

### 9. Import Existing Infrastructure

The PoC only creates new infrastructure. Many users want to visualise
infrastructure that already exists.

**What's missing:**
- `terraform import` orchestration per resource
- Reverse compiler: Terraform state → IR JSON
- Bulk import: run terraformer / aztfexport and convert output to IR
- Canvas auto-layout for imported diagrams (dagre or elk layout algorithm)

---

### 10. Lifecycle Rules and Advanced Storage Config

The IR has placeholder fields for these but the compiler ignores them in PoC.

**What's missing:**
- Object storage lifecycle rules (transition/expiry by age or access)
- Object storage CORS configuration
- Object storage event notifications (→ function trigger)
- Storage account network rules (IP whitelist, VNet service endpoints)
- Storage account private endpoints
- File share snapshot policies
- File share AD integration (Azure: `azurerm_storage_active_directory_properties`)

---

### 11. Networking — Advanced

**What's missing:**
- ~~VNet peering (`azurerm_virtual_network_peering`)~~ — done in v0.4
- VPN Gateway (`azurerm_virtual_network_gateway`)
- ExpressRoute
- ~~NAT Gateway (`azurerm_nat_gateway`)~~ — done in v0.4
- Private DNS zones
- Application Gateway WAF policy
- DDoS Protection Plan — IR field exists, compiler deferred
- ~~Route Tables (`azurerm_route_table`)~~ — done in v0.4
- Network Watcher

---

### 12. Multi-Diagram / Environment Support

The PoC manages a single diagram per window.

**What's missing:**
- Multiple open diagrams (tabs)
- Environment variants: same architecture in dev/staging/prod with
  different variable values
- Terraform workspace integration
- Variable extraction: lift hardcoded values into `terraform.tfvars`
- Diagram templates: start from a pre-built reference architecture

---

### 13. Team Collaboration (V2 scope)

**What's missing:**
- Diagram sharing (Git-backed: commit diagram.ir.json to a repo)
- Comment/annotation on canvas nodes
- Change review: PR-style workflow where diagram changes require approval
  before `terraform apply` is permitted
- Server-side hosted version of Rubix for teams that want centralised
  infrastructure management (on-premise deployment, not SaaS)

---

### 14. AI Prompt → Diagram (V1.5)

**What's missing:**
- Natural language → IR JSON via Claude API
  - "I need a HA web app in Azure with a load balancer, two VMs in
    different zones, a storage account and a SQL database"
  - Claude returns IR JSON → diagram appears on canvas
  - User reviews, tweaks, deploys
- Governance guardrails: AI cannot generate resources that violate
  defined policies (region restrictions, SKU limits, required tags)
- AI diagram explanation: select nodes, ask "what does this do?"
- AI cost optimisation suggestions: "your D4s_v3 is underutilised,
  consider B2ms — saves $47/month"

---

### 15. CIDR Validation Enhancements (V1)

The PoC validates CIDR syntax. V1 adds semantic validation:

**What's missing:**
- Subnet CIDR must be contained within parent VPC CIDR
  (e.g. subnet `10.0.1.0/24` inside VPC `10.0.0.0/16` ✅)
- No overlapping subnets within the same VPC
- Private range detection (RFC 1918): warn if using public IPs in VNet
- IPv6 CIDR support (`/48`, `/56`, `/64`)
- Azure reserved address detection (first 4 + last 1 IP in each subnet
  are reserved by Azure — warn if user tries to use them)

---

### 16. Secrets Management

The PoC stores Azure credentials in plaintext TOML.

**What's missing:**
- Encrypt credentials at rest (macOS Keychain / Windows Credential Store)
- Support Azure managed identities for CI/CD (no stored credentials)
- Integration with HashiCorp Vault / Azure Key Vault for secret injection
- Rotate credentials without re-entering in UI
- Audit log of who deployed what and when

---

### 17. Testing Infrastructure

**What's missing:**
- Integration tests: spin up real Azure resources in a sandbox subscription,
  verify they match the IR, destroy them
- Compiler snapshot tests: golden file tests for HCL output per resource type
- Cost estimation tests: mock Infracost output, verify parsing
- End-to-end Electron tests (Playwright)

---

## Summary Table

| Feature | PoC | V1 | V1.5 | V2 |
|---|---|---|---|---|
| Azure IaaS (8 types) | ✅ | ✅ | ✅ | ✅ |
| AWS provider | ❌ | ✅ | ✅ | ✅ |
| GCP provider | ❌ | ✅ | ✅ | ✅ |
| Cost estimation | ✅ | ✅ | ✅ | ✅ |
| Landing zone awareness | ❌ | ✅ | ✅ | ✅ |
| IAM / identity | ❌ | ✅ | ✅ | ✅ |
| Kubernetes (AKS/EKS/GKE) | ❌ | ✅ | ✅ | ✅ |
| Database resources | ❌ | ✅ | ✅ | ✅ |
| Serverless / PaaS | ❌ | ⚠️ partial | ✅ | ✅ |
| Drift detection | ❌ | ✅ | ✅ | ✅ |
| Import existing infra | ❌ | ✅ | ✅ | ✅ |
| AI prompt → diagram | ❌ | ❌ | ✅ | ✅ |
| Team collaboration | ❌ | ❌ | ❌ | ✅ |
| Subnet CIDR containment check | ❌ | ✅ | ✅ | ✅ |
| Encrypted credential storage | ❌ | ✅ | ✅ | ✅ |
| Multi-environment (dev/prod) | ❌ | ⚠️ partial | ✅ | ✅ |
| Advanced networking (peering/VPN) | ❌ | ✅ | ✅ | ✅ |

---

*Last updated: March 2025*
