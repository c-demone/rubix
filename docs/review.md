# Review

Review checks the diagram after every change and lists everything that needs attention
in one place, before you plan or deploy.

## The badge

The shield in the top bar shows the state of the diagram:

| Badge | Meaning |
|---|---|
| Green shield with a check | No problems |
| Red count | Errors: the diagram can't be planned or deployed until they're fixed |
| Amber count | Warnings: worth a look, but they don't block anything |
| Grey shield | rubixd isn't running, so nothing has been checked |

Click it to show the **Review panel**, a tab of the panel on the right; click again, or press
**Esc** or its ✕, to close it. The inspector and the Assistant stay open as tabs beside it.

Boxes with problems get a small marker in their top-left corner: red **!** for errors,
amber **▲** for warnings.

## The Review panel

Findings are grouped by severity (errors, warnings, information) and then by
[Well-Architected](https://learn.microsoft.com/azure/well-architected/) pillar:
reliability, security, cost optimization, operational excellence and performance
efficiency. Problems that stop a diagram deploying at all, such as an invalid address,
are listed under **Deployability**.

![The Review panel listing two findings, each with the path traffic takes from the internet](assets/screenshots/review-panel.png)
*Reachability findings show the path, hop by hop, and the rule that decided it.*

Each finding shows:

- the resource and what's wrong, with a hint on how to fix it
- for network findings, the path traffic takes (for example
  *the internet → vm-login public IP → vm-login*) and the rule that decides it
- the rule that found it (for example `net.ssh-from-internet` or `graph.loop`) and where
  that rule comes from (**Rubix** for built-in checks)

## Built-in rules

The SSH, RDP, default outbound and missing-NSG rules apply to VM scale sets as well as VMs.

| Rule | Severity | Fires when | Fix |
|---|---|---|---|
| `net.ssh-from-internet` | error | the internet can reach a VM on port 22 (through a public IP, a load balancer or a firewall DNAT rule) | remove the firewall's DNAT rule, narrow the NSG rule to the VM's VNet, or remove a Basic public IP with no NSG |
| `net.rdp-from-internet` | error | the internet can reach a VM on port 3389 | as above |
| `net.public-ip-on-compute` | warning | a VM has its own public IP | remove the public IP |
| `storage.public-blob-access` | warning | a storage account allows anonymous blob access | turn it off |
| `net.subnet-no-nsg` | warning | a subnet has no NSG | — |
| `net.default-outbound` | warning | a VM has no NAT gateway or public IP, so it relies on default outbound access, which new virtual networks don't have | — |
| `net.asymmetric-routing` | warning | a VM or scale set takes connections on its public IP or a public load balancer, but its `0.0.0.0/0` route sends the replies through a firewall or appliance (which drops them) or nowhere | — |
| `net.hub-side-pending` | warning | a spoke is peered with an existing network spoke side only, and its owner hasn't created the hub side yet, so no traffic flows | — (tick *Owner has created their side* once they have) |
| `net.appliance-no-forwarding` | warning | a route sends traffic through a VM whose IP forwarding is off, so the traffic is dropped | Turns IP forwarding on |
| `fw.allow-all` | warning | an Azure Firewall network rule allows every port (`*`, blank, `1-65535` or `0-65535`) from anywhere to anywhere, over TCP, UDP or any protocol | — |
| `fw.threat-intel-off` | warning | an Azure Firewall ignores threat intelligence | Back to the default (alert and deny) |
| `fw.basic-throughput` | info | a Basic firewall (250 Mbps) | — |
| `storage.lustre-ports` | warning | a VM or scale set mounts a Lustre file system but an NSG or route blocks TCP 988 or 1019-1023 in either direction | — |
| `storage.lustre-subnet-size` | warning | a Lustre file system's subnet is smaller than a /24 | — |
| `identity.privileged-role` | warning | a managed identity, VM, scale set or storage account holds Owner, Contributor or User Access Administrator | — |
| `kv.purge-protection-off` | warning | a key vault lets deleted items be purged before the recovery period ends | — |
| `kv.all-networks` | info | a key vault accepts connections from any network | — |
| `kv.subnet-no-endpoint` | warning | a VM or scale set uses a key vault on selected networks, but its subnet has no Microsoft.KeyVault service endpoint | Adds the endpoint to the subnet |
| `kv.password-vault-closed` | warning | a Windows VM or scale set keeps its admin password in a private vault, or one on selected networks with no allowed IP ranges, so the deploying machine can't write it | — |
| `secrets.password-in-diagram` | warning | a Windows VM or scale set's admin password is typed into the diagram file (and so written into `main.tf`) | Generates the password and keeps it in the diagram's key vault, when there is exactly one |
| `net.unattached` | info | a network security group or route table isn't attached to anything, so it has no effect | — |
| `identity.broad-custom-role` | warning | a custom role allows `*`, `*/write`, or writing `Microsoft.Authorization` (changing who has access) | — |
| `vm.entra-login-no-identity` | warning | a VM has Entra sign-in on but its own (system-assigned) identity off, so the sign-in extension won't install | Turns its own identity on |
| `vm.login-role-without-entra` | warning | someone has Virtual Machine User or Administrator Login on a VM with Entra sign-in off | Turns Entra sign-in on (and its own identity) |
| `vm.entra-login-firewall` | warning | a VM with Entra sign-in sends its traffic through an Azure Firewall that doesn't allow the sign-in addresses on HTTPS | Adds an `entra-sign-in` application rule for the VM's subnet |
| `identity.grant-to-user` | info | an Entra user (a person) is granted roles directly instead of through a group | — |
| `identity.reads-without-identity` | warning | a VM or scale set reads from or writes to a storage account or SMB share but has no identity, so it can't be granted access | Turns its system-assigned identity on |
| `storage.lustre-large` | info | a Lustre file system is larger than Azure's standard maximum for its tier (needs a support request) | — |
| `net.private-without-endpoint` | warning | a storage account or key vault is private only but has no private endpoint, so nothing can reach it | — |
| `pe.zone-not-linked` | warning | a private endpoint's DNS zone isn't linked to its network, so VMs there still get the public address | — (**Link zone** in the endpoint's inspector) |
| `pe.hub-zone-link` | info | a private endpoint uses the hub's shared DNS zone, which its owner has to link to this network (unless the network uses their DNS servers) | — ([Shared private DNS](hub.md#shared-private-dns)) |
| `pe.no-zone` | info | a private endpoint has no DNS zone (fine when your organisation's DNS handles it) | — (**Add zone** in the endpoint's inspector) |
| `bas.nsg-rules` | error | the NSG on `AzureBastionSubnet` lacks rules Bastion needs | Adds the missing rules |
| `state.production-local` | warning | a production diagram keeps its [state](state.md) on this computer (an error when Settings › State requires shared state) | — |
| `preflight.state-storage`, `preflight.state-vault` | warning | the shared state's storage account or key vault isn't set up safely (a production Deploy stops on the serious ones: see [Checked before every run](state.md#checked-before-every-run)) | — |
| `preflight.state-not-found` | warning | Rubix can't see the shared state's storage account or key vault | — |
| `preflight.deployer-role` | warning | the connection deploys as Owner or Contributor, so storage keys end up in state | — |
| `preflight.size` | warning | a VM or scale set size isn't offered in its region or zone, or the connection's subscription can't use it (Deploy stops on this) | — |
| `preflight.image` | warning | a VM's own image doesn't exist or can't be read, isn't in or replicated to its region, isn't offered there (Marketplace), or its terms aren't accepted (Deploy stops on this) | — |
| `preflight.quota` | warning | the VMs and scale sets need more vCPUs than the subscription's quota has free in the region (family, regional total or Spot) | — |
| `storage.shared-key-on` | info | a storage account still accepts its access keys | — |
| `storage.smb-keeps-key` | info | an SMB share's account keeps its key (SMB mounts from Linux use it) | — |
| `cost.over-budget` | warning | the cost estimate is over the diagram's monthly budget (Deploy asks before going ahead) | — |
| `cost.near-budget` | info | the cost estimate is 80% or more of the budget | — |
| `cost.budget-no-alerts` | info | the budget has no email, so Rubix warns but creates no Azure budget | — |
| `vm.no-nsg` | info | a VM has no NSG, on itself or its subnet | — |
| `naming.caf-prefix` | info | a name doesn't start with Azure's usual prefix for its type (`vm-`, `vnet-`, …) | — |
| `net.internet-exposure` | info | lists every port the internet can reach, and how | — |

Problems Azure would reject outright (overlapping subnets, two NSGs on a VM, two NAT gateways
on a subnet, a Basic public IP or load balancer in a NAT gateway's subnet, two route tables on a subnet, load balancer backends in another network, peered networks
with overlapping address spaces, clashing rule priorities, a Spot scale set on a burstable
B-series size (`compute.spot-burstable`, fixed by switching to Standard_D2s_v5), a role
held by a VM, scale set or storage account with no system-assigned identity
(`identity.no-identity`, fixed by turning it on), a role that can't be granted on its
target, invalid
fields, dependency loops) are errors too. See
[Writing rules](rules.md) to add your own.

Click a finding to select its box and zoom to it. **Edit** opens the box in the
inspector, with the field highlighted. When Rubix knows the fix, **Fix** makes the change
for you as one step you can undo.

## Tags and required tags

Every resource that takes tags gets `ManagedBy = Rubix` and `Diagram = <first resource
group>`, plus:

- **the diagram's tags**, set in **Settings › Tags**, on everything it deploys;
- **a resource group's tags** (inspector › Advanced › Tags) on the group and everything
  in it;
- **a resource's own tags**, which win over the others.

**Required tags** (also in Settings › Tags) are tags every resource must carry, with the
allowed values if you list them (`Environment: dev, test, prod`):

| Rule | Severity | Fires when | Fix |
|---|---|---|---|
| `tags.required` | error | a resource group, and so everything in it, lacks a required tag (neither the diagram nor the group sets it) | add the first allowed value to the group's tags (only for tags with allowed values) |
| `tags.value` | error | the diagram, a group or a resource sets a required tag to a value that isn't allowed, or to nothing | none: pick an allowed value |

An organisation that wants the same required tags on every diagram can also write them as
a [rule pack](rules.md#adding-your-own-packs).

## Plan and Deploy

**Plan** and **Deploy** don't start while there are errors: the Review panel opens
instead and says what to fix. **Destroy** always works, so you can still remove what's
deployed.

Two errors are your call: **SSH** and **RDP open to the internet** (`net.ssh-from-internet`
and `net.rdp-from-internet`). When nothing else is wrong, Rubix tells you the risk and offers
**Deploy anyway**, for a quick test of your own. It asks each time, the finding stays red in
Review, and the run's log records it. It isn't offered:

- in **production**: a production diagram, or a connection marked as production
- for a rule from a **rule pack**, yours or your company's
- for anything Azure itself would refuse, or a required tag

A company that wants these two to stop everyone can add its own rule for them:
the [starter pack](guardrails.md) has one, *The internet may only use HTTPS*.

## Export

**Export** saves the review as a Markdown file (`<diagram>-review.md`) with a table per
severity: resource, pillar, finding, path and rule. It's ready to paste into a design
document or a pull request.
