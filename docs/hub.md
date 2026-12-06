# Connecting to your organisation's hub

In most organisations a new environment is a **spoke**: it lives in a subscription the
platform team handed out and joins a **hub** network they own, which holds the firewall,
the VPN or ExpressRoute gateway and the shared DNS. You can't change the hub, but your
spoke has to be peered with it.

Rubix models the hub as an **existing virtual network**: a network it reads but never
creates, changes or deletes.

## Add the hub

1. Open the toolbox and add **Existing virtual network**. It sits at the top level of the
   canvas, outside your resource groups, drawn with a dashed border.
2. Paste the hub's **Azure resource ID**. In the Azure portal it's on the network's
   *Properties* page, and it looks like
   `/subscriptions/<id>/resourceGroups/<group>/providers/Microsoft.Network/virtualNetworks/<name>`.
3. Enter its **address space** as the platform team gives it. Rubix uses it to check that
   your networks don't overlap the hub, and to follow routes into it.
4. Connect your virtual network to it (*peered with*).

## Choose who creates the peering

Azure peering has two sides, one on each network, and **traffic only flows once both
exist**. *Peering* in the inspector says who creates which side:

| Peering | Rubix creates | Use it when |
|---|---|---|
| **Spoke side only** (default) | your side | the platform team creates the hub side for you |
| **Both sides** | your side and the hub's | the identity that deploys has peer rights on the hub |
| **Managed elsewhere** | nothing | Azure Virtual Network Manager or a subscription-vending pipeline peers new spokes |

With **spoke side only**, Review warns that the hub side is pending
(`net.hub-side-pending`) and treats the two networks as not connected. To ask for the hub
side, select the hub and click **Copy request for the platform team**. The button shows
**✓ Copied** for a moment. This copies Markdown for their ticket with:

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

Send your spoke's internet traffic to the hub firewall with a route table: `0.0.0.0/0` →
*Virtual appliance* → the firewall's private IP. Rubix follows that traffic as far as the
hub. Reachability answers say the traffic enters the existing network, which Rubix doesn't
model, and Review's egress answers name the hub. Rubix can't see the hub firewall's rules,
so it doesn't claim the traffic gets out.

## Permissions

Both sides of a peering need *Microsoft.Network/virtualNetworks/peer/action* on the
remote network (Network Contributor includes it). For **Spoke side only**, ask the
platform team for read and peer rights on the hub, or for a custom role with just those.
