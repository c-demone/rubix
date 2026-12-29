<!-- SPDX-License-Identifier: AGPL-3.0-only -->
<!--
The full checklist for the v0.9 test pass, grouped by test. build.py turns it into
Appendix B (sections/b-checklist.gen.typ). Every check from the v0.7 test plan, the
running test-and-fix list (#89 to #125) and the v0.8 checklist PDF is here, plus the
v0.9 items and the baselines. The tag in braces says where a check came from.

Format: "# R1 Title" starts a test, "## Heading" a group, "- [ ] text {source}" a check.
Inline: `code`, **bold**, *italic*.
-->

# R1 Build, CI and price names
## Build on your Mac
- [ ] `git checkout master && git pull --ff-only`, `cd frontend && npm ci`, then `make test` passes on your Mac. {v0.7 §0}
- [ ] `make smoke` opens the app in Chrome in demo mode with no page error, and the Assistant reviews the open diagram. {#121}
- [ ] The CI run for the commit under test is green: backend (Linux and Windows), golden validate, templates with OpenTofu and Terraform, static checks, frontend, smoke. {CI}
- [ ] Open a bug report with too little in it: within minutes it has labels and a question back. Answer it: it turns `ready`. {#167}
## Price names (live price list, free)
- [ ] `make price-check` ends with **All N resources priced**. {v0.7 §1}
- [ ] `make price-check ARGS="-region eastus -currency USD"` ends the same way. Note any candidate names it prints. {v0.7 §1}
- [ ] Baseline: the hourly prices in section 7 of this booklet agree with the cost pill within 10%, or the booklet's table is corrected. {baseline}
## Pick lists, screenshots, videos
- [ ] Optional: `make azure-enums` ends with `ok …/ir` and leaves no git changes. {v0.7 §4}
- [ ] `make screenshots` regenerates `docs/assets/screenshots/` without errors, including the cost breakdown. {v0.7 §4}
- [ ] `make demo-videos` records the scenes from demo mode without errors. {#90}
## Docs
- [ ] `make docs-build` finishes with no warnings. {part 3}
- [ ] Read the pages each release touched; screenshots match the UI. {part 3}

# R2 Drawing on the canvas
## Selecting and moving
- [ ] Click selects; double-click or Enter opens the inspector, which follows the selection; an empty click closes it. {v0.5}
- [ ] Drag on empty canvas draws a selection box; Shift-click adds; ⌘A selects all (or everything inside the selected container); the multi-select bar's Move to, Duplicate and Delete work on all of them. {v0.5}
- [ ] Containers move by their header; resize strips on every edge; double-click an edge (or ⤡) fits to contents; dropping near an edge grows it; grid snap works. {v0.5}
- [ ] Connect from any edge; lines float to the facing side. Drag a box into another container; an invalid drop snaps back with the reason. {v0.5}
## Sizes, badges and labels
- [ ] **VM size picker**: search, family filters, vCPU, memory, GPU and price per row, restricted sizes greyed, Spot-capable only with Spot on. An old diagram with t-shirt sizes opens with the matching Azure size. {v0.5}
- [ ] NSG and route table **badges** on subnets and VMs open them on click; *Send all traffic to* a firewall on a route table; route lines show only for the selected subnet. {v0.5}
- [ ] Line labels: ports on traffic lines (`tcp/80`, `443`, `445`, `2049`, Lustre ports); Settings › Line labels switches to names or none. {v0.5}
## Loader and colours
- [ ] Open a diagram with 40 resources or more: the animated loader shows over the canvas, then fades; small diagrams don't flash it. {#89}
- [ ] `?showcase=loader` shows it full screen (outro). {#89}
- [ ] Boxes show a thin category edge and a faint tint in dark and light; nothing else is added to boxes; containers keep their outline. {#109}
- [ ] The *Colours* chip bottom-right opens and closes the legend (categories in use only), covers no boxes or controls, and is hidden on an empty canvas. {#109}
- [ ] Settings › Appearance toggle off: grey boxes, no chip. {#109}
## Azure icon pack (needs internet)
- [ ] Settings › Icons › **Download Azure icons**: terms note and link; **Continue** installs "V…". Note any kinds listed with no match. {v0.6}
- [ ] Azure icon set: Microsoft's icons on boxes and toolbox (Bastion and endpoints included), glyphs for the rest; light and dark. {v0.6}
- [ ] **Check for update**, **Remove** (back to glyphs), **Import from file…** with the hand-downloaded zip ("(imported)"); a random file is refused. The pack survives a restart. {v0.6}
## Export
- [ ] Open a diagram saved by 0.8 that is deployed: every setting is still in the inspector, and **Plan** says nothing to change. Save it: 0.8 then refuses it, asking to update. {#161}
- [ ] File › Export… and Shift+⌘E: PNG and SVG (light and dark, with and without legend, with and without icons) match the canvas; names with `&` or `<` show correctly; Azure pack icons appear when that set is on. {#110, #124}
- [ ] Private endpoints show their icon in exports, and long names stop short of the icon. {#124}
- [ ] File › Export… › Toy model and Map: the preview matches the saved file. Put a PNG and an SVG into PowerPoint or Keynote: colours and names are right, and *No background* lets the slide show through. {#156}
- [ ] The draw.io file opens in draw.io: containers are groups (moving a VNet moves its boxes), lines and port labels kept; it also opens in Visio through draw.io. {#110}
## Start screen
- [ ] Click each of the nine templates: its toy matches what opens on the canvas, and **Map** shows the same layout from above. {start}
- [ ] Up and down move through the list with the picture following; a double-click opens one; **More info** never pushes **Use this template** off the screen, even in the smallest window. {start}
- [ ] Save a diagram of your own as a template: it's listed with a picture of itself. Rename, Export, Import and Delete work; a recent file opens in one click. {start}
## The v0.9 UI review (once those changes land)
- [ ] **One right-side panel with tabs**: open the Assistant, then Review, then double-click a box: one panel, three tabs, the newest in front, ✕ on each; closing one uncovers the last. Never two panels side by side over the canvas. {#130}
- [ ] Esc closes the inspector or Review when in front, never the Assistant; Esc in a field only leaves the field. Under 1100 px wide the panel slides over the canvas and stays readable, light and dark. {#130}
- [ ] Half-type a message, close the Assistant and reopen it: chat and text are still there. Switch tabs mid-answer: the scroll position is kept and the tab shows it's working. {#130}
- [ ] Shrink a subnet with an NSG and a route table: badge names go first (icon stays, name on hover), then the address range, then the name is cut; nothing runs past the box at any size or zoom, and selecting it doesn't change what shows. Check `snet-endpoints` in the Assistant's web app. {#135}
- [ ] The top bar stays on one line from 1920 down to 1100 px with a production chip and a long subscription name; both names are whole on hover, and every button is there. {#135}
- [ ] The dock opened only for the terminal doesn't show the apply step list; during a deploy it still does. {#136}
- [ ] The Assistant's thinking mark reads in full logo colour at 26 px in light and dark. {#136}
- [ ] Connections: the cards sit under the page's title. Check connectivity on the canvas still opens top left. Costs: the legend is at the top right of its chart. {#136}

## Resource groups
- [ ] Open a diagram saved before 0.9, and one deployed: boxes sit where they were, the outer group box is gone, and Plan on the deployed one says no changes. {#145}
- [ ] In the inspector, put a VM in a **New resource group**: it wears that badge, Plan shows the VM and its network card in the new group, and its network stays. *Same as its network* takes the badge away. {#145}
- [ ] Click a badge: the resource group view opens with that group selected, and the View button lights up with its name. Drag a box onto another group, go back to Network: only its badge changed. One Undo takes it back. {#145}
- [ ] On a blank diagram, drop a virtual network: `rg-1` comes with it. Add a second resource group from the toolbox: it shows as an empty box in the resource group view. {#145}
- [ ] Delete a group in its view: everything in it goes, and one Undo brings it all back. {#145}
- [ ] Badges read clearly in dark and light, and in an exported PNG, SVG and draw.io file. {#145}

# R3 Identity and access
## Identities and grants
- [ ] VM inspector › **Identity**: turn on its own identity: a small identity badge on the box; hover names it. Make a user-assigned identity from the same section; the resource group's inspector lists it, and opening it shows what uses it and its roles. {v0.5}
- [ ] Draw **reads from** VM → storage account: it becomes a grant (Storage Blob Data Reader; SMB Share Reader for a share). **Writes to** replaces it with the Contributor role. Grant lines stay hidden until **View** in the top bar shows them. {v0.5}
- [ ] A role assignment with a built-in role from the picker, and a **custom role** (actions, not-actions, assignable scopes): both appear in the Access and Roles lists. {v0.5}
- [ ] **Entra principals**: add a role for a user, group or app from the directory search (demo directory), and one by pasted object ID with a typed name. {v0.5}
- [ ] **View › Access**: every grant drawn, other lines hidden, unrelated boxes faded, containers as faint outlines. {v0.5}
- [ ] Review identity rules: Owner or Contributor on a workload flagged; a Windows VM without a vault for its password flagged (`secrets.password-in-diagram`, `kv.password-vault-closed`). {v0.5}
## Key Vault and Windows passwords
- [ ] Windows VM: the inspector offers the admin password vault (not the SSH key); Plan shows a generated password stored as a Key Vault secret, and the vault RBAC-only. {v0.5}
## Entra sign-in to VMs and scale sets
- [ ] VM › **Sign in with Entra ID**: the system identity turns on with a note; *Who can sign in* adds VM User or Administrator Login grants. Turn the identity off: `vm.entra-login-no-identity` explains. Grant the login role on a VM with sign-in off: `vm.login-role-without-entra` with a Fix. {v0.5}
- [ ] A VM behind an Azure Firewall that doesn't allow Entra's endpoints: `vm.entra-login-firewall` with a Fix that adds the application rule. {v0.5}
- [ ] Scale set inspector shows Sign-in; turning it on sets its identity; the Review checks fire as for VMs. {#118}
## Lustre Blob integration
- [ ] Connect Lustre to a storage account (*imports from and exports to*): Plan shows the containers, `hsm_setting` and the HPC Cache Resource Provider roles. {v0.5}

# R4 Private networks and connectivity
## Azure Bastion
- [ ] Drop **Azure Bastion** on a VNet (or a VM subnet in it): `AzureBastionSubnet` on a free /26 with Bastion inside; **one undo** removes both. VNet inspector › **Add Bastion** does the same, then shows **Edit**. {v0.6}
- [ ] Drag a VM into `AzureBastionSubnet` or `AzureFirewallSubnet`: it snaps back with the reason; **Move to** doesn't offer them. {v0.6}
- [ ] **Developer** SKU must sit in the VNet (error until moved); **Native client** errors on Basic, fine on Standard; two Bastions in one VNet is an error. {v0.6}
- [ ] Cost: SKU hourly plus a public IP; Developer free. {v0.6}
- [ ] Attach an NSG to `AzureBastionSubnet`: `bas.nsg-rules` error; **Fix** adds the rules (with `GatewayManager`, `AzureCloud`, `Internet`, `VirtualNetwork`, `AzureLoadBalancer` tags) and it clears. A typed tag is accepted; a typo is refused with the tag list. No `net.subnet-no-nsg` on that subnet. {v0.6}
## Private endpoints
- [ ] **HPC cluster** template: endpoint icon in `snet-endpoints`, lock badge on `stdatasets`; Review clean. {v0.6}
- [ ] Hover the icon (name, `blob of stdatasets`, DNS zone) and the badge ("Private only" and the endpoint). Click the icon or the service: dashed line and subnet outlined; an empty click clears. Click the badge: the endpoint opens. {v0.6}
- [ ] Storage inspector › **Private endpoints** › subnet and `file` › **Add**: a second icon in the row, the `privatelink.file…` zone created and linked (the VNet inspector lists both zones); one undo removes all. {v0.6}
- [ ] Key vault **Private only** with no endpoint: `net.private-without-endpoint`; add a `vault` endpoint: it clears. {v0.6}
- [ ] Endpoint inspector › DNS: **Add zone** and **Link zone** fix `pe.no-zone` and `pe.zone-not-linked`. {v0.6}
- [ ] A toolbox endpoint with no target: "has no target"; an outside resource ID fixes it; a malformed one is refused. `vault` on a storage account: an error naming what it offers. {v0.6}
- [ ] Cost: endpoints hourly, zones as usage. Plan shows the endpoint, zone, VNet link and `public_network_access_enabled = false`. {v0.6}
## Check connectivity
- [ ] Right-click a VM › Check connectivity… on `hpc-cluster`: `vm-c1` → `vm-login` :22 gets through (`nsg-mgmt` rule `ssh`); the path is outlined green. {#111}
- [ ] Internet → `vm-login` :22 is blocked (no public IP); a load balancer starts from the internet; ⇄ swaps; ICMP disables the port. {#111}
- [ ] Edit an NSG rule with the panel open: the answer and the line colour update; Esc closes the panel and clears the path. {#111}
## Joining a hub you don't own
- [ ] Web tier: add an *Existing virtual network* from the toolbox. It lands above the design, in view. Give it an overlapping address space: Review shows the error; fix it and the error goes. {#146}
- [ ] Fill in its firewall's private IP and peer it: the firewall shows in the box. **Send all traffic through the hub firewall** adds `rt-to-hub`, a dotted line shows, and Review warns that replies go back another way until `lb-web` is internal. One Undo takes the routing back. {#146}
- [ ] Change the firewall's IP on the hub: Plan shows the new next hop. {#146}
- [ ] **Copy request for the hub's owner**, paste it into a ticket: the peering and a firewall table with update servers and the storage account; a domain added under Advanced is in it. {#146}
- [ ] Check connectivity, VM → internet: *Up to the hub's firewall*, with the path drawn to the hub. {#146}
- [ ] Small-business web app joined to a hub: fill in *Shared private DNS zones* and *DNS servers for spokes* under Advanced, click **Use the hub's DNS**. The zones say *the hub's shared zone*, Plan makes none, and the request asks for rights and links. One Undo takes it back. {#147}
- [ ] Tick *Azure Policy registers endpoints*: Plan's endpoint has no zone group. {#147}
- [ ] Live, with a zone in another resource group: the endpoint registers there, and its name resolves to the private address from the VM. {#147}
- [ ] Paste a Virtual WAN hub's ID (`…/virtualHubs/…`): the fields change to *Connection* and *Its firewall takes internet traffic*, the box says *Virtual WAN*, and the request has a `azurerm_virtual_hub_connection`. Plan makes nothing for the hub unless *Rubix* connects it. {#148}
- [ ] Live, with a Virtual WAN hub: connect from the request, and a VM's effective routes show 0.0.0.0/0 from the hub when it's secured. {#148}
- [ ] With a target chosen, ask the Assistant *which subscription does this deploy to, and add a tag to every resource*. Its answer and proposal have your real ID, and after Accept the target is unchanged. {#149}
- [ ] In the installed app with no connections, draw something and click **or try a demo**: it asks about unsaved changes, restarts, and *Demo subscription* can be picked. Plan and Deploy finish. **Leave demo mode** in Settings brings your own connections back, and none of the demo runs are in Deployments. {#150}
- [ ] On the site, open **Learn** on a computer and a phone. The map leads to each lesson, the path beside the player moves between them, and the practice files download and open in Rubix. {#151}
- [ ] Follow lessons 2, 4 and 7 exactly as written, in demo mode in the installed app. Nothing is unclear or different from the page. {#151}
- [ ] Put `examples/packs/security-baseline.yaml` in the machine-wide folder as an administrator and restart: Settings shows it as *Institution*, ticked and greyed out, and a server with a public IP address can't be planned. {#154}
- [ ] Join a diagram to a hub, *File › Save as Template…*, then pick it under *My templates*: the toy shows a grey hub, with a brick firewall once the hub has a firewall address. {#155}
- [ ] Live, if a hub is to hand: the platform team's side works from the copied Terraform or CLI, and an update on the VM goes through their firewall. {#146}

## Terminal, simulated
- [ ] A VM and a **Bastion Standard** with *Native client*: right-click the VM › **Open terminal**: a simulated shell (`hostname`, `whoami`, `exit`). {v0.7}
- [ ] Bastion Basic, Native client off, a Windows VM, or no Bastion: Open terminal explains why. {v0.7}

# R5 Review, rules, tags and costs
## Rule packs
- [ ] Settings › Rule packs: add a `.yaml` and a `.zip`; a bad one shows its error and isn't kept; Review updates at once. {#97}
- [ ] Turn a pack off and remove it; put one in `/Library/Application Support/Rubix/packs` (or `RUBIX_PACKS_DIR`): shown as Institution, can't be turned off. {#97}
- [ ] `rubixd rules check examples/packs/contoso-standards.yaml examples/real-test/*.rbx` prints findings and exits 0; a pack with a broken expression exits 1. {v0.8}
- [ ] Follow **Your first rule**, part 1, in the docs without help: each step prints what the page says, and the finished pack turns the badge red on `test-cases.rbx`. Note every place you got stuck. {#143}
- [ ] Open `examples/training/lesson-04-exercise.rbx`: Review shows one error and two warnings, and three clicks on **Fix** turn the shield green. {#144}
- [ ] The same file, untouched: **Deploy** asks about Remote Desktop from the internet. *Show me the fix* opens Review; *Deploy anyway* carries on, and the log says so. Switch it to production, or add your own error rule: no choice, only what to fix. {#166}
## Tags
- [ ] Settings › Tags: diagram tags and a group's tags are on the Plan's resources; a resource's own tag wins. (Checked in Azure in R11.) {#102}
- [ ] A required tag missing: a Review error blocks Deploy; Fix adds the first allowed value; a bad value gives `tags.value`. {#102}
## Budgets
- [ ] Cost breakdown › **Set budget** below the estimate with an email: the top-bar amount turns red; `cost.over-budget`; **Deploy** asks *Deploy over budget?*. Just above the estimate: amber, `cost.near-budget`. {v0.7}
- [ ] Remove the email: `cost.budget-no-alerts`; Plan has no budget. With the email: one budget on the resource group (or on the subscription filtered to all groups when there are two). {v0.7}
- [ ] Save, reopen: `metadata.budget` in the `.rbx`; undo removes it. {v0.7}
## Costs page
- [ ] A diagram that was never deployed: its own estimate by category and resource, the budget, and *Not deployed yet*. Edit a VM size on the canvas: the page follows. Click a resource: its box is selected on the canvas. {costs}
- [ ] Deploy in demo mode, then Costs: billed figures marked as made up, daily bars, and each resource beside its estimate. {costs}
## azurerm 4, keys off, Log Analytics
- [ ] Plan any template: `azurerm ~> 4.81`; storage accounts `shared_access_key_enabled = false`, provider `storage_use_azuread = true`. {v0.7}
- [ ] Storage › Advanced › **Allow access keys** on: `storage.shared-key-on`. An SMB share: `storage.smb-keeps-key`; NFS doesn't. {v0.7}
- [ ] A **Log Analytics workspace** in a resource group: Plan adds a diagnostic setting per storage account, share, key vault, firewall, Bastion and NSG; *Not sent here* removes them; a second collecting workspace is an error. {v0.7}
## Pick lists and image fields
- [ ] Storage: access tier Hot, Cool, **Cold** (no Archive); redundancy has **RA-GZRS**; TLS only 1.2. Plan: `access_tier = "Cold"`, `account_replication_type = "RAGZRS"`. {v0.7}
- [ ] An old diagram with `"storage_class": "archive"` plans as `access_tier = "Cold"`. {v0.7}
- [ ] Bastion, firewall, load balancer, public IP, disk and key vault lists look as before. {v0.7}
- [ ] Inspector › Advanced shows the four image fields on a VM and a scale set; a bad ID or URN shows its message on the field. {#116}

# R6 Operate, in demo mode
## Diagram targets
- [ ] A new diagram's top bar says **Choose where this deploys** (amber); Plan opens the picker instead of running. {v0.7}
- [ ] Picker: pick **Demo (simulated)**; three subscriptions listed; **Save**: the top bar shows *Demo production · via Demo (simulated)*. One undo clears it. {v0.7}
- [ ] Save the diagram, reopen it: the target is kept. The `.rbx`'s `metadata.target` has tenant, subscription, `scope_name` and the connection id, no secrets. {v0.7}
- [ ] Two diagrams opened one after the other, each with a different subscription: each shows its own, and Plan's log says it signed in to that one. {v0.7}
- [ ] Edit the `.rbx` to a tenant none of your connections has: the pill turns red (*no connection*), Plan and Deploy off. Change the target back: they work again. {v0.7}
- [ ] Changing the connection in the picker never changes a diagram's target unless you **Save**. {v0.7}
- [ ] Connections page: the card of the connection the open diagram uses says *Used by this diagram*; no *Use for deploys* button. {v0.7}
## Production environments
- [ ] Next to the diagram's name: a quiet **Development** chip; menu: Development, Test, Production. **Production**: a red chip with a lock, a red *Prod* tag on the target pill; one undo reverts it. {v0.7}
- [ ] In production, **Destroy** is disabled, and its tooltip says how to get it back. {v0.7}
- [ ] Choose **Development** again: a dialog asks you to type the diagram's name (paste blocked); Cancel keeps production. {v0.7}
- [ ] Connections page › *Production* on the demo connection: every diagram using it shows **Production** and Destroy is off. Turn it off again. {v0.7}
- [ ] Plan a production diagram: `azurerm_management_lock` (`rubix-no-delete`) for each resource group, `prevent_destroy` on storage, disk and key vault. A development diagram has neither. {v0.7}
- [ ] Save, reopen: `metadata.environment` is `production` in the `.rbx` (left out for development). {v0.7}
## Safer Destroy and deploys that delete
- [ ] Deploy then **Destroy** in demo mode: one row per box, data-holding resources first in red; confirming needs the **diagram's name**; pasting is blocked; a wrong name is refused. {v0.5}
- [ ] Docs › Production and live systems: the change-window diagram renders, light and dark. {v0.7}
- [ ] After a Destroy in demo mode: `deploy-log.jsonl` has an entry, and `state-backups/<diagram id>/` has a backup if a state existed. {v0.7}
## Deployed versions and rollback
- [ ] Deploy a template: the dock's **Versions** tab shows *v1 · deployed now*; the data folder has `deployed/<id>/v0001-<time>.rbx` and `versions.json`. {v0.7}
- [ ] Deploy again unchanged (or with only boxes moved): no new version. Add a subnet and Deploy: v2. {v0.7}
- [ ] **Roll back to this** on v1: the subnet disappears as one undoable edit; name, target and environment stay; the note says to Plan then Deploy. Undo brings it back. {v0.7}
- [ ] Settings › *Deployed versions kept* = 2, deploy three changes: only the newest two remain. {v0.7}
- [ ] Open a `v000N-….rbx` with File › Open: it's a normal diagram. {v0.7}
## Dev copies and Promote
- [ ] Save a diagram, then **File › Make Dev Copy…**: saves `<name> (dev)`, opens with *Development*, no target and a **Dev copy · Promote…** button; the `.rbx` has `metadata.promotes_to`. {v0.7}
- [ ] In the dev copy, **Make Dev Copy…** again is refused. {v0.7}
- [ ] Change the dev copy (add a subnet, change a VM size, delete something, move boxes), then **Promote…**: Added, Changed and Removed listed by name; moved boxes aren't. {v0.7}
- [ ] Remove the production file from the recent list and Promote: it asks for the file; choosing another diagram is refused with its name. {v0.7}
- [ ] **Promote**, then **Open production diagram**: the design matches the dev copy; name, target and environment unchanged; no `promotes_to`. {v0.7}
## Deployments page
- [ ] Plan and Deploy a template, then **Deployments**: both runs under today, newest first, *Done*, `+N`, `v1`, *demo@rubix.local*. Open the deploy: resources and the full log. {v0.7}
- [ ] **All diagrams** lists other diagrams' runs; a cancelled run says *Cancelled*; production shows *Production* in red. {v0.7}
- [ ] Restart Rubix: runs and logs are still there. {v0.7}
## Copy diagnostics
- [ ] **Help › Copy Diagnostics**: a toast; the pasted JSON has versions, connections, newest runs and the diagram. {v0.7}
- [ ] No password, SSH key or user data (*(removed)*); GUIDs show their last 4 characters; emails `***@domain`. {v0.7}
- [ ] Settings › Help › **Copy diagnostics** does the same; Help › Documentation and Report a Problem… open the docs and a new issue. {v0.7}

# R7 Engine, lock files and state on this computer
## The engine
- [ ] Without `tofu` installed: a notice over the canvas; Plan refuses with the install message; Settings › Engine shows it. {#92}
- [ ] `brew install opentofu`, then **Check again**: ✓ OpenTofu version and path; the app opened from the Finder still finds it. {#92}
- [ ] Plan, Deploy and Destroy `network-starter` with OpenTofu, live (free). {#92}
- [ ] A diagram deployed with Terraform, switched to OpenTofu: Plan shows **no changes**. {#92}
- [ ] Terraform selected with an old (below 1.11) or wrong binary path: a clear message, run refused. {#92}
- [ ] Settings tabs: every old setting is still there, the theme radio works, Copy diagnostics shows `engine`. {#92}
## Lock files
- [ ] A Plan with OpenTofu copies the shipped lock file into the run folder; init installs exactly azurerm 4.81.0 (no newer). {#101}
- [ ] A diagram deployed on azurerm 3 moves to 4 with the shipped lock file in place. {#101}
## Encrypted state
- [ ] Upgrade with an existing deployed diagram: the first Plan says the state was encrypted, `terraform.tfstate` is gone from the run folder, Plan shows no changes. {#93}
- [ ] `state/*.rbxstate` holds no readable secrets; `rubixd state list` and `rubixd state pull <key> --decrypt` work from Terminal (note whether macOS asks for the keychain). {#93}
- [ ] Old `state-backups/*.tfstate` become `.rbxstate` at start; a Destroy preview backup is `.rbxstate`. {#93}
- [ ] Cancel a Deploy mid-apply, then run again: no stuck lock. {#93}
- [ ] Baseline: after each Destroy, `az group exists -n <group>` prints `false`. {baseline}

# R8 Assistant, agents and design doc
## MCP server and agents
- [ ] `claude mcp add rubix -- …/rubixd mcp` from the installed app: the tools are listed, and "review ~/x.rbx" uses an installed rule pack. {#112}
- [ ] The Claude Desktop and VS Code configs in *Using Rubix with your AI agent* work as written (macOS, Windows and .deb paths). {#112}
- [ ] With Rubix open: the "Claude Code connected" chip appears on the agent's first call and goes when it exits. {#113}
- [ ] Ask Claude Code to add a node to the open diagram: the card shows +/~ lines and Review counts; Accept applies, Undo reverts; Reject… with a note reaches the agent through `proposal_status`. {#113}
- [ ] Open another diagram while a proposal is pending: the card goes. Quit Rubix: the tools say Rubix isn't open, and files still work. {#113}
- [ ] Copy `examples/agent/rubix` to `~/.claude/skills/`: Claude Code uses it (reads `describe_ir`, proposes the whole diagram). {#113}
## Providers and the chat panel
- [ ] One real chat per provider (Claude, GPT, Gemini, Copilot through GitHub Models, Ollama locally): each reads the open diagram, runs Review and proposes a small change that shows on the canvas. {#119}
- [ ] A wrong key shows "refused the key"; deleting a key in Settings removes it from the keychain. {#119}
- [ ] Settings › Assistant: each provider; a saved key shows "Key saved"; an old Ollama setting shows as Local model. {#120}
- [ ] Chat: steps appear as they happen, Stop works mid-answer, New chat clears, closing and reopening the panel keeps the chat, the token footer grows. {#120}
- [ ] A build request ends with a proposal card; Accept and Undo work; a rejected note reaches the model on the next turn. {#120}
- [ ] Demo mode: the panel works with no setup and reports Review's counts. {#120}
## Building from a statement
- [ ] With each real provider: "Build a small web app…" and "Build a Slurm cluster…" end in a proposal; the chat shows any ↺ drafts sent back; no Review errors on the card; a clean layout with no overlaps. {#123}
- [ ] `go run ./cmd/assistanteval -provider <each> -v` (with `RUBIX_EVAL_KEY`): note pass or fail, drafts and tokens per provider. {#123}
- [ ] Review › Explain on an error, a warning and a note: the chat opens with it and the answer is about this design. {#123}
- [ ] Prices and sizes: `estimate_cost` matches the cost pill; `live_options` lists only sizes the subscription allows (connection set); after a Plan, "what would my last plan change?" uses `last_plan`. {#123}
- [ ] Claude Code through `rubixd mcp`: the same four tools work with the app open, and a flawed `propose_change` comes back with problems. {#123}
## Design doc
- [ ] File › Write Design Doc… on a drawn diagram, one opened from a `.rbx`, and one the Assistant built: all three work, with the picture (with icons) and every section. {#124}
- [ ] Desktop app: the PDF saves (A4, tables don't split rows badly); Word opens without a repair prompt; the Markdown zip renders on GitHub with the picture. {#124}
- [ ] With a real model: the prose is accurate; "Left out N sentences" shows when the model invents numbers; costs show with the price list reachable. {#124}
## Chat history
- [ ] Chat about two diagrams, quit and reopen Rubix: each diagram reopens with its own last chat; a dev copy and a diagram from a template start with none. {#134}
- [ ] The clock lists earlier chats: reopen one and carry on, delete one (it asks first). Open another diagram mid-answer: the answer stops and never lands in the other chat. {#134}
- [ ] In `chats/` in the data folder: one file per chat, and searching them for your API key finds nothing. {#134}
- [ ] Settings › Assistant › *Keep chats for*: set 1 with a chat older than a day (or the clock moved): it goes when you leave the field, not while typing. 0 saves no new chats and keeps old ones; *Delete all chats…* asks, then removes every diagram's. {#134}

# R9 Install and update on three platforms
## Installers
- [ ] macOS: the `.dmg` from the release installs; the first launch needs right-click › Open as the install notes say. {v0.8}
- [ ] Windows: the `.exe` installs past SmartScreen as the notes say; `tofu.exe` is found on PATH. {#92}
- [ ] Linux: the AppImage and the `.deb` both start; `rubixd --version` prints the tag. {v0.8}
## Download page
- [ ] After a tag: the release workflow's *site* job starts *docs*, the Download page offers the new version within minutes, and the PDF guide links appear. {#129}
- [ ] On macOS and Windows the top button offers that system and downloads the right file; All versions opens an older release. {#129}
## Keychains
- [ ] Linux: Secret Service is available (`secret-tool`), and Rubix stores its state key there. {#93}
- [ ] Windows: Credential Manager has the entry `app.rubix:rubix-state/kek-local`. {#93}
## In-app updates
- [ ] Tag an `-rc`, install it on Windows and as an AppImage, then tag a newer `-rc`: the banner says it's ready, Restart installs it, and settings, connections and diagrams are kept. {#125}
- [ ] macOS: the banner says the new version is out; Download opens its release page. {#125}
- [ ] Settings › General › Updates: turning auto off stops checks; Check now shows "up to date" or the error. {#125}

# R10 Read-only Plans on your subscription
## Plans that create nothing
- [ ] Plan the HPC template against your subscription: it succeeds. {v0.7 §5}
- [ ] Plan a VNet with a Basic Bastion and a Review-fixed Bastion NSG: it succeeds. {v0.7 §5}
- [ ] Plan a diagram with managed identities, a custom role and an Entra sign-in VM: it succeeds (Contributor and User Access Administrator, or Owner). {v0.7 §5}
- [ ] With **one** browser sign-in connection, two diagrams targeting two subscriptions: both Plan, each in its own. {v0.7 §5}
- [ ] Target a subscription you can't reach (edit the `.rbx`): Plan stops at sign-in with a clear error. {v0.7 §5}
- [ ] Plan a **production** diagram: locks and `prevent_destroy` plan cleanly. {v0.7 §5}
- [ ] Plan each of the nine templates once: each succeeds, or the failure is logged as an issue. {v0.9}
- [ ] With the connection set, the VM size picker greys sizes your subscription can't use, and the quota check names the family. {v0.5}

# R11 The live core loop (session A)
## Each file
- [ ] Each `.rbx` in `examples/real-test/` 01 to 08 deploys cleanly and looks right in the portal: names, tags (a resource's own tag wins), private access, endpoints approved, zone records. {part 3, #102}
- [ ] 01: the route table is on `snet-app`. {real-test}
- [ ] 02: the VM has no public IP; `az ssh vm -n vm-rt-02 -g rg-rt-02` signs in with Entra ID (after granting yourself *Virtual Machine Administrator Login*). {part 3}
- [ ] 03: from the VM, `nslookup strt03data.blob.core.windows.net` returns a 10.42.x address; reading a blob with the managed identity works; the portal shows key access disabled; the workspace receives `StorageBlobLogs`. {part 3}
- [ ] 04: connect to the VM through Bastion Developer in the portal, with no public IP. {part 3}
- [ ] 05: both peerings show *Connected*. {real-test}
- [ ] 06: the vault's networking shows public access disabled and an approved private endpoint; Access policies is replaced by Azure RBAC. {real-test}
- [ ] 07: the wrong target is refused before anything runs. {part 3}
- [ ] 08: the 01 network deploys in a second subscription with the same connection (only if you have one). {real-test}
## Production and change windows
- [ ] Production (01): a `rubix-no-delete` lock on the resource group; Destroy off; deleting the group in the portal is refused. {part 3}
- [ ] Change window (01): delete `snet-data`, Deploy, type the name, **Unlock, deploy, relock**: the subnet is gone and the lock is back; the Versions tab has a new version; `deploy-log.jsonl` says `change_window`. {part 3}
- [ ] Change window with data (03, production): removing storage needs ticking it; Cancel changes nothing. {part 3}
- [ ] Failed change (01, production): **Retry** and **Roll back…** shown, locks back; roll back and Deploy restores it. {part 3}
- [ ] Promote (01): a dev copy in a dev subscription, add a subnet, Promote, Deploy 01: only the subnet is added. {part 3}
- [ ] Retire (01): back to Development (type the name), Deploy (removes the lock), then Destroy. {part 3}
## Deletes, budgets, clean-up
- [ ] A Deploy that deletes (02): it stops with the list; **Deploy and remove** applies; a backup and a log entry are written. {part 3}
- [ ] Every Destroy lists data first, needs the name, and leaves nothing behind. {part 3}
- [ ] Budget (01): a USD 5 budget with your email gives a `rubix-<name>` budget with 80% and 100% alerts in Cost Management. {part 3}
- [ ] Baseline: `az resource list -g <group> -o table` after each Deploy lists exactly the diagram's resources. {baseline}
- [ ] Baseline: the next day, Cost Management by resource group shows cents, within 25% (or CA\$0.05) of the cost pill's hourly total times the hours each group existed. {baseline}
- [ ] The next day, the **Costs** page shows the same total as Cost analysis in the portal for the same resource groups, a VM's disk and public IP counted on its box, and still shows it after Destroy. With an identity that has no cost access, it names the role to ask for. {costs}

# R12 Terminal through Bastion (session B)
## One hour, on its own
- [ ] Open `09-bastion-terminal.rbx`, choose the subscription, Plan and Deploy; note how long Bastion takes. {real-test}
- [ ] Right-click `vm-rt-09` › **Open terminal**: the Terminal tab shows `azureuser@vm-rt-09` and the VM's host key (the first time, the CLI adds its bastion extension). {part 3}
- [ ] `hostname`, `df -h` and `curl -I https://www.microsoft.com` work (outbound through the NAT). {part 3}
- [ ] Disconnect, then Destroy within the hour. {part 3}
- [ ] Baseline: `ssh` through `az network bastion ssh` from your Mac reaches the same VM, so a Rubix failure is Rubix's, not Azure's. {baseline}

# R13 Shared state and the deployer role (session C)
## State storage templates
- [ ] Deploy *State storage (personal)*: the container, versioning, soft delete and the key `state` are created; use it from a diagram's Settings › State. {#96}
- [ ] *State storage (enterprise)*: delete locks on both resource groups; logs reach the workspace (blob reads, key unwraps). {#96}
## Shared state in Azure
- [ ] Settings › State: set account, container and Key Vault key on a deployed diagram; the next Plan logs "moved … to Azure Storage", the local `.rbxstate` is gone, Plan shows no changes. {#95}
- [ ] The blob holds ciphertext only; Key Vault logs show the unwrap; without Key Vault Crypto User the run fails with a clear message. {#95}
- [ ] Two machines deploy the same diagram at once: the second is told who holds the lock; after a killed rubixd the lock lapses within about 60 s. {#95}
- [ ] Each sign-in method (browser, service principal secret, certificate, OIDC, managed identity) gets Storage and Key Vault tokens. {#95}
- [ ] Production toggle: on, Deploy is refused on local state and Review shows the error; off, a warning only. {#95}
- [ ] Settings › State › *State now*: **Restore…** an earlier state (next serial, lineage checked) and **Force unlock…** a stale lock; both need the name and are in the deploy log. {v0.8}
## State checks
- [ ] Shared state on a misconfigured account (keys on, no versioning): Review shows the findings; a production Deploy stops, a dev Deploy warns. {#99}
- [ ] A connection without Reader on the state account: a "can't see" warning, and the run continues. {#99}
- [ ] Deploy as Owner with a storage account in the diagram: a role warning; as Rubix Deployer: none. Group-based assignments are picked up. {#99}
## The Rubix Deployer role
- [ ] Deploy the template as Owner; assign *Rubix Deployer* (with a role-limiting condition) to a test service principal; drop its Contributor. {#94}
- [ ] With that service principal, deploy a diagram with a blob account and an SMB share: it succeeds, and `rubixd state pull --decrypt` shows **no** `primary_access_key` values. {#94}
- [ ] Managed identity grants, custom roles and production delete locks still deploy with the role. {#94}
- [ ] Clean-up: delete the test service principal and its secret. {v0.9}

# R14 Web app, images and scale-set sign-in (session D)
## Small-business web app
- [ ] Open the template: the budget pill shows USD 200, cost around USD 140, Review has only the two 443 exposure notes. {#115}
- [ ] Deploy; a test page with a self-signed certificate on both servers; `https://<lb ip>` answers, `http://` and SSH to the LB address don't. {#115}
- [ ] Stop one VM: the site stays up. The servers read a Key Vault secret with `az login --identity`. {#115}
## Your own images
- [ ] A Compute Gallery version not replicated to the region: a `preflight.image` error and Deploy stops; replicate it and Deploy boots it. {#116}
- [ ] A Marketplace image with a plan, terms not yet accepted, accept off: an error; accept on: it deploys and creates the agreement; a second diagram with accept on: an error saying turn it off. {#116}
## Scale set with Entra sign-in
- [ ] A 1-instance scale set with sign-in on and a group as user; `az ssh vm --ip <instance IP>` from a peered VM or through Bastion signs in with Entra. {#118}

# R15 Secure HPC landing zone (session E)
## On the canvas
- [ ] Open the template: hub and spoke laid out sensibly, Review clean, cost pill around USD 1,850 a month. {#114}
## Live, then straight away Destroy
- [ ] Plan, then Deploy. The terminal through the hub Bastion reaches `vm-hpc-login` over the peering. {#114}
- [ ] From the login node, `curl https://archive.ubuntu.com` works and `curl http://example.com` is blocked. {#114}
- [ ] From the login node, the Key Vault and the storage account resolve to private addresses. {#114}
- [ ] Destroy within 90 minutes of the Deploy starting; `az group exists` is `false` for both groups. {baseline}

# R16 Azure CycleCloud (session F)
## Live
- [ ] Deploy; the Bastion tunnel to 443 opens the web UI; Add Subscription finds the managed identity; the locker works with `id-cyclecloud-locker`. {#117}
- [ ] A small Slurm cluster in `snet-compute`: nodes start, reach the locker and the internet through NAT; nothing has a public IP. Note any missing role action. {#117}
- [ ] Destroy: Rubix removes only what it made; note whether CycleCloud's leftover cluster VMs block the delete. {#117}

# R17 Look, feel and interaction
## The ten principles, on every screen
- [ ] **What's happening:** every action answers at once; anything over a second shows progress; a finished, failed or cancelled run can't be mistaken for another. {ux}
- [ ] **Plain words:** labels use Azure's own terms. The step list and log name the engine in use (OpenTofu, not Terraform, when that's the one). {ux}
- [ ] **A way back:** every edit undoes in one step; every dialog, menu and panel closes with Esc or ✕; every run can be cancelled. {ux}
- [ ] **Consistent:** the same action has the same name, place and colour on every page; spacing, corners, type and colours match the design system. {ux}
- [ ] **Mistakes prevented:** Deploy, Destroy, Delete and closing without saving each say what will happen before it does. The safe choice is the easy one. {ux}
- [ ] **Nothing to remember:** the diagram, its environment, target and cost are visible while you design; every icon-only button says its name on hover. {ux}
- [ ] **Quick for experts:** select, duplicate, delete, undo, search, save and open all work from the keyboard, and menus show the shortcut. {ux}
- [ ] **Quiet:** at a glance the canvas reads as a reference architecture. Opening the inspector, dock or toolbox never hides the box you're working on. {ux}
- [ ] **Recovery:** every error says what happened and what to do next, beside what caused it. {ux}
- [ ] **Help:** each field that needs one has a hint; empty pages say how to start; the docs are one click away. {ux}
## Readable and reachable
- [ ] axe DevTools finds no critical or serious problem on the 14 screens, in dark and in light. {ux}
- [ ] Double-click a box at the right edge: the canvas slides just enough to keep it beside the inspector, at the same zoom. A box that was already in view doesn't move. {ux}
- [ ] Text has 4.5 to 1 contrast and icons 3 to 1, in light too: subnet names, the target, OK pills, Destroy, amber notes. {ux}
- [ ] No text in the app is smaller than 11 px at 100% zoom, and what you read to make a decision is at least 12 px. {ux}
- [ ] Buttons, tabs and links are at least 24 by 24 px: dock tabs, Colours, Design doc, Import…, the environment chip. {ux}
- [ ] A whole design, from blank to Plan, can be made with the keyboard. The focus ring shows on everything, canvas boxes and lines included. {ux}
- [ ] In greyscale, every state is still clear: errors and warnings, running and done, allowed and blocked. {ux}
- [ ] With Reduce Motion on, nothing loops or slides. At 200% zoom nothing is cut off. {ux}
- [ ] VoiceOver names every button, tab and field, and reads out a finished run and a new error. {ux}
- [ ] Every dialog closes with Esc, keeps Tab inside, and leaves the keyboard on the button that opened it. {ux}
## True and finished
- [ ] No sample data, "coming soon" or placeholder anywhere: the Costs page shows this diagram's own figures or isn't there. {ux}
- [ ] Every empty state (no diagram, no connections, no deployments, no chats, offline prices) looks designed and says what to do. {ux}
- [ ] 1100, 1440 and 2560 px wide, dark and light: nothing overlaps, wraps badly or stretches out of shape. {ux}
- [ ] Panels, menus and dialogs move the same way and settle in under half a second; dragging and zooming a 40-resource diagram stays smooth. {ux}
## With people
- [ ] Five people each try the five tasks; at least four finish each one without help. {ux}
- [ ] The average questionnaire score is 75 or more out of 100. {ux}
- [ ] Every place someone stopped, went wrong or asked is in the issue log, with a weight. {ux}
