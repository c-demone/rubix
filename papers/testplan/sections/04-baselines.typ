// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("eye", [Baselines: what Azure says])

#lead[Rubix shows you a picture of your infrastructure, a price and a Plan. Each one can be
checked against something Azure reports itself, for free. A test that compares Rubix only
with Rubix proves little; these comparisons are what make a pass mean something.]

#table(
  columns: (1fr, 1.4fr, 1.2fr, auto),
  [Rubix says], [Azure's own answer], [Rule], [Used in],
  [What a Deploy created], [`az resource list -g <group> -o table`], [Exactly the diagram's resources, no more, no fewer #proposed], [R7, R11],
  [That Destroy removed everything], [`az group exists -n <group>` prints `false`], [Every time #decided], [R7, R11 to R16],
  [Check connectivity: allowed or blocked], [`nc -zv <ip> <port>` (or `curl`) from the source VM], [Same answer for every pair tried #proposed], [R4, R11, R15],
  [The terminal reaches the VM], [`az network bastion ssh` from the Mac], [Both reach it, or both fail with the same cause #proposed], [R12],
  [The cost pill's hourly total], [Cost Management, by resource group, the next day], [Within 25% or CA\$0.05, whichever is larger #proposed], [R11, R14],
  [The prices in this booklet], [The cost pill, which reads Azure's own list], [Within 10%, or the booklet is corrected #proposed], [R1],
  [Tags on resources], [Portal › the resource › Tags], [Diagram, group and resource tags as set; the resource's own wins #decided], [R11],
  [A private endpoint works], [`nslookup <name>` from a VM returns a 10.x address], [Every endpoint #decided], [R11, R15],
)

They need no extra tools: the Azure CLI, `nc` and `curl` on the test VMs, and Cost Management.

#callout(kind: "note", title: [Cost Management lags])[
  Costs appear in Cost Management several hours after use, sometimes the next day. Compare
  them the morning after a session, not the same evening, and compare by resource group so
  other spending on the subscription doesn't blur the number.
]
