---
name: rubix
description: Read, check and propose changes to Rubix diagrams (Azure infrastructure designs, .rbx files) through the Rubix MCP server. Use when the user mentions Rubix, a .rbx file, or asks to design, review or change Azure infrastructure they keep in Rubix.
---

# Working with Rubix

Rubix designs Azure infrastructure as a diagram and compiles it to OpenTofu/Terraform. The
`rubix` MCP server (`rubixd mcp`) gives you its own checks. Use them instead of guessing.

## The format, in brief

A diagram (`.rbx`) is JSON: `metadata` (id, name, region, environment), `resources` and `edges`.

- A **resource** has `id` (stable, unique), `type` (such as `compute.virtual_machine`), `name`
  (the Azure name), `properties` (what only Azure has is under `properties.azure`), `container_id` (the virtual network or subnet it sits in), `resource_group`
  (the id of the group it deploys into) and `canvas` {x, y}, relative to its container.
- A resource group isn't a container. A resource outside a network must name its `resource_group`;
  one inside follows its network's unless it names its own. Subnets are always in their network's.
- An **edge** is a relationship: `source`, `target`, `relationship` (such as `belongs_to`,
  `deployed_in`, `protected_by`), sometimes with `properties`.
- Containment is drawn and stated: a subnet has `container_id: "vnet"` *and* a `belongs_to`
  edge to it.

Call `describe_ir` once for every type, field, allowed value and relationship. Don't invent
fields: anything `describe_ir` doesn't list is rejected.

## How to work

1. **Read first.** Use `open_diagram` for what the user has open in Rubix (unsaved edits
   included), `read_diagram` for a quick summary, or pass `path` for a file.
2. **Check with Rubix.** `validate` lists blocking problems. `review` gives the same findings
   as the app's Review panel, with the user's own rule packs. `check_connectivity` answers "can
   A reach B on port N" and names the NSG rule that decides it. Quote these answers rather than
   reasoning about NSGs yourself.
3. **Propose, don't apply.** To change the design, edit the JSON from `open_diagram` and call
   `propose_change` with the **whole** diagram and a one- or two-sentence summary.
   - Keep `metadata.id` and every unchanged resource's `id`.
   - Give new resources a `canvas` position inside their container that doesn't overlap
     existing boxes (containers are about 160 px apart).
   - Add the edges a new resource needs (`belongs_to`/`deployed_in`, `protected_by`, …).
   - An invalid proposal comes back with its problems. Fix them and propose again.
   - The user accepts or rejects in the app. Check with `proposal_status`, and read the note if
     they rejected it.
4. **Never claim something is deployed.** These tools don't deploy, plan or touch Azure. The
   user runs Plan and Deploy in Rubix.

## Good habits

- After proposing, say what you changed and what Review found (`propose_change` returns the
  findings).
- Prefer small proposals the user can judge at a glance over one large rewrite.
- `compile` shows the HCL if the user asks what Rubix would generate. OpenTofu and Terraform
  run the same files.
