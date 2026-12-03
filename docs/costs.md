# Cost estimates

The top bar shows what the diagram would cost per month on Azure, and updates as you
edit. Click the amount for the breakdown: one line per resource, most expensive first.
Click a line to find its box on the canvas.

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
| File share | Premium: provisioned size × price per GB. Standard: billed by use |
| Azure Managed Lustre | Capacity × the tier's price per GiB. Usually the biggest storage line: 16 TiB is 16,384 GiB |
| Storage account | Billed by use (data stored and operations), so it's listed but not added up |
| Resource group, VNet, subnet, NSG, route table | Free |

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

The price list is the only service rubixd contacts for estimates. It sends the region, VM
size and similar query terms, never your diagram, subscription or credentials.
