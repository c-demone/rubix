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
| **Small-business web app** | A website or shop behind a load balancer: two servers in two zones, private Key Vault and storage, logs and a budget. | $140 |
| **Azure CycleCloud** | The environment CycleCloud runs in: server from its Marketplace image, Orchestrator role, private locker, Bastion. [Its own page](cyclecloud.md). | $430 |
| **Secure HPC landing zone** | Hub and spoke with a firewall, Bastion and private endpoints. Nothing on the internet. | $1,850 |
| **State storage** (personal, enterprise) | Where shared state lives. See [Where state lives](state.md). | $5+ |
| **Rubix deployer role** | The custom role to deploy with. | free |

## Small-business web app

A website or online shop that is secure by default and costs little to run.

![Small-business web app](assets/diagrams/small-business-light.svg#only-light)
![Small-business web app](assets/diagrams/small-business-dark.svg#only-dark)

- A **public load balancer** forwards **HTTPS (443) only** to two web servers (B2s, Ubuntu)
  in **availability zones 1 and 2**, so the site stays up if one zone has trouble. The servers
  have no public IPs, and their NSG lets in 443 and nothing else from outside.
- A **NAT gateway** gives the servers one fixed outbound address, for updates and for payment or
  email providers that allow-list your IP.
- **Key Vault** (for secrets such as API keys and the TLS certificate) and **storage** (for
  uploads and assets, zone-redundant) are both **private only**, behind private endpoints. The
  servers read them with a **managed identity**, so no keys or connection strings live on disk.
- **Log Analytics** collects every resource's logs.
- A **USD 200 monthly budget** warns in Rubix as the estimate nears it. Add an email in
  Settings › Budget to also get Azure's alerts at 80% and 100% of actual spend.

**What the connectivity tests guarantee:** the internet reaches the site on 443 through the
load balancer, and nothing else (port 80 and SSH are refused). The servers reach out through the
NAT gateway's fixed address. Review notes the two servers as reachable on 443. That's the point
of the template, and it's listed so you can see exactly what's exposed.

**Before deploying**

- Set your SSH public key on the connection.
- Install your site and its TLS certificate on the servers (or keep the certificate in Key Vault
  and have the site read it with the identity). The load balancer passes HTTPS straight through.
- Change `stshopassets` and `kv-shop`: both names must be unique across Azure.
- To manage the servers, add Azure Bastion (Standard for [Terminal through Bastion](terminal.md)).
  The template leaves it out to keep the cost down.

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
