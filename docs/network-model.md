# Network model

The network model (`backend/netmodel`) works out, from the diagram alone, what Azure
would do with network traffic: which NSG rule decides a flow, which route it takes, how a
VM reaches the internet and what the internet can reach. It needs no Azure account and
deploys nothing. The Review rules are built on it, for example
`reachable("internet", vm, 22)`.

## What it answers

| Question | Function | Example answer |
|---|---|---|
| Can A reach B on a port? | `Reachable(src, dst, port, proto)` | *denied: nsg-mgmt rule no-b (120) blocks it arriving at vm-a*, with the path and the deciding rule |
| What can the internet reach? | `ExposedToInternet()` | *vm-web-1 tcp/80 via lb-web (nsg-app rule http)* |
| Which rules filter this VM? | `EffectiveRules(vm)` | custom rules by priority, then Azure's defaults |
| Which routes does it use? | `EffectiveRoutes(vm)` | `10.20.0.0/16 → VnetLocal`, `10.21.0.0/16 → VNetPeering`, `0.0.0.0/0 → VirtualAppliance 10.0.1.4 (rt-spokes/internet)`, … |
| How does it reach the internet? | `EgressIP(vm)` | through a virtual appliance, not at all (a `None` route), its subnet's NAT gateway, its own public IP, or Azure's default outbound access |
| Would Azure reject the network? | `Problems()` | subnet outside its VNet, overlapping subnets, two NSGs on one network interface, clashing or out-of-range rule priorities, two NAT gateways on a subnet, Basic public IPs or load balancers in a NAT gateway's subnet, two route tables on a subnet, load balancer backends in another VNet, peered VNets whose address spaces overlap |

`src` is a VM or `internet`; `dst` is a VM, a load balancer or `internet`.

`Problems()` feeds `POST /validate`, so these show up in the inspector as you edit, on
the field to fix. The compiler also refuses to build a diagram that has them.

## Check connectivity from the canvas

Right-click a virtual machine, scale set, Lustre file system or load balancer and choose
**Check connectivity…**. A small panel opens at the canvas's top-left:

- **From** and **To** pick the two ends. Either can be *The internet*. A load balancer can only
  be a destination, so starting from one checks traffic from the internet to it. **⇄** swaps the ends.
- **Protocol** and **Port**: TCP, UDP, ICMP (ping, no port) or any. Port 0 means any port.

The answer says whether the traffic **gets through** or is **blocked**, with the reason in one
sentence, the NSG rule that settled it, and the Azure Firewall and DNAT rule it went through, if any.
The path is drawn over the canvas: each box on the way is outlined and numbered, joined by a moving
dashed line, green when the traffic arrives and red up to the box where it stops.

The panel stays open while you edit and checks again after each change, so you can fix an NSG
rule and watch the line turn green. **Esc** or **✕** closes it.

It answers from the design alone, the same way Review's network rules do. Nothing is deployed and
nothing is asked of Azure, so it works in demo mode and before you've signed in.

The same question is available to scripts as `POST /connectivity` on rubixd:

```json
{ "diagram": { "...": "the .rbx diagram" }, "source": "vm-c1", "target": "vm-login", "port": 22, "protocol": "tcp" }
```

```json
{ "allowed": true, "reason": "…", "rule": "nsg-mgmt rule ssh (100)",
  "path": [ { "id": "vm-c1", "name": "vm-c1", "note": "out: default rule AllowVnetOutBound (65000)" },
            { "id": "vm-login", "name": "vm-login" } ] }
```

## How it decides

- **NSG rules** are taken from `netmodel.CustomRules`, the same function the compiler
  uses to write them, so what is checked is exactly what is deployed. Azure evaluates
  rules by priority and stops at the first match; after the custom rules come Azure's
  defaults (`AllowVnetInBound`, `AllowAzureLoadBalancerInBound`, `DenyAllInBound`, and
  the outbound equivalents).
- **Subnet and VM NSGs.** An NSG can protect a subnet, a VM's network interface, or both.
  Inbound traffic is checked by the subnet's NSG first, then the VM's; outbound the other
  way round. Both must allow it. Traffic between VMs in the same subnet is filtered too.
- **No NSG** on a VM or its subnet means nothing is filtered, except that a **Standard**
  public IP or load balancer (the default) blocks inbound traffic unless an NSG allows
  it. A **Basic** one lets everything in.
- **Addresses.** A VM's private IP is assigned at deploy time, so the model treats it as
  "somewhere in its subnet": a rule matches a VM only if its prefix covers the whole
  subnet. *The internet* is any public address, so only a rule for all addresses
  (`*`, `0.0.0.0/0`, `Internet`) opens a port to it; a rule for one public range
  (`203.0.113.0/24`) lets that range in without counting as internet exposure.
  Note that `0.0.0.0/0` also covers addresses inside the VNet.
- **Service tags:** `Internet`, `VirtualNetwork` (the VM's own VNet address space and those
  of the VNets peered with it) and `AzureLoadBalancer`.
- **Routes** are Azure's system routes: the VNet's address space to `VnetLocal`,
  `0.0.0.0/0` to `Internet`, and the private ranges outside the VNet (`10/8`,
  `172.16/12`, `192.168/16`, `100.64/10`) to `None`, so two VNets without peering can't
  talk privately. The longest matching prefix wins.
- **Route tables** add user routes on top. A user route for exactly the same range as a
  system route replaces it (so `0.0.0.0/0 → VirtualAppliance` sends internet traffic to a
  firewall). Next hops: `VirtualAppliance` (an IP address), `Internet`, `VnetLocal`
  (only within the subnet's own VNet) and `None` (dropped).
- **Virtual appliances.** A route to an appliance is followed when a VM in the diagram has
  that fixed private IP, in the same VNet or one peered with it. Its NSGs must let the
  flow in and out, and it must have IP forwarding on; then the flow continues by the
  appliance's own subnet routes, keeping the original source address, so the destination's
  NSGs see where it really came from. A route to an address no VM has stops the
  answer with *Rubix can't follow it*; a route that comes back to the same appliance is
  reported as a routing loop. Peerings allow forwarded traffic, so a hub firewall can
  route spoke to spoke.
- **Azure Firewall** is a virtual appliance at its subnet's fifth address (the first one
  Azure doesn't keep), which routes can name directly. Instead of NSGs it applies its own
  rules and denies everything they don't allow: network rules by protocol, source,
  destination and port; application rules for HTTP(S) to the internet on 80/443 (Rubix
  can't resolve domain names, so it reports *allowed to the listed domains only*).
  Internet traffic that passes it leaves from the firewall's public IP. **DNAT** rules
  open to every address count as ways in from the internet: they forward a public port to
  a VM's fixed address, and Azure also translates the source to the firewall's private
  address, so the VM's NSGs see the firewall, not the internet. A DNAT rule for one public
  range lets that range in without counting as internet exposure, the same as an NSG rule.
- **Peering.** A *peered with* connection between two VNets peers them both ways: the
  compiler writes a peering on each VNet, and each gets a `VNetPeering` route to the
  other's address space. Peering isn't transitive: if spokes A and B are both peered with
  a hub, A and B still can't reach each other privately, and the reason says so, unless
  a route table sends that traffic through a firewall in the hub.
  Peered VNets can't have overlapping address spaces.
- **Existing networks** (a hub someone else owns, see
  [Connecting to your organisation's hub](hub.md)) are address spaces with nothing
  inside them. A peering with one counts as connected only when both sides exist: Rubix
  creates both, someone else manages the peering, or the owner has confirmed their side.
  Until then there's no `VNetPeering` route to it. Overlaps are still checked, because
  Azure refuses the peering. A route whose next hop is an address in a connected existing
  network (the hub firewall) is followed into it. The answer is then **Up to the hub's
  firewall**: not allowed and not blocked, because its rules belong to someone else.
  A connected **Virtual WAN hub** also teaches its networks routes to each other, and to the internet
  when it's secured. Those answers are **Up to the hub** too.
- **Load balancers** (as Rubix deploys them today): one frontend, one rule where the
  frontend port equals the backend port (default TCP 80), and the backends they *route
  to*. A load balancer forwards only that port, whatever the NSG allows. A **public** one
  has a public IP and counts as a way in from the internet. An **internal** one has a
  private address in its subnet (fixed with *Private IP address*, or any address in the
  subnet): VMs reach it by their routes (directly, over peering or through a firewall),
  the internet can't, and it keeps the client's address, so the backends' NSGs see the
  VM that sent the traffic. Backends must be in the load balancer's own VNet.
- **Scale sets** count as one VM standing for all their instances: same subnet, NSGs,
  routes and egress. Reachability and exposure answers use the scale set's name.
- **Managed Lustre** counts as one host in its subnet (its servers), so Review can check
  that clients reach it on TCP 988 and 1019-1023 and that it reaches them back.
- **Egress.** A route table's `0.0.0.0/0` route comes first: through a virtual appliance
  (whose own way out is then used) or `None` (no internet). Otherwise traffic leaves through its subnet's NAT gateway if
  the subnet *sends outbound traffic through* one; otherwise through the VM's own public
  IP; otherwise through Azure's default outbound access. A NAT gateway takes over
  outbound traffic even for a VM with a public IP, which still accepts inbound traffic.
  Virtual networks created after March 31, 2026 (API version 2025-07-01) have private
  subnets by default, with no default outbound access, so the built-in rule
  `net.default-outbound` flags VMs that rely on it.
- **Asymmetric routing.** Azure applies the `0.0.0.0/0` route to replies too. When the
  internet reaches a VM on its own public IP or a public load balancer but that route
  goes through a firewall or appliance (or `None`), the replies leave a different way
  and are usually dropped. Review warns (`net.asymmetric-routing`). The exposure finding
  still lists the way in, because the NSG allows it. A firewall DNAT rule isn't affected:
  the firewall translates the source, so the replies come back through it.

## Coverage and known gaps

| Area | Covered | Not yet |
|---|---|---|
| VNets, subnets | Address spaces, subnet inside VNet, overlaps, overlap between peered VNets | — |
| NSGs | Subnet and NIC NSGs (both checked, in Azure's order), priorities, defaults, service tags, port ranges | Application security groups; service tags beyond the three above |
| Routes | System routes, VNet peering (not transitive), route tables, virtual appliances (VMs with IP forwarding), Azure Firewall (network, application and DNAT rules) | Gateway routes and BGP (no VPN or ExpressRoute gateways yet); source NAT on a VM appliance; firewall IP groups, deny rules and rule collection priorities |
| Egress | Route table `0.0.0.0/0` (Azure Firewall, appliance or `None`), NAT gateway, VM public IP, default outbound access | Outbound rules on a load balancer. Asymmetric routing is flagged as a warning, but exposure still counts the way in |
| Load balancers | Public and internal, one frontend and rule | Several rules, NAT rules, HA ports; routes that point at an internal load balancer (firewall VMs behind it) aren't followed yet |
| Private access | n/a | Private endpoints, private DNS, service public-access flags. Review checks that they're set up, but reachability answers don't follow them yet |
| Calibration | n/a | Checking the model against Network Watcher on test deploys |

## Tests

- `backend/netmodel/netmodel_test.go`: rule numbering (matches the compiler), reachability
  in and between VNets and from the internet, paths and deciding rules, Standard vs Basic
  without an NSG, load balancers, exposure port ranges, routes, egress and every
  `Problems` check.
- Property tests: overlap detection matches brute force; removing an allow rule never
  opens a flow; a deny at a lower priority number always beats a matching allow;
  `ExposedToInternet` agrees port by port with `Reachable`.
- `backend/templates/connectivity_test.go`: what each shipped template lets through, for
  example *internet → vm-login:22 denied* and *compute → controller:6817 allowed* in the
  HPC template. Every template must have a case, so a template change that opens or
  closes a path has to be acknowledged in the test.
