# Cost estimates

The top bar shows what the diagram would cost per month on Azure, and updates as you
edit. Click the amount for the breakdown: one line per resource, most expensive first.
Click a line to find its box on the canvas.

The **Costs** page (the bar chart on the left rail) has the same estimate for the open diagram,
by category and by resource, with its budget.

## Actual costs

Once a diagram is deployed, the Costs page also shows what Azure has billed for it:

- **This month so far**, and last month's total.
- **On course for:** this month's total if the last week's daily pace holds. When nothing has been
  billed for a few days (you destroyed it), it stays at what was billed.
- **Daily spend** for the last 30 days. The latest day is paler, because Azure is still adding to it.
- **Each resource**, beside its estimate. A VM includes its OS disk and public IP. Anything else in
  the diagram's resource groups, such as nodes CycleCloud started, is listed as not on the diagram.

The figures come from [Azure Cost Management](https://learn.microsoft.com/azure/cost-management-billing/costs/overview-cost-management),
in your subscription's billing currency, and are asked for with the diagram's connection. Rubix
only reads them.

| | |
|---|---|
| **Access** | **Reader** or **Cost Management Reader** on the subscription. With access to the resource groups only, Rubix asks for each one instead, but then can't see groups that have been deleted. On an Enterprise Agreement, an administrator must also turn on *AO view charges*. |
| **Delay** | Azure usually takes up to a day to show new charges. |
| **How often** | Rubix keeps an answer for an hour, because Azure limits how often it can be asked. **Refresh** asks again. |
| **Which design** | The one last deployed from this computer. If the diagram's state is [shared](state.md), the open diagram, since a colleague may have deployed it. A diagram that was never deployed isn't asked about. |

In demo mode the billed figures are made up, and the page says so.

## Budgets

Each diagram can have a **monthly budget**. Open the cost breakdown and choose **Set
budget**:

- **Amount and currency.** Use your subscription's billing currency: Azure measures
  budgets in it.
- **Alert emails** (optional). With at least one, Deploy also creates an **Azure budget**
  that emails them at 80% and 100% of actual spend, and, if you tick it, when the month
  is forecast to go over. Without an email, Rubix warns in the app only.

In Rubix, the amount in the top bar turns amber at 80% of the budget and red over it.
Review adds `cost.near-budget` or `cost.over-budget`, and Deploy asks before deploying a
diagram whose estimate is over budget. The budget is saved in the diagram
(`metadata.budget`) and can be undone like any edit.

The Azure budget covers everything the diagram deploys:

| Diagram | Azure budget |
|---|---|
| One resource group | a budget on that resource group (`azurerm_consumption_budget_resource_group`) |
| Several resource groups | one budget on the subscription, filtered to those resource groups (`azurerm_consumption_budget_subscription`) |

It's named `rubix-<diagram name>` and starts with the month it's first deployed. The
identity that deploys needs to be able to create budgets there: Contributor (or Cost
Management Contributor) on the resource group, or on the subscription for diagrams
with several resource groups.

The estimate is list prices; Azure's alerts are on actual spend, which includes
usage-based charges the estimate leaves out.

## Where the prices come from

Rubix reads Azure's public [retail price list](https://learn.microsoft.com/rest/api/cost-management/retail-prices/azure-retail-prices),
which needs no account or sign-in, in the currency chosen in **Settings** (CAD or USD).

| Resource | Priced as |
|---|---|
| Virtual machine | Pay-as-you-go price of its size (Linux or Windows) × 730 hours, plus its OS disk and its public IP if it has one |
| VM scale set | Instances × (the size's hourly price × 730 + an OS disk). Spot uses Azure's Spot price today, which moves with demand |
| Managed disk | Its tier per month. Azure bills the smallest tier the size fits in: a 200 GB Premium SSD is billed as P15 (256 GB) |
| Load balancer | Standard: the hourly charge for the first five rules, plus its public IP (internal ones have none) |
| NAT gateway | Its hourly charge, plus its public IP |
| Azure Firewall | The tier's hourly deployment charge, plus its public IP (two for Basic). Usually the biggest networking line in a design |
| Azure Bastion | The SKU's hourly charge, plus its public IP. Developer has no charge |
| Private endpoint | Its hourly charge (data processed is billed by use). Private DNS zones are billed by use: cents a month |
| File share | Premium: provisioned size × price per GB. Standard: billed by use |
| Azure Managed Lustre | Capacity × the tier's price per GiB. Usually the biggest storage line: 16 TiB is 16,384 GiB |
| Storage account | Billed by use (data stored and operations), so it's listed but not added up |
| Key vault | Billed by operations (and per HSM key on Premium), with no monthly fee: listed but not added up |
| Resource group, VNet, subnet, NSG, route table, managed identity, custom role | Free |

The estimate is **list price**: no discounts, reservations, savings plans or tax.
Charges that depend on use (data stored, data processed by a load balancer, NAT gateway or firewall, traffic over VNet peering, disk
operations, outbound traffic) aren't included. Ultra disks are priced by provisioned
performance and aren't estimated yet; they show as *no price*.

## Caching and working offline

Prices are cached on your computer for a week, so editing doesn't query Azure on every
change. If Azure can't be reached, Rubix uses the cached prices and marks the estimate
with `*`; the breakdown says which prices are older. With no cache and no connection,
the amount shows `—` until Azure can be reached.

| Setting | Effect |
|---|---|
| `RUBIX_NO_PRICE_LOOKUP=1` | rubixd never contacts the price list, for machines that mustn't call out. Cached prices are still used. |
| `RUBIX_PRICE_URL=https://…` | Use a mirror or proxy of the price list instead of `prices.azure.com`. |
| `RUBIX_ARM_URL=https://…` | Azure Resource Manager for VM size, disk and region lookups and actual costs, for another Azure cloud (`https://management.usgovcloudapi.net`) or a fake one in tests. |

## Checking the price names

Rubix finds each price by its name in Azure's price list (a service, a SKU and a meter
such as `Standard Deployment`). Azure renames meters now and then, and a renamed meter
shows as *no price*. To check every name at once:

```sh
make price-check                                   # canadacentral, CAD
make price-check ARGS="-region eastus -currency USD"
```

It prices one of each resource Rubix knows (Linux and Windows VMs, a Spot scale set,
each disk family, public and internal load balancers, a NAT gateway, each firewall tier,
a premium file share and each Lustre tier) against the live price list. It reads the
public price list only: no account, nothing deployed, nothing cached. For anything not
fully priced it prints what the price list has for that service (service, product, SKU,
meter, unit, price and region), so the right name can be read off and fixed in
`backend/pricing/estimate.go`. When the service name finds nothing it searches product
names in the region, then in every region: some services aren't priced per region (load
balancers and NAT gateways are listed under `Global`, or `US Gov` for US Government
regions). It exits 0 when everything is priced, 1 when something
isn't and 2 when the price list can't be reached.

The price list is the only service rubixd contacts for estimates. It sends the region, VM
size and similar query terms, never your diagram, subscription or credentials.
