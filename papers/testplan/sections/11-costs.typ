// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("coin", [What it costs])

#lead[Everything before the live sessions costs nothing. The six live sessions together come
to about CA\$12, and more than half of that is the 90-minute landing-zone session with its
Azure Firewall. The
rest of this section shows the arithmetic, so it can be redone when prices move.]

#fig("sessions", [The live sessions, cheapest first. Session 0 is R7's free deploy of a network with no paid resources.])

== Prices used

#table(
  columns: (1.6fr, auto, auto, 1.6fr),
  [Item, Canada Central unless noted], [USD/h], [CAD/h], [Source, as read on 22 Dec 2026],
  [`B1s` VM, Linux], [0.012], [0.017], [devzero.io; azurespeed.com lists 0.0116],
  [`B2s` VM, Linux], [0.046], [0.066], [devzero.io; azurespeed.com lists 0.0464],
  [`B4ms` VM, Linux], [0.185], [0.27], [devzero.io],
  [`D2s_v5` VM, Linux], [0.107], [0.15], [devzero.io; Spot 0.035 (CA\$0.05)],
  [`D4s_v5` VM, Linux], [0.214], [0.31], [devzero.io; Spot 0.069],
  [`D8s_v5` VM, Linux], [0.428], [0.62], [devzero.io; Spot 0.150],
  [Azure Bastion Standard (2 instances)], [0.29], [0.42], [leanopstech.com, East US list price, May 2026; Developer free, Basic 0.19],
  [Azure Firewall Standard], [1.25], [1.80], [leanopstech.com, East US, Nov 2026; plus 0.016 per GB processed],
  [NAT gateway], [0.045], [0.065], [Not confirmed today: Microsoft's page loads it by script. Same figure as Rubix's own price tests; plus 0.045 per GB],
  [Standard public IP], [0.005], [0.007], [leanopstech.com],
  [Standard load balancer, first 5 rules], [0.025], [0.036], [apis.io Azure networking plans; plus 0.005 per GB],
  [Private endpoint], [0.01], [0.014], [apis.io; plus 0.01 per GB],
  [Private DNS zone], [0.50/mo], [0.72/mo], [apis.io; a few cents a day at most],
)

Exchange rate: 1.4426 CAD per USD, the Bank of Canada rate for 18 December 2026, the same
rate the LUX test plan uses. Storage, Key Vault operations and Log Analytics (a few MB per
session, with a 1 GB daily cap in the test diagrams) come to cents and are covered by the
15% added to each session below, with OS disks and rounding.

#callout(kind: "note", title: [Why third-party prices])[
  Azure's price list API and the Bank of Canada site couldn't be reached from where this plan
  was written, and Microsoft's pricing pages fill their numbers in by script. Rubix's cost
  pill reads Azure's list directly, so R1 compares it with this table before any session,
  and the cost pill is the number to trust on the day.
]

== Each live session

#block(breakable: false)[
#table(
  columns: (auto, 2.2fr, auto, auto),
  [Session], [What is rented, and for how long], [USD], [CAD],
  [0 · R7], [Resource groups, VNets, subnets, NSGs and a route table: no charge], [0.00], [0.00],
  [A · R11], [02 and 03 for 2 h each (B1s, NAT and its IP; 03 adds an endpoint), 04 for 1 h, 06 for 1 h], [0.39], [0.56],
  [B · R12], [09 for 1 h: Bastion Standard and its IP, a B1s, NAT], [0.41], [0.59],
  [C · R13], [Two state templates (storage, key vaults, a workspace) and test diagrams with a blob account and a share, for an evening: storage and key operations], [≈ 0.35], [≈ 0.50],
  [D · R14], [The web app for 2 h (two B2s, load balancer, NAT, two endpoints); image VMs for 1 h; a 1-instance scale set and NAT for 1 h], [0.54], [0.78],
  [E · R15], [The landing zone as shipped for 1.5 h: firewall, Bastion, B2s, B4ms, two `D8s_v5` in the scale set, two endpoints], [4.58], [6.61],
  [F · R16], [CycleCloud for 2.5 h (`D4s_v5` server, Bastion, NAT, endpoint); a `D2s_v5` scheduler for 1.5 h; two `D2s_v5` Spot nodes for 1 h], [1.90], [2.74],
  [*All six*], [], [*8.17*], [*11.78*],
)
]

Each line is the hourly prices above, times the hours, plus 15%. Session C is an estimate,
because its cost is storage and key operations rather than hours.

== Cheaper still, if you want

#table(
  columns: (1.4fr, 1.6fr, auto),
  [Change], [What it gives up], [Saves],
  [R15 with the scale set at 1 instance (in a dev copy)], [The template exactly as shipped; the network checks are the same], [≈ CA\$1.05],
  [R15 with Firewall Basic instead of Standard], [Too much: the template asks for Standard, and the test is of the template], [not suggested],
  [R16's server as Spot], [CycleCloud on an evictable server mid-test; an eviction voids the session], [≈ CA\$0.60],
  [Skip R16 and mark the template *preview* for v1.0], [The one live check of the CycleCloud template before release], [≈ CA\$2.75],
)

== Guards against a surprise bill

#cards(columns: 2,
  ("coin", [A budget on the subscription], [CA\$30 a month, with email alerts at 50% and 100% (Cost Management › Budgets). The real-test README's hard ceiling is US\$20, about CA\$29. Rubix's own budgets cover one diagram; this one covers everything.]),
  ("bolt", [A timer for the dear ones], [Sessions B, E and F start a phone timer when Deploy starts: 50 minutes for B, 80 for E, two hours for F. When it rings, Destroy, whatever is left unchecked.]),
  ("eye", [A sweep at the end of each session], [`az group list --query "[].name" -o tsv` should list no test group. Anything left is deleted in the portal and noted as an issue against Destroy.]),
  ("lock", [No surprises from the kit], [The real-test README rules out Azure Firewall, Azure Managed Lustre, Bastion Premium and GPU or HPC sizes in the small sessions. Only R15 uses the firewall, on purpose, on its own.]),
)
