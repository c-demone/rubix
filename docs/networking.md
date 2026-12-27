# Networking

Security groups, routes, firewalls, Bastion, load balancers and private endpoints. To ask whether
traffic gets from one box to another, use [Check connectivity](network-model.md#check-connectivity-from-the-canvas).

## Network security groups and route tables

As in reference architectures, NSGs and route tables aren't boxes on the canvas. A subnet
shows them as small badges in its header (a shield with the NSG's name, a route sign with
the route table's), and a VM with its own NSG shows a shield icon. Click a badge to open it.
When a box is too narrow for its header, badges show only their icon (hover for the name), then
the address range is left out, then the name is shortened.

A box's badges sit in a small tray under its icon: same-size cells, security first (NSG,
then route table), then identity. Past three, the last cell shows **+N**; hover it to
see the rest. A box only grows to fit the tray when it has badges.

- **Attach one** in the subnet's inspector: **Network security group** and **Route table**
  each offer *None*, an existing one (sharing it), or *New…*, which makes one in the same
  resource group. A VM's or scale set's inspector has **Network security group** for its
  network card. **Edit** opens the one attached.
- **An NSG's or route table's inspector** has its rules or routes, *Attached to* (with ✕
  to detach), **← its resource group** and **Delete**. A route table also offers **Send all
  traffic (0.0.0.0/0) to…** each Azure Firewall, which adds or repoints its default route.
- **A resource group's inspector** lists its NSGs and route tables, including any that
  aren't attached; Review notes those (`net.unattached`), since they have no effect.

## Network security group rules

Each rule has a name, allow/deny, protocol, ports and an address range:

- **Ports:** one port (`22`), a range (`8000-8100`), or `*` for any.
- **From / To:** where traffic comes from (inbound) or goes to (outbound), as a CIDR
  (`10.0.0.0/8`) or a single IP. `0.0.0.0/0` means the whole internet and is flagged.
- **Priority:** blank numbers the rules in order from 100. Azure checks rules from the
  lowest number up; the first match wins.

## Load balancers

A load balancer has one rule: a protocol and a port it forwards to the VMs it *routes to*,
on the same port. It's **public** by default, with its own public IP. Turn on **Internal**
for traffic inside your network (between tiers, or a database cluster's front): it gets
a private address in its subnet instead, either any free one or the fixed **Private IP
address** you give it. Its backends must be in the same virtual network.

## Route table routes

A route table changes where its subnets send traffic, typically through a firewall. Each
route has a name, a destination range and a next hop:

- **Destination:** the range it applies to, such as `0.0.0.0/0` (the internet) or a
  spoke's `10.2.0.0/16`. The most specific matching route wins, and a route here replaces
  Azure's own route for exactly the same range.
- **Next hop:** *Azure Firewall* (pick one from the diagram; Rubix fills in its private
  address), *Virtual appliance (IP)* (a firewall or router VM, by its fixed private IP),
  *Internet*, *Virtual network* (stay in the subnet's VNet) or *Drop*.

Connect each subnet that should use it (*uses routes from*). A VM you route through
needs a fixed **Private IP address** and **IP forwarding** turned on (both under the VM's
advanced fields); Review warns if forwarding is off. A fixed address must be inside the
VM's subnet and not one of the five Azure keeps (the first four and the last).

## Azure Firewall

An Azure Firewall sits in a subnet that Azure requires to be named `AzureFirewallSubnet`,
at least a /26, holding nothing else and with no NSG. Add that subnet to your hub
network, select it, then add the firewall. A **Basic** firewall also needs a subnet named
`AzureFirewallManagementSubnet` (at least a /26) in the same network; Rubix gives it its
own management IP. Choose **Standard** for anything with real traffic: Basic tops out at
250 Mbps.

The firewall blocks everything no rule allows. Each rule has a kind:

- **Network:** protocol (TCP, UDP, ICMP or any), from and to address ranges (`*` for
  any) and ports.
- **Application:** HTTPS or HTTP to a list of domain names, such as `*.ubuntu.com,
  packages.microsoft.com`. Use these for updates and package mirrors instead of opening
  ports to the whole internet.
- **DNAT:** forwards one port of the firewall's public IP to a private address and port,
  such as public `2222` to a VM's `10.0.1.10:22`. The VM needs a fixed private IP. Limit
  **From** to the addresses that need it; `*` opens it to the whole internet, and Review
  treats it like a public IP on the VM.

Send subnets' traffic through it with a route table whose next hop is *Azure Firewall*.
Threat intelligence (advanced) defaults to alert and deny; Basic can only alert.

## Azure Bastion

Azure Bastion lets you sign in to VMs over SSH or RDP from the Azure portal, so they need
no public IP and no port open to the internet. One Bastion serves its virtual network and,
from the Basic SKU up, the networks peered with it.

Drop **Azure Bastion** from the toolbox onto a virtual network (or anything in it), or use
**Add Bastion** in the network's inspector. Rubix adds the subnet Azure requires,
`AzureBastionSubnet`, on the first free /26, and puts the Bastion in it, as one step you
can undo. That subnet is Bastion's alone: anything else dropped or moved into it snaps
back, and Bastion goes in no other subnet. One Bastion per virtual network.

- **SKU:** *Developer* is free but only reaches its own network and has no subnet (it sits
  in the virtual network); *Basic* is the usual choice; *Standard* adds the native client
  and scaling; *Premium* adds session recording.
- **Native client** (Standard and Premium): connect with `az network bastion ssh` or
  `tunnel` from your own terminal instead of the portal.

`AzureBastionSubnet` may have an NSG, but Bastion needs specific rules in it, so Review
doesn't ask for one. If you attach one, Review checks it has every rule Azure requires
(`bas.nsg-rules`) and its **Fix** adds the missing ones.

NSG rules take an address range, an IP, `*`, or a service tag: `Internet`,
`VirtualNetwork`, `AzureLoadBalancer`, `GatewayManager` or `AzureCloud`.

## Private endpoints

A private endpoint gives a storage account or key vault an address inside your network,
so VMs reach it without going over the internet, and the service can turn public access
off. In the storage account's or key vault's inspector, **Private endpoints** › pick the
subnet (and, for storage, what it reaches: blob, file, dfs, queue, table or web) › **Add**.
Rubix adds, in one step you can undo:

- the endpoint in that subnet, named `pe-<service>-<part>`;
- the private DNS zone for that part (`privatelink.blob.core.windows.net`, …), unless the
  diagram already has it, in the endpoint's resource group;
- the zone's link to the subnet's virtual network, so VMs there resolve the service's
  usual name to the private address.

A storage account needs one endpoint per part it's used for: blobs and file shares are
separate. For a service outside the diagram, drop **Private endpoint** from the toolbox
into a subnet and give the target's Azure resource ID (advanced), then **DNS** › add the
zone in the endpoint's inspector. Zones aren't drawn; a virtual network's inspector lists
the zones linked to it.

On the canvas an endpoint is a small round icon in its subnet, with no label: hover for
its name, what it reaches and its DNS zone. The service it reaches wears a **Private**
badge (a lock) in its badge tray, whose tooltip lists its endpoints and whether public
access is off; click it to open the first endpoint. Selecting the endpoint or the service
draws a dashed line between them and outlines the endpoint's subnet; nothing else is
drawn, so the diagram stays like a reference architecture.

Set **Network access** to *Private only* on the account or vault to turn public access
off. Review warns when a private-only service has no endpoint, and when an endpoint's zone
isn't linked to its network.
