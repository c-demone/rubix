# Templates

Rubix ships templates to start from. Pick one on the start screen, or with **File › New from
Template…**. Each one validates, passes Review with no findings, and is compiled and tested in CI
with both OpenTofu and Terraform. Each also has connectivity tests that pin down what it lets
through. The costs shown are rough list prices in USD per month.

| Template | What it is | About |
|---|---|---|
| **Network starter** | A resource group, a virtual network and a subnet. | free |
| **Web tier** | A load balancer in front of two web servers, with a storage account for assets. | $115 |
| **HPC cluster (Slurm)** | Login node, Slurm controller and four compute nodes, with shared storage and NAT egress. | $940 |
| **Secure HPC landing zone** | Hub and spoke with a firewall, Bastion and private endpoints. Nothing on the internet. | $1,850 |
| **State storage** (personal, enterprise) | Where shared state lives. See [Where state lives](state.md). | $5+ |
| **Rubix deployer role** | The custom role to deploy with. | free |

## Secure HPC landing zone

An HPC cluster in its own spoke, behind a hub that controls everything in and out.

![Secure HPC landing zone](assets/diagrams/secure-hpc-light.svg#only-light)
![Secure HPC landing zone](assets/diagrams/secure-hpc-dark.svg#only-dark)

**Hub** (`rg-hpc-hub`, 10.100.0.0/22)

- **Azure Firewall** (Standard, threat intelligence set to *Deny*). It allows HTTPS from the
  spoke to an allow-list of domains: Ubuntu and Microsoft package mirrors, Azure Resource Manager
  and Entra sign-in. Everything else is denied.
- **Azure Bastion** (Standard, native client on). This is the only way in. [Terminal through
  Bastion](terminal.md) works through the peering.
- **Log Analytics.** Every resource that has logs sends them here.

**Spoke** (`rg-hpc-spoke`, 10.101.0.0/16, peered with the hub)

- `snet-login`: the login node and the Slurm controller. Its NSG allows SSH from the Bastion
  subnet.
- `snet-compute`: a compute **scale set** (2 × D8s_v5 to start; switch to HB/HC-series for real
  jobs).
- `snet-endpoints`: private endpoints for a **storage account** and a **Key Vault**, both set to
  *private only*, with their private DNS zones linked to the spoke.
- A route table sends both workload subnets' internet traffic (0.0.0.0/0) to the firewall.

**What the connectivity tests guarantee**

| From → to | Result |
|---|---|
| Internet → login node or compute, port 22 | Blocked: no public IPs anywhere in the spoke |
| Compute → internet, 443 | Allowed through the firewall, to the allow-listed domains only |
| Compute → internet, 80 | Blocked by the firewall |
| Compute ↔ Slurm controller, 6817/6818 | Allowed inside the spoke |

Check these yourself with right-click › [Check connectivity](network-model.md#check-connectivity-from-the-canvas).

**Before deploying**

- Set your SSH public key on the connection. The VMs use it.
- Edit **afw-hpc-hub › Rules** to add the domains your jobs need, such as a container registry,
  PyPI or conda.
- Storage and Key Vault names must be unique across Azure: change `sthpcdata` and
  `kv-hpc-spoke`.

**Already have a hub?** Delete the hub resource group and connect the spoke to your organisation's
hub instead (see [Connecting to your organisation's hub](hub.md)). Then point the route table's
next hop at your hub firewall's address.
