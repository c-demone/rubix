# Joining a hub

A **hub** is a network that others connect to. It holds what they share: the firewall, the VPN or ExpressRoute
gateway, the DNS. A network that joins it is a **spoke**.

## Is the hub yours?

Rubix can't tell who owns a hub, so you say. It decides what you draw and whether there's anyone to ask.

| | What to do | Who changes the hub |
|---|---|---|
| **There's no hub yet, and it's all yours** | Draw the hub as an ordinary virtual network, with an **Azure Firewall** in it, and connect your other networks to it. The [Secure HPC landing zone](templates.md) template is a complete one. | Rubix creates it, with everything else |
| **There's a hub, and it's yours** (or you have peer rights on it) | Add it as an **Existing virtual network**, and set *Peering* to **Both sides** | Rubix adds the connection. Firewall rules are yours to add |
| **Someone else owns it**, such as a platform team | Add it as an **Existing virtual network**, and leave *Peering* on **Spoke side only** | Its owner. Rubix writes [the request](#choose-who-creates-the-peering) to send them |

!!! tip "Do you need one?"
    A hub pays off when several networks share it. An Azure Firewall costs money every hour, used or not. For one
    small app, a single network with [security groups](networking.md) is usually enough.

The rest of this page is about a hub that already exists. Rubix models it as an **existing virtual network**: it reads
the network, and never creates, changes or deletes it. The one thing it can add is the hub's side of the connection,
if you choose **Both sides**.

## Add the hub

1. Open the toolbox and add **Existing virtual network**. It sits at the top level of the
   canvas, outside your resource groups, drawn with a dashed border.
2. Paste the hub's **Azure resource ID**. In the Azure portal it's on the network's
   *Properties* page, and it looks like
   `/subscriptions/<id>/resourceGroups/<group>/providers/Microsoft.Network/virtualNetworks/<name>`.
3. Enter its **address space** as its owner gives it. Rubix uses it to check that
   your networks don't overlap the hub, and to follow routes into it.
4. Connect your virtual network to it (*peered with*).

A new hub lands above your design. Fill in its **Firewall private IP** too, if it has one,
and the firewall is drawn in the hub's box.

![A web app joined to an existing hub: the hub's box above it shows its firewall, and a dotted line runs to it from the app's subnet](assets/screenshots/hub.png)
*The Web tier template behind a hub someone else owns. Its subnet's internet traffic goes to the
hub's firewall.*

## Choose who creates the peering

Azure peering has two sides, one on each network, and **traffic only flows once both
exist**. *Peering* in the inspector says who creates which side:

| Peering | Rubix creates | Use it when |
|---|---|---|
| **Spoke side only** (default) | your side | the hub's owner creates their side for you |
| **Both sides** | your side and the hub's | the hub is yours, or the identity that deploys has peer rights on it |
| **Managed elsewhere** | nothing | Azure Virtual Network Manager or a subscription-vending pipeline peers new spokes |

With **spoke side only**, Review warns that the hub side is pending
(`net.hub-side-pending`) and treats the two networks as not connected. To ask for the hub
side, select the hub and click **Copy request for the hub's owner**. The button shows
**✓ Copied** for a moment. This copies Markdown for their ticket with the [firewall rules](#ask-for-the-firewall-rules)
your design needs, and:

- the hub and spoke network IDs (the spoke's subscription is the diagram's target, or
  the selected connection's until it has been deployed);
- the spoke's address space;
- whether they need to allow forwarded traffic and gateway transit;
- the Terraform and Azure CLI command for their side.

When they confirm the hub side exists, tick **Owner has created their side**.

Turn on **Use its VPN/ExpressRoute gateway** (Advanced) when your spoke reaches
on-premises through the hub's gateway. The hub must have a gateway and allow gateway
transit on its side. Azure refuses this setting until the hub side exists. A network can
use a remote gateway through one peering only.

## What Rubix writes

- A `data "azurerm_virtual_network"` block for the hub. Plan then fails early, with a
  clear error, if the hub doesn't exist or you can't read it.
- An `azurerm` provider for the hub's subscription (`azurerm.sub_<first 8 characters>`).
  It signs in the same way as the rest of the deployment and doesn't register resource
  providers there, because you usually only have read and peer rights.
- Your side of the peering: forwarded traffic allowed, so traffic routed through the
  hub firewall gets through.
- With **Both sides**, the hub's side as well, through that provider.
- With **Managed elsewhere**, nothing for the hub at all.

Destroy only removes what Rubix created, so the hub is never touched.

## Routing through the hub firewall

With the firewall's address filled in, select the hub and click **Send all traffic through the
hub firewall**. Every subnet in the networks peered with it gets a route for `0.0.0.0/0` to that
firewall: in the route table it already has, or in a new one, `rt-to-hub`. Azure's own subnets
(for a firewall or Bastion) are left alone. One Undo takes it all back.

The route names the hub, not an address. If its owner moves the firewall, change its
address on the hub and every route follows. To route only some subnets, do it by hand: in a route
table, set a route's next hop to **Firewall** and pick the hub's.

Things Review and the inspector tell you afterwards:

- **Replies don't go back the way requests came in.** A public load balancer or public IP stops
  working for a subnet routed this way: requests arrive directly and the replies leave through the
  firewall, which drops them. Make the load balancer internal, and publish the app through the hub.
- **A NAT gateway isn't used any more.** The route to the firewall wins. Remove the gateway if
  nothing else needs it.

[Check connectivity](network-model.md#check-connectivity-from-the-canvas) follows the traffic to the
hub and answers **Up to the hub's firewall**. Rubix can't see that firewall's rules, so it doesn't
say whether they let the traffic out.

## Ask for the firewall rules

Once a subnet's traffic goes through the hub firewall, **Copy request for the hub's owner** also
lists what it has to allow, with the source range, destination, port and reason for each:

| Rubix sees | It asks for |
|---|---|
| Linux VMs | their distribution's update servers (Ubuntu, Debian, Red Hat) |
| Windows VMs | Windows Update (an Azure Firewall FQDN tag) and Windows activation |
| Sign-in with Microsoft Entra ID | the sign-in addresses Microsoft lists for the VM |
| A storage account or key vault used without a private endpoint | its address, unless the subnet has a service endpoint for it |
| Internal load balancers | a way in, if other networks use them through the firewall |

VMs with an image of your own aren't covered: Rubix doesn't know where it gets its updates. Nor
are the addresses your own software calls. Add those to **Also ask the firewall to allow**
(Advanced), one per line: a domain such as `github.com` (HTTPS), or an address with a port such as
`10.0.2.5:1433`.

It's a request to talk through with the hub's owner, not a promise that nothing is missing.

## Shared private DNS

A private endpoint is found through a private DNS zone, such as
`privatelink.blob.core.windows.net`. Most organisations keep one set of those zones with the hub,
and an endpoint has to be registered there for everyone else to find it. By default Rubix makes
zones of its own, which only your network uses.

To use the organisation's, select the hub and open **Advanced**:

- **Shared private DNS zones**: the ID of the resource group that holds them.
- **Azure Policy registers endpoints**: tick it if their policy adds new endpoints to the zones.
  Rubix then leaves the registration to it.
- **DNS servers for spokes**: their DNS resolver's address, if spokes use one.

Then click **Use the hub's DNS**. Your endpoints use the shared zones, Rubix stops making its own, and
your networks get those DNS servers. Endpoints you add later use the shared zones from the start.

**Copy request for the hub's owner** then asks for what the zones need: rights for whoever deploys
to register endpoints (*Private DNS Zone Contributor*, or a role with
`Microsoft.Network/privateDnsZones/join/action`), unless a policy does it, and the zones linked to
your network, unless you use their DNS servers.

If the diagram is already deployed, Plan shows the zones Rubix made being removed. Names resolve again
once the shared zones are linked, so agree the moment with the hub's owner.

## Virtual WAN

If your organisation's hub is an Azure **Virtual WAN** hub, paste its ID instead of a virtual
network's: it has `/virtualHubs/` in it. Rubix then follows how Virtual WAN works:

- **One connection, held by the hub.** Your network has no side of its own. By default its owner
  makes the connection: Rubix creates nothing for it, needs no rights on the hub, and **Copy request
  for the hub's owner** has the Terraform and Azure CLI command for them. If you have rights on the
  hub, set *Connection* to **Rubix** and Rubix creates it.
- **The hub gives out the route to its firewall.** In a *secured* hub with an internet routing policy,
  tick **Its firewall takes internet traffic**. Your subnets then need no route table, and the request
  asks for *Enable internet security* on the connection. If you do have a route table, leave *Propagate
  gateway routes* on (Rubix does), or the hub's routes won't arrive.
- **Remove the NAT gateway** from subnets that should use the hub's firewall, so there's one way out.
  Until you do, Rubix shows them going out their own way.
- **Networks on the same hub can reach each other** unless the hub's routing or firewall says
  otherwise. Rubix can't see either, so Check connectivity answers **Up to the hub**.

Give the hub's address range as its *Address space*. The firewall rules and shared DNS above work the
same way.

## Permissions

A Virtual WAN connection needs rights on the hub, and peer rights on your network for whoever
makes it. Both sides of a peering need *Microsoft.Network/virtualNetworks/peer/action* on the
remote network (Network Contributor includes it). For **Spoke side only**, ask the
hub's owner for read and peer rights on the hub, or for a custom role with just those.
