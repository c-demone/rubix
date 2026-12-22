// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

== Access, networks and Review

Three tests on the parts of Rubix that keep a design safe: who can reach what, which
network paths exist, and what Review flags before anything is deployed. All three run free
in demo mode; R11 and R15 later check the same answers against Azure.

#rtest("R3", [Identity and access], tiers: ("desk",), cost: "free",
  question: [Do managed identities, grants, custom roles, Entra principals and Entra sign-in to VMs and scale sets produce the role assignments the diagram shows?],
  pass: [Every R3 box ticked; each grant drawn on the canvas appears in the Plan as one `azurerm_role_assignment` with the role named in the inspector.],
)[
  #part("Why")[A wrong role assignment is either a security hole (Owner on a workload) or a
  broken app (a VM that can't read its storage). Both look fine on the canvas.]
  #part("Setup")[Demo mode with the demo directory; a VM, a scale set, a storage account with
  a share, a key vault, a Windows VM, and Lustre for the Blob-integration roles.]
]

#rtest("R4", [Private networks and connectivity], tiers: ("desk",), cost: "free",
  question: [Do Bastion placement, private endpoints with their DNS zones, and Check connectivity give answers that match how Azure networking behaves?],
  pass: [Every R4 box ticked; Check connectivity's answers on the HPC cluster template match the NSG rules read by hand; R11 and R15 confirm them with `nc` from real VMs.],
)[
  #part("Why")[Check connectivity is the feature people will trust instead of reading NSG
  rules, and the Assistant relies on it to check its own drafts. A wrong "allowed" is worse
  than no answer.]
  #part("Setup")[Demo mode; the HPC cluster template; a VNet for Bastion; a storage account
  and a key vault for endpoints; a VM with Bastion Standard for the simulated terminal.]
]

#rtest("R5", [Review, rules, tags and costs], tiers: ("desk",), cost: "free",
  question: [Do Review, rule packs, required tags, budgets, the azurerm 4 defaults and the pick lists flag what they should and nothing else?],
  pass: [Every R5 box ticked; `rubixd rules check` exits 0 on the example pack and 1 on a broken one; no finding appears that its rule doesn't explain.],
)[
  #part("Why")[Institution packs are how Rubix will be used at work: an administrator drops a
  pack in a folder and every diagram is held to it. A pack that silently fails to load is a
  rule nobody is checking.]
  #part("Setup")[Demo mode; `examples/packs/contoso-standards.yaml` and a copy with a broken
  expression; the institution folder for your OS (`/Library/Application Support/Rubix/packs`
  on macOS, or `RUBIX_PACKS_DIR`).]
]
