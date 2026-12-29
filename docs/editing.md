# Editing a diagram

## Add resources

Click **+** in the top bar, or press **⌘K** (Ctrl+K), to open the **toolbox**. It lists every
resource Rubix can deploy, grouped by category; type to search.

![The Add resource toolbox open beside the canvas, with categories and a search box](assets/screenshots/toolbox.png)
*The toolbox: drag a resource onto the canvas, or click to add it to the selected container.*

- **Drag** an item onto the canvas. While you drag, the containers it may go in are
  outlined: VMs and load balancers go in a subnet, subnets in a virtual network. It
  lands in the innermost one under the pointer. Storage, key vaults and other resources that
  aren't in a network go beside it, anywhere on the canvas. Dropped somewhere it can't go,
  Rubix says where it belongs.
- **Click** an item (or press **Enter** in the search box for the first match) to add it to
  the selected container, or the first one it fits in.

New resources start valid: a free name (`vm-1`, `vm-2`…), sensible settings (for example a
small Ubuntu VM using the connection's SSH key), and for virtual networks and subnets an
address range that doesn't overlap the ones already there. A box outside a network goes in the
[resource group](#resource-groups) most of the diagram is in, or a new one if there is none. The new box is selected, so the
inspector is open to change anything.

## Connect resources

Hover a box and its edges light up: drag from anywhere on its edge to another box. For a
VNet or subnet, drag from the dot at the end of its title. While you drag,
the boxes and containers it may connect to glow and the other boxes fade. Release anywhere
on a glowing box or inside a glowing container: the box under the pointer is the one that's
connected, so a line dropped inside a subnet goes to the subnet even when a VM's dot is
close by. Direction doesn't matter: dragging from an NSG to a VM still makes *VM protected
by NSG*.

Lines float: each leaves a box from the side facing the other end, so moving a box
re-routes its lines rather than looping them round it.

Lines have arrowheads pointing the way the connection reads (*VM → NSG* for *protected
by*); peering has one at each end. Like a reference architecture, lines are labelled only
with the port they carry and coloured by kind:

| Colour | Lines | Label |
|---|---|---|
| Blue | traffic: a load balancer to its backends, *reads from*, *writes to*, peering | the port: the load balancer's rule (`tcp/80`), `443` to storage or a key vault, `445` to an SMB share, `2049` to NFS, `988, 1019–1023` to Lustre |
| Amber | security: *protected by*, route tables | none |
| Violet | identity: *uses identity*, role grants | none (grants show their roles) |
| Grey | everything else: *mounts*, *egress via* | none |

Hover a line to see what it is ("vm-web-1 reads from stwebassets (443)"). **Settings ›
General › Line labels** switches to connection names (handy while building) or no labels at all.

When a subnet is selected, a dotted amber line shows where its route table sends traffic:
one to each Azure Firewall its routes use, labelled with the destination ranges. The line
follows the routes, so change it in the route table's inspector, not by deleting it.

To remove a connection, click the line and press **Delete**, or use ✕ in the inspector.

## Box colours

Boxes are coloured by category: **networking**, **compute**, **storage**, **data**,
**security and identity**, and **management** (resource groups, Log Analytics). Each box
gets a thin coloured left edge and a faint tint, and containers a coloured outline, so
the diagram stays as clean as a reference architecture: nothing is added inside a box.

The **Colours** chip in the canvas's bottom-right corner lists the categories the open
diagram uses; click it to open or close the list. To turn the colours off, untick
**Settings › Appearance › Colour boxes by category**; the boxes go grey and the chip goes
away.

## Resource groups

Resources in one virtual network are often in different resource groups: a shared network owned
by one team, an application by another. So a resource group isn't a box around the network. It's a
setting on each resource, shown as a coloured **badge**:

- **A box in a network follows it.** A VM is in its network's resource group unless you say
  otherwise, and then it has no badge. A subnet is always in its network's group; Azure has no
  other way.
- **A box in a different group wears that group's badge**, and so does every box outside a network.

To change it, pick one in the inspector's **Resource group** field (or make a new one there), or
right-click › **Resource group**. With several boxes selected, the bar at the bottom of the canvas
does them all.

**Click a badge** to see everything in that group. That's the **resource group view**, also in
**View** in the top bar: the same resources, one box per group.

![The resource group view: one box for the hub's group and one for the spoke's, each holding its resources](assets/screenshots/resource-groups.png)
*The Secure HPC landing zone by resource group. NSGs, identities and DNS zones, badges on the
network view, are boxes here.*

- **Drag a box onto another group** to move it there. Nothing on the network view moves.
- **Click a group** to edit it: its region, tags, access and custom roles. Deleting a group deletes
  everything in it, as it does in Azure; Undo brings it back.
- Rubix arranges this view itself, so there's nothing to keep tidy.

!!! warning "Changing the group of something already deployed"
    Azure can't move most resources to another group as part of a deployment: OpenTofu deletes and
    recreates them. **Plan** shows this before anything happens.

**Diagrams from before 0.9** had the resource group as a box around everything. They open with the
same groups and the boxes where they were, and deploy exactly the same.

## Views

**View** in the top bar chooses what the canvas shows. The button lights up with the view's name
while it's not the usual one.

| View | Shows |
|---|---|
| **Network** (default) | What connects to what. This is the one you draw on. |
| **Resource groups** | The same boxes, by resource group. |
| **Access** | [Who can reach what](access.md#on-the-canvas), and with which role. |

The same menu can draw role grants on top of the diagram, for the selected box or for all of them.

## Arrange containers

Boxes snap to the canvas grid as you drag them. Hover a VNet or subnet to
show its resize corners; drag any edge or corner to resize it. **Double-click an edge**, or
select the container and click **⤡** in its title, to fit it to what's in it. Dropping a
box near a container's right or bottom edge grows the container to hold it.

## Select and inspect

Click a box to select it, or reach it with **Tab**: a ring shows where you are. **Double-click** it (or press **Enter**, or choose **Edit…** in
the right-click menu) to open the **inspector** on the right. Once open, it follows
whatever you click. **Esc** or its ✕ closes it and keeps the selection; clicking empty
canvas closes it and clears the selection.

The inspector, [Review](review.md) and the [Assistant](assistant.md) share that panel as
tabs. Opening one brings it to the front and leaves the others open behind it, so you can
switch between them; each has its own ✕. **Esc** closes the inspector or Review when it's in
front, but never the Assistant.

![The inspector open on the vm-login virtual machine, showing its size, image, SSH key and identity settings](assets/screenshots/inspector-vm.png)
*Double-click a box to open the inspector.*

**Selecting several:**

- Drag on empty canvas to draw a selection box. Boxes entirely inside it are selected,
  so dragging inside a VNet picks its VMs, not the VNet.
- **Shift**, **⌘** or **Ctrl**-click adds a box to the selection or removes it.
- **⌘A** (Ctrl+A) selects everything, or everything inside the one selected container.
- With several selected, a bar at the bottom of the canvas shows how many, with **Move
  to…** (places every selected box can go), **Duplicate** (containers aren't copied) and
  **Delete** (one confirmation). **⌘D** and **Delete** do the same from the keyboard. Drag
  any of them to move them together.

**Moving around:** scroll (or two fingers on a trackpad) pans; pinch, or ⌘/Ctrl and
scroll, zooms. **Space** + drag or the middle mouse button also pan.

**Containers** (VNets and subnets) are moved and selected by their header,
the label at the top; dragging on their empty body draws a selection box. Lines can
still be dropped anywhere on a container.

**Dragging a box into another container** moves it there, where you drop it: a VM from
one subnet into another, for example. A drop where its type can't go (a VM onto a VNet,
outside any subnet) puts it back and says why. The container grows to fit.

The inspector shows the fields Rubix can deploy for that resource. Required fields are
marked with `*`. Less common settings are under **Advanced**.

Problems are checked as you type and shown under the field, for example an address
range with host bits set or a disk with no size. The badge in the inspector header
counts the problems in the selected resource; **OK** means none.

Network settings Azure would reject are caught the same way: a subnet outside its VNet's
address range, two subnets that overlap, a virtual machine protected by more than one NSG
(Azure allows one per network interface), a subnet using more than one route table, and NSG rules with the same priority or a
priority outside 100–4096. Every NSG rule also needs an address: use `0.0.0.0/0` for any
address.

Some problems involve more than one resource. If resources end up needing each other,
for example a VNet that belongs to itself, none of them can be created first. Each
resource in the loop shows a message naming the whole loop, such as *vnet-a belongs to
vnet-b, which belongs to vnet-a*. Remove one of the links to fix it.

If the panel would cover the box you're editing, the canvas slides just enough to keep it in
view. The zoom stays as it was.

Only settings Rubix can deploy are offered. Settings that need resources Rubix can't create yet
(DDoS plans, Key Vault encryption, backup vaults) appear once those are supported.

What each resource's settings do is covered in
[Compute, storage and logs](compute.md), [Networking](networking.md) and
[Identity, access and secrets](access.md).

### A box's connections

The inspector lists the selected box's connections (for example *vm-login protected by
nsg-mgmt*). The ✕ removes one.

## Right-click menu

Right-click a box (or select it and press **Shift+F10** or the menu key):

| Action | What it does |
|---|---|
| **Edit…** | Selects the box and opens the inspector. |
| **Open terminal** (VMs) | Opens a shell on a deployed Linux VM, through Bastion. See [Terminal through Bastion](terminal.md). |
| **Check connectivity…** (VMs, scale sets, Lustre, load balancers) | Says whether traffic gets from one box to another, and which rule decides. See [Check connectivity](network-model.md#check-connectivity-from-the-canvas). |
| **Duplicate** (⌘D / Ctrl+D) | Copies the box into free space in the same container, with its outgoing connections (NSG, disks, storage). Containers can't be duplicated yet. |
| **Connect to** | Lists only the connections that are valid with this box, in either direction, such as *Mounts disk-shared* or *Reads from stdata*. NSGs, route tables and managed identities are attached in the inspector instead. |
| **Move to** | Lists the containers this box may sit in: VMs and load balancers go in subnets, subnets in virtual networks. The container grows to fit, and anything it would now cover moves right or down (whichever is the shorter move), which can push further boxes along, so nothing ends up overlapping. |
| **Resource group** | Puts the box in another resource group, or makes it follow its network again. |
| **Delete** (Delete / Backspace) | Deletes the box, everything inside it and every connection touching them. The menu says how many boxes are inside first. |

Use the arrow keys to move through the menu, → to open a submenu, ← to go back and
Esc to close it.

### Which connections are allowed

| Connection | From | To |
|---|---|---|
| protected by (in the inspector) | virtual machine, scale set or subnet | network security group |
| mounts | virtual machine | managed disk |
| reads from | virtual machine, scale set | storage account, file share, Lustre, key vault |
| writes to | virtual machine, scale set | storage account, file share, Lustre, key vault |
| routes to | load balancer | virtual machine, scale set |
| imports from and exports to | Lustre | storage account |
| sends outbound traffic through | subnet | NAT gateway |
| uses routes from (in the inspector) | subnet | route table |
| peered with | virtual network | virtual network, or an [existing one](hub.md) (one connection peers both ways) |
| uses identity (in the inspector) | virtual machine, scale set, storage account | managed identity |

Private endpoints and their DNS zones are set up from the inspector too (see
[Private endpoints](networking.md#private-endpoints)). Role grants aren't drawn as connections: they need a role, so they're made in the
inspector's Access and Roles lists (see [Access and roles](access.md#access-and-roles)).

*Deployed in* and *belongs to* aren't drawn as lines; they come from where a box sits, so
use **Move to** to change them.

## Export a picture

**File › Export…** (++shift+ctrl+e++, ++shift+cmd+e++ on a Mac) saves one of three pictures:

- **Diagram:** the whole diagram, as it's laid out.
- **Toy model:** the picture the start screen shows, made from your own diagram. See [below](#a-toy-for-your-slides).
- **Map:** the same thing flat, from above.

The formats:

| Format | Good for |
|---|---|
| **PNG** | Slides, wiki pages and tickets. Drawn at twice screen size so it stays sharp. |
| **SVG** | Docs sites and print: sharp at any size, and small. |
| **draw.io** | The diagram only. Carrying on in draw.io (or Visio, through draw.io). Containers become groups holding their boxes, so moving a VNet moves what's in it. |

For pictures you pick **Light** or **Dark** (it starts with the app's look), and whether to add
the colour legend under the diagram. The legend is off unless you tick it, and it's only offered
while boxes are coloured by category. Selection, Review marks and the canvas grid are never drawn.

The export is drawn from the diagram itself rather than captured from the screen, so it looks the
same on every computer, whatever you've zoomed or scrolled to.

### A toy for your slides

For a presentation, choose **Toy model** or **Map**. A preview shows what you'll get.

![A landing zone as a toy model, with the names of its networks and servers](assets/screenshots/export-toy.png)

- **Include the names** writes each resource's name beside it. Long names are cut short, and Rubix spreads the
  pieces out to make room. Turn it off for a cleaner picture, or when the names shouldn't be shown.
- **No background** lets your slide's own colour show through. Choose **Light** for a light slide and **Dark**
  for a dark one, so the names stay readable.
- **Include the colour legend** says which colour is networking, compute, storage and so on.

Rubix arranges the pieces itself, so the toy doesn't follow your layout on the canvas. Resource groups, NSGs, route
tables and DNS zones aren't drawn.

## Undo and redo

Every change is one step you can undo: adding from the toolbox, connecting, a field edit,
a menu action, removing a connection, or a whole drag on the canvas. Typing in one field counts as one step.

| | macOS | Windows / Linux |
|---|---|---|
| Undo | ⌘Z | Ctrl+Z |
| Redo | ⇧⌘Z | Ctrl+Shift+Z or Ctrl+Y |

The undo and redo buttons in the top bar show what they will undo or redo. Inside the
inspector the shortcuts undo diagram changes too.
