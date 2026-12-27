# Editing a diagram

## Add resources

Click **+** in the top bar, or press **⌘K** (Ctrl+K), to open the **toolbox**. It lists every
resource Rubix can deploy, grouped by category; type to search.

![The Add resource toolbox open beside the canvas, with categories and a search box](assets/screenshots/toolbox.png)
*The toolbox: drag a resource onto the canvas, or click to add it to the selected container.*

- **Drag** an item onto the canvas. While you drag, the containers it may go in are
  outlined: VMs and load balancers go in a subnet, subnets in a virtual network, everything
  else in a resource group. It lands in the innermost one under the pointer. Dropped
  somewhere it can't go, Rubix says where it belongs.
- **Click** an item (or press **Enter** in the search box for the first match) to add it to
  the selected container, or the first one it fits in.

New resources start valid: a free name (`vm-1`, `vm-2`…), sensible settings (for example a
small Ubuntu VM using the connection's SSH key), and for virtual networks and subnets an
address range that doesn't overlap the ones already there. The new box is selected, so the
inspector is open to change anything.

## Connect resources

Hover a box and its edges light up: drag from anywhere on its edge to another box. For a
resource group, VNet or subnet, drag from the dot at the end of its title. While you drag,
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

## Arrange containers

Boxes snap to the canvas grid as you drag them. Hover a resource group, VNet or subnet to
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

**Containers** (resource groups, VNets, subnets) are moved and selected by their header,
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

Only settings that Rubix turns into Terraform are offered. Settings that need resources
Rubix cannot create yet (DDoS plans, Key Vault encryption, backup vaults) appear once those
resources are supported. Passwords are never stored in a
diagram.

### SSH keys

A Linux VM uses **the connection's key** by default, set per connection on the
[Connections](connections.md) page. Choose **A key for this VM only** to paste a different
public key for one VM.

### Your own images

By default a VM or scale set boots Rubix's image for its **Operating system** (Ubuntu 22.04,
RHEL 9, Windows Server 2022 and so on). Under **Advanced** you can name your own instead:

- **Image resource ID** is a managed image or a **Compute Gallery** image. A gallery image
  without a version boots its latest version; add `/versions/1.2.0` to pin one.

    ```text
    /subscriptions/<id>/resourceGroups/rg-images/providers/Microsoft.Compute/galleries/gal_hpc/images/alma-hpc/versions/1.2.0
    ```

- **Marketplace image** is any Marketplace image as `publisher:offer:sku:version`, the URN
  that `az vm image list --all` prints (`version` can be `latest`).
- **Image has a purchase plan** is for images sold with a plan, such as CycleCloud and many
  vendor images. Rubix adds the plan to the VM.
- **Accept the image's terms** accepts the publisher's terms in the subscription when you
  deploy. That's needed once per subscription, so leave it off if someone already accepted them
  (`az vm image terms show --urn …` says).

**Operating system** still decides whether the VM gets Linux settings (SSH key) or Windows
settings (admin password vault), so set it to match your image.

Before Plan and Deploy, Rubix checks with your connection that:

- the image exists and the connection can read it
- a managed image is in the VM's region
- a gallery image version is replicated to that region
- a Marketplace image is offered there
- a purchase plan's terms are accepted, or will be

Anything that would fail shows in Review as `preflight.image`, and Deploy stops on it.

### Windows admin passwords

A Windows VM or scale set has no SSH key. It has an **Admin password vault** instead,
shown only when the operating system is Windows. Pick a key vault in the diagram, or
**New key vault** to add one to the VM's resource group. On deploy, Terraform generates a
24-character password and keeps it in that vault as the secret `<name>-admin-password`.
Nobody types the password, and it's never written in the diagram file or in `main.tf`.
To sign in, read the secret from the vault (it needs a role such as Key Vault Secrets
User on the vault).

- The deploying account gets **Key Vault Secrets Officer** on the vault so it can write
  the secret. Rubix waits a minute after granting it, because Azure takes that long to
  apply a new role.
- Terraform writes the secret from the machine running the deploy. If the vault is on
  *selected networks*, that machine's public address must be in its **Allowed IP
  ranges**. Review warns when it can't be (`kv.password-vault-closed`).
- The password is kept in the Terraform state, as every generated secret is. Rubix
  stores the state encrypted.
- An older diagram with a password typed into its file still deploys. Review flags it
  (`secrets.password-in-diagram`), and **Fix** moves it to the diagram's key vault when
  there is exactly one.

### Signing in with Entra ID

A VM can let people sign in with their own Microsoft Entra ID account instead of a
shared SSH key or admin password. Tick **Sign in with Entra ID** in the VM's **Sign-in**
section. Rubix adds Azure's sign-in extension (`AADSSHLoginForLinux` or
`AADLoginForWindows`) and turns on the VM's own (system-assigned) identity, which the
extension needs. You can turn the identity off again for an odd case, but then the
extension won't install, and Review says so (`vm.entra-login-no-identity`).

**Who can sign in** lists the Entra users, groups and apps allowed to sign in, as a
**user** (Virtual Machine User Login) or an **administrator** (Virtual Machine
Administrator Login). Add one there, searching your directory as in
[Entra users, groups and apps](#entra-users-groups-and-apps). Prefer groups. These are
ordinary role assignments on the VM, so they show in its Access list too. Nothing about
sign-in is drawn on the canvas: the identity badge already shows the VM has an identity.

- **Linux:** connect with `az ssh vm -n <vm> -g <resource group>`. Azure issues a
  short-lived OpenSSH certificate for your account, so no key is copied anywhere. The
  VM keeps its SSH key for the admin account.
- **Windows:** connect with Remote Desktop and your Entra account. The generated admin
  password in the key vault still works, as a break-glass account.
- The VM reaches Microsoft over HTTPS to sign people in: `login.microsoftonline.com` and
  `pas.windows.net`, plus `packages.microsoft.com` on Linux, or
  `enterpriseregistration.windows.net` and `device.login.microsoftonline.com` on Windows.
  When the VM's subnet sends its traffic through an Azure Firewall in the diagram that
  doesn't allow them, Review warns (`vm.entra-login-firewall`), and **Fix** adds an
  application rule named `entra-sign-in` for the VM's subnet.
- A sign-in role on a VM with Entra sign-in off does nothing. Review warns
  (`vm.login-role-without-entra`), and **Fix** turns sign-in on.

**Scale sets** have the same **Sign-in** section, off by default. Turning it on adds the
extension to every instance and turns on the scale set's own identity. People in **Who can
sign in** can sign in to any instance. From inside the network, connect with
`az ssh vm --ip <instance's private address>`. The three Review checks above apply to scale
sets too. Templates never turn sign-in on.

### Network security groups and route tables

As in reference architectures, NSGs and route tables aren't boxes on the canvas. A subnet
shows them as small badges in its header (a shield with the NSG's name, a route sign with
the route table's), and a VM with its own NSG shows a shield icon. Click a badge to open it.
When a box is too narrow for its header, badges show only their icon (hover for the name), then
the address range is left out, then the name is shortened.

A box's badges sit in a small tray under its icon: same-size cells, security first (NSG,
then route table), then identity. Past three, the last cell shows **+N**; hover it to
see the rest. A box only grows to fit the tray when it has badges.

- **Attach one** in the subnet's inspector: **Network security group** and **Route table**
  each offer *None*, an existing one (sharing it), or *New…*, which makes one in the same
  resource group. A VM's or scale set's inspector has **Network security group** for its
  network card. **Edit** opens the one attached.
- **An NSG's or route table's inspector** has its rules or routes, *Attached to* (with ✕
  to detach), **← resource group** and **Delete**. A route table also offers **Send all
  traffic (0.0.0.0/0) to…** each Azure Firewall, which adds or repoints its default route.
- **A resource group's inspector** lists its NSGs and route tables, including any that
  aren't attached; Review notes those (`net.unattached`), since they have no effect.

### Network security group rules

Each rule has a name, allow/deny, protocol, ports and an address range:

- **Ports:** one port (`22`), a range (`8000-8100`), or `*` for any.
- **From / To:** where traffic comes from (inbound) or goes to (outbound), as a CIDR
  (`10.0.0.0/8`) or a single IP. `0.0.0.0/0` means the whole internet and is flagged.
- **Priority:** blank numbers the rules in order from 100. Azure checks rules from the
  lowest number up; the first match wins.

### VM scale sets

A scale set is a pool of identical VMs: an HPC compute pool, a render farm, a web tier.
It takes the same size, image, SSH key and disk settings as a VM, plus:

- **Instances:** how many VMs. `0` keeps the pool defined but empty, for a scheduler
  (Slurm, CycleCloud) that grows it.
- **Size:** a new scale set starts on **Standard_D2s_v5**, because pools are usually Spot
  and Azure doesn't sell burstable B-series sizes as Spot. With Spot on, the size picker
  only lists sizes Azure sells as Spot; a Spot scale set on a B-series size is an error in
  Review, with a fix that switches it to Standard_D2s_v5.
- **Spot:** Azure's spare capacity at a large discount. Azure can take the VMs back at
  short notice, so use it for jobs that checkpoint or can rerun. Under advanced: whether
  evicted VMs are deleted (the default, nothing left to pay for) or stopped (disks kept
  and billed), and an optional price limit per VM per hour (blank pays up to the regular
  price, so price alone never evicts them).

Instances have no public IPs; reach them through a load balancer (*routes to*), a
firewall DNAT rule or Bastion. Connect the scale set to an NSG like a VM. Rubix creates it
with manual upgrades and no overprovisioning, which suits HPC pools.

### Azure Managed Lustre

A Lustre file system is fast shared scratch for HPC jobs. Add it to a subnet (at least a
/24, which can't change after it's created), then connect each VM or scale set that
mounts it with *reads from*.

- **Throughput per TiB** decides speed, and each tier has its own sizes: 40 MB/s from 48
  TiB in steps of 48, 125 MB/s from 16 in steps of 16, 250 MB/s from 8 in steps of 8, 500
  MB/s from 4 in steps of 4. Total throughput is capacity × throughput per TiB, so 16 TiB
  at 125 MB/s gives 2 GB/s. The capacity's arrows move in the tier's steps, and changing
  the tier moves the capacity onto the nearest size the new tier allows (16 TiB becomes 48
  TiB at 40 MB/s).
- **Advanced:** the availability zone (put it where the compute is) and the weekly
  30-minute maintenance window (Saturday 22:00 UTC unless you change it).

Clients reach it on TCP 988 and 1019-1023 in both directions; Review warns when an NSG or
route blocks them.

**Blob integration.** Connect the file system to a storage account (*imports from and
exports to*) to load files from Blob storage when it's created and copy results back
with export jobs. One storage account per file system. Rubix then:

- creates two private containers in the account: **Blob container** (`lustre` unless you
  change it under Advanced) for the files, and **Logs container** (`lustre-logs`) for the
  import and export logs;
- imports what's under **Import prefix** (`/`, everything, unless you change it);
- gives Azure's *HPC Cache Resource Provider*, the Microsoft service that does the
  copying, **Storage Account Contributor** and **Storage Blob Data Contributor** on the
  account, and waits a minute for them to apply before creating the file system. These
  roles are for Azure's service, so they aren't in the diagram's Access lists. Rubix
  finds the service in your tenant by its app ID, so the deploying account needs to read
  the directory (see [What the account needs](connections.md#what-the-account-needs)).

Changing the containers or prefix later replaces the file system, as it does in Azure.

### Load balancers

A load balancer has one rule: a protocol and a port it forwards to the VMs it *routes to*,
on the same port. It's **public** by default, with its own public IP. Turn on **Internal**
for traffic inside your network (between tiers, or a database cluster's front): it gets
a private address in its subnet instead, either any free one or the fixed **Private IP
address** you give it. Its backends must be in the same virtual network.

### Route table routes

A route table changes where its subnets send traffic, typically through a firewall. Each
route has a name, a destination range and a next hop:

- **Destination:** the range it applies to, such as `0.0.0.0/0` (the internet) or a
  spoke's `10.2.0.0/16`. The most specific matching route wins, and a route here replaces
  Azure's own route for exactly the same range.
- **Next hop:** *Azure Firewall* (pick one from the diagram; Rubix fills in its private
  address), *Virtual appliance (IP)* (a firewall or router VM, by its fixed private IP),
  *Internet*, *Virtual network* (stay in the subnet's VNet) or *Drop*.

Connect each subnet that should use it (*uses routes from*). A VM you route through
needs a fixed **Private IP address** and **IP forwarding** turned on (both under the VM's
advanced fields); Review warns if forwarding is off. A fixed address must be inside the
VM's subnet and not one of the five Azure keeps (the first four and the last).

### Azure Firewall

An Azure Firewall sits in a subnet that Azure requires to be named `AzureFirewallSubnet`,
at least a /26, holding nothing else and with no NSG. Add that subnet to your hub
network, select it, then add the firewall. A **Basic** firewall also needs a subnet named
`AzureFirewallManagementSubnet` (at least a /26) in the same network; Rubix gives it its
own management IP. Choose **Standard** for anything with real traffic: Basic tops out at
250 Mbps.

The firewall blocks everything no rule allows. Each rule has a kind:

- **Network:** protocol (TCP, UDP, ICMP or any), from and to address ranges (`*` for
  any) and ports.
- **Application:** HTTPS or HTTP to a list of domain names, such as `*.ubuntu.com,
  packages.microsoft.com`. Use these for updates and package mirrors instead of opening
  ports to the whole internet.
- **DNAT:** forwards one port of the firewall's public IP to a private address and port,
  such as public `2222` to a VM's `10.0.1.10:22`. The VM needs a fixed private IP. Limit
  **From** to the addresses that need it; `*` opens it to the whole internet, and Review
  treats it like a public IP on the VM.

Send subnets' traffic through it with a route table whose next hop is *Azure Firewall*.
Threat intelligence (advanced) defaults to alert and deny; Basic can only alert.

### Azure Bastion

Azure Bastion lets you sign in to VMs over SSH or RDP from the Azure portal, so they need
no public IP and no port open to the internet. One Bastion serves its virtual network and,
from the Basic SKU up, the networks peered with it.

Drop **Azure Bastion** from the toolbox onto a virtual network (or anything in it), or use
**Add Bastion** in the network's inspector. Rubix adds the subnet Azure requires,
`AzureBastionSubnet`, on the first free /26, and puts the Bastion in it, as one step you
can undo. That subnet is Bastion's alone: anything else dropped or moved into it snaps
back, and Bastion goes in no other subnet. One Bastion per virtual network.

- **SKU:** *Developer* is free but only reaches its own network and has no subnet (it sits
  in the virtual network); *Basic* is the usual choice; *Standard* adds the native client
  and scaling; *Premium* adds session recording.
- **Native client** (Standard and Premium): connect with `az network bastion ssh` or
  `tunnel` from your own terminal instead of the portal.

`AzureBastionSubnet` may have an NSG, but Bastion needs specific rules in it, so Review
doesn't ask for one. If you attach one, Review checks it has every rule Azure requires
(`bas.nsg-rules`) and its **Fix** adds the missing ones.

NSG rules take an address range, an IP, `*`, or a service tag: `Internet`,
`VirtualNetwork`, `AzureLoadBalancer`, `GatewayManager` or `AzureCloud`.

### Private endpoints

A private endpoint gives a storage account or key vault an address inside your network,
so VMs reach it without going over the internet, and the service can turn public access
off. In the storage account's or key vault's inspector, **Private endpoints** › pick the
subnet (and, for storage, what it reaches: blob, file, dfs, queue, table or web) › **Add**.
Rubix adds, in one step you can undo:

- the endpoint in that subnet, named `pe-<service>-<part>`;
- the private DNS zone for that part (`privatelink.blob.core.windows.net`, …), unless the
  diagram already has it, in the endpoint's resource group;
- the zone's link to the subnet's virtual network, so VMs there resolve the service's
  usual name to the private address.

A storage account needs one endpoint per part it's used for: blobs and file shares are
separate. For a service outside the diagram, drop **Private endpoint** from the toolbox
into a subnet and give the target's Azure resource ID (advanced), then **DNS** › add the
zone in the endpoint's inspector. Zones aren't drawn; a virtual network's inspector lists
the zones linked to it.

On the canvas an endpoint is a small round icon in its subnet, with no label: hover for
its name, what it reaches and its DNS zone. The service it reaches wears a **Private**
badge (a lock) in its badge tray, whose tooltip lists its endpoints and whether public
access is off; click it to open the first endpoint. Selecting the endpoint or the service
draws a dashed line between them and outlines the endpoint's subnet; nothing else is
drawn, so the diagram stays like a reference architecture.

Set **Network access** to *Private only* on the account or vault to turn public access
off. Review warns when a private-only service has no endpoint, and when an endpoint's zone
isn't linked to its network.

### Key vaults

A **Key vault** (toolbox › Security) holds secrets, keys and certificates. Rubix creates
vaults that are accessed with Azure roles only (RBAC), never the older access policies, so
who can read a secret shows in the vault's **Access** list like any other grant.

- **Reads from** a vault gives the VM or scale set's identity **Key Vault Secrets User**
  (read secrets), as reading storage gives a data role. Other key vault roles (Secrets
  Officer, Crypto User, Certificates Officer, …) are in the role picker.
- **Network access:**
  - *All networks* (default): any network can try; roles decide who gets in. Review notes
    it (`kv.all-networks`).
  - *Selected networks*: only the subnets of the VMs and scale sets that use the vault
    (reads from or a role on it), plus the **Allowed IP ranges** you list. Those subnets
    need the **Microsoft.KeyVault** service endpoint; Review warns when one doesn't
    (`kv.subnet-no-endpoint`) and **Fix** adds it.
  - *Private only*: no public access at all. It needs private endpoints, which come with
    private networking, so for now nothing can reach it from a VM.
- **Advanced:** tier (Standard, or Premium for HSM-backed keys), how many days deleted
  items can be recovered (7–90, default 90), and **Allow purging deleted items early**.
  Purge protection is on by default: nobody, including an attacker, can destroy a secret
  for good before the recovery period ends. Review warns if you turn it off
  (`kv.purge-protection-off`); once a vault has it, Azure won't turn it off.

Vault names are global (they become `<name>.vault.azure.net`): 3 to 24 letters, digits
and single hyphens, starting with a letter.

### Managed identities

A managed identity lets a VM, scale set or storage account sign in to other Azure services
(storage, Key Vault, Lustre) without a password or key in its configuration. There are two
kinds, and a resource can have both:

- **Its own identity** (system-assigned): Azure creates it with the resource and deletes it
  with the resource.
- **Managed identities** (user-assigned): resources of their own, so one identity can serve
  a whole pool of VMs, and the roles granted to it survive when those VMs are replaced.

Both are set in the **Identity** section of a VM's, scale set's or storage account's
inspector: tick *Its own identity*, and use **+ Use a managed identity** to pick an
existing one or make a *New identity* (in the same resource group). ✕ stops using one.

Like reference architectures, the canvas doesn't draw identities as boxes: a box with any
identity shows a small ID-card badge, and hovering it says which ("Runs as id-web and its
own identity"). A resource group's inspector lists its managed identities; click one to
see what uses it and its roles, rename it, or delete it. With the Grants view on, an
identity's grants are drawn from the boxes that run as it.

Managed identities are free. On their own they can't do anything: the roles granted to
them decide what they may access.

### Access keys off: Entra ID only

New storage accounts have their **access keys turned off**: reading or writing data
needs Microsoft Entra ID, so a VM or app gets in with its identity and a role (draw
*reads from* or *writes to*; Rubix grants the matching data role), never with a shared
key that gives full access to anyone holding it.

- **Allow access keys** (storage account inspector, advanced) turns them back on for apps
  that can only use keys or SAS tokens. Review notes it (`storage.shared-key-on`).
- **Static websites** keep their keys: Azure publishes them with the account key.
- **SMB file shares** keep their account key, because SMB mounts from Linux use it. Review
  says what dropping it takes (`storage.smb-keeps-key`): identity-based SMB (Microsoft
  Entra Kerberos or AD DS) with share-level roles, or an NFS share. NFS shares don't use
  keys, so theirs are off.

Terraform creates containers and shares through Azure Resource Manager and uses Entra ID
for anything else in storage (`storage_use_azuread`), so it doesn't need the keys either.

### Logs: Log Analytics

Drop a **Log Analytics workspace** (toolbox › Management) into a resource group and the
diagram's logs go there: Rubix adds a diagnostic setting to every storage account (blob
reads, writes and deletes), file share, key vault (audit), Azure Firewall, Bastion host
and NSG, with their metrics. Nothing is drawn: the workspace is one box, and the
settings follow from it.

- **Keep logs for** 30 days (included) up to 730.
- **Daily cap** (advanced) stops collection for the day once reached, as a guard against
  surprise bills.
- **Logs from this diagram › Not sent here** keeps a workspace without collecting into it.
  Only one workspace per diagram can collect.

A workspace has no monthly fee: it's billed per GB of logs collected and for retention
past 30 days, so the cost breakdown lists it as usage-based.

### Access and roles

A role assignment gives **who** (a principal) a **role** on **what** (the scope), as
Azure's *Access control (IAM)* does. Who is a managed identity, a VM, scale set or
storage account with its system-assigned identity on, or an existing Entra user, group
or app (below). What can be a resource group,
storage account, file share, Lustre file system, VM, scale set, managed identity or
virtual network.

The inspector shows each grant from both ends:

- **Access** (on what can be granted a role on): who has which role here. **Grant
  access** picks who and a role.
- **Roles** (on a principal): what it can reach. **Add role** picks where and a role.

Roles are grouped: **data access** first (Storage Blob Data Reader, Storage File Data
SMB Share Contributor, Virtual Machine User Login, …), then roles that **manage** one
kind of resource (Reader, Virtual Machine Contributor, Network Contributor, …), then the
**broad** ones (Contributor, Owner, User Access Administrator). Review warns when a
workload holds a broad role (`identity.privileged-role`): anyone who controls it can use
its identity. Pick the narrowest role that does the job.

#### Entra users, groups and apps

People and apps get roles too: an admin group that manages the VMs, a team that reads a
storage account, a CI pipeline's service principal. They already exist in your Microsoft
Entra ID directory, and Rubix never creates or changes them. It only grants them roles.

In an **Access** list, choose **Grant access › Who › New Entra user, group or app…**.

**Search your directory** first: type part of a name, a sign-in name or a mail address
(two letters or more), or paste an object ID. Matches come from the Microsoft Entra ID of
the connection chosen in the top bar, groups first, then apps (including managed
identities), then people. Picking one fills in the fields below. Picking someone who's
already in the diagram grants the role to that one instead of adding them twice.

Searching needs a connection whose account can read the directory (see
[What the account needs](connections.md#what-the-account-needs)). When it can't search,
it says why, and you type the details in yourself:

- **Kind**: group, user or app (service principal). Prefer groups: when someone changes
  jobs or leaves, the group's owner takes them out and the access goes with them, with no
  new deployment. Review notes roles granted to a person directly
  (`identity.grant-to-user`).
- **Name**: a label for the diagram, such as the group's display name. Azure goes by the
  object ID.
- **Object ID**: on its Overview page in Microsoft Entra ID (for an app, under
  *Enterprise applications*, not *App registrations*).

In demo mode, the search looks through a small made-up directory (*HPC admins*,
*ci-deploy*, *Jane Doe*, …), so you can try it without an Azure account.

Like custom roles, they aren't boxes on the canvas, and no grant lines are drawn for them.
Click one's name in an Access list to open it: its inspector lists its roles, **Add role**
grants another, and **Delete from diagram** removes it and its roles from the diagram
(nothing changes in Entra ID). A resource group's inspector lists the ones with roles
inside it.

#### Custom roles

When no built-in role fits, define your own with just the permissions a job needs. Custom
roles aren't boxes on the canvas: select a resource group and use **Custom roles › New
custom role** in its inspector. A custom role has:

- a **name**, unique in your directory (Azure's rule), and a description;
- **Actions**: management operations, one per line, in Azure's form
  (`Microsoft.Compute/virtualMachineScaleSets/start/action`), with `*` as a wildcard;
- **Data actions**: operations on data
  (`Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read`);
- **Except actions** and **Except data actions** (Advanced), taken back out of the
  lists above. They don't deny: another role can still allow them;
- **Can be granted on**: its resource group (default), or the whole subscription.
  Defining a role for the subscription needs permission to create roles there.

Custom roles appear at the top of the role picker, under *Custom*, wherever they can be
granted. A role's inspector shows who it's granted to, leads back to its resource group,
and has **Delete role**, which also removes every grant of it. Review warns when a custom
role allows `*` or changing who has access (`identity.broad-custom-role`).

*Reads from* and *writes to* grant access too. When a VM or scale set reads from a
storage account it gets **Storage Blob Data Reader** on it, from an SMB file share
**Storage File Data SMB Share Reader**, and from a key vault **Key Vault Secrets User**.
When it *writes to* one, it gets the role that reads and writes instead: **Storage Blob
Data Contributor**, **Storage File Data SMB Share Contributor** or **Key Vault Secrets
Officer**. A VM that both reads from and writes to the same account gets only the
writing role. NFS shares and Lustre are reached over the network, with no role either
way. The role goes to the VM's system-assigned identity if it has one, otherwise to each
managed identity it uses. These grants show in the lists marked *from reads from* or
*from writes to* and locked: remove the connection to remove them. Without any
identity, Review warns (`identity.reads-without-identity`) and **Fix** turns on its
system-assigned identity.

**On the canvas**, grants can be drawn as dashed violet lines from who to what, labelled
with the roles. They're hidden by default, since a real design has many. **Grants** in
the top bar chooses:

- **Hide grant lines** (default): none; grants stay in the inspector.
- **Selected box**: only the selected box's grants.
- **All grants**: every grant, drawn on top of the diagram.
- **Access view**: who can reach what, for a security review. Every grant is drawn, all
  other lines are hidden, the boxes that hold or are granted a role keep their look,
  and everything else fades. Resource groups, VNets and subnets stay as faint outlines
  so you can still see where things are. It only changes the view: the diagram is the
  same, and you can still select and edit any box. Roles given to Azure's own services
  (such as Lustre Blob integration) aren't diagram grants, so they don't show here.

### Choices from Azure

**Size** (VMs and scale sets), the disk type fields and **Region** offer Azure's own
choices rather than a fixed list.

**Size** opens a picker: common sizes first, then every size in the region. Type to search
(`d8s`, `hb120`, `a100`) or filter by family: **B** burstable, **D** general purpose,
**E** memory, **F** compute, **H** HPC (HB, HC, HX), **N** GPU. Each size shows its vCPUs,
memory and GPUs and its Linux pay-as-you-go price per hour; sizes your subscription can't
use are greyed out with the reason. The diagram stores the exact Azure size. Diagrams from
before v0.5, which had a Small/Medium/Large size and a separate *Exact Azure size*, open
with the exact size they deploy as.

Where the list comes from depends on the connection chosen in the top bar. A line under
the field says which source is in use and when the list was last updated.

| Connection | List |
|---|---|
| Any Azure connection | What your subscription can use in the resource's region (Azure's resource SKU list). Sizes your subscription can't use are listed with the reason, and zones it can't use are left off. |
| None, or one that can't sign in right now (a managed identity off Azure, an expired browser sign-in) | Sizes sold in the region, from Azure's public price list. |
| Demo mode, or no network | Rubix's built-in list of common sizes and regions. |

If a value isn't available, the field says so: for example *Standard_ND96asr_v4: not
available to this subscription here*, or *Standard_D8s_v6 isn't offered to your
subscription in canadacentral*. Lists are cached for a day per connection and region.
If Azure can't be reached, the last list is used and marked *couldn't refresh*.

Plan and Deploy run the same check as their **Check VM sizes & quota** step, before any
Terraform runs. It covers:

- every VM and scale set size is offered in its region and zone;
- there's regional vCPU quota for them: the family, the regional total, and Spot vCPUs for
  Spot scale sets.

If a size can't be used, Deploy stops; Plan only warns, because it changes nothing. Quota
is always a warning, because VMs already deployed from the diagram count as in use. The
check is read-only.

Review runs the same check as you edit, a moment after each change and whenever you pick
another connection, so these problems show before you click Plan. They appear as
warnings from *Your subscription* (`preflight.size`, `preflight.quota`).

### Connections

The inspector lists the selected box's connections (for example *vm-login protected by
nsg-mgmt*). The ✕ removes one.

## Right-click menu

Right-click a box (or select it and press **Shift+F10** or the menu key):

| Action | What it does |
|---|---|
| **Edit…** | Selects the box and opens the inspector. |
| **Duplicate** (⌘D / Ctrl+D) | Copies the box into free space in the same container, with its outgoing connections (NSG, disks, storage). Containers can't be duplicated yet. |
| **Connect to** | Lists only the connections that are valid with this box, in either direction, such as *Mounts disk-shared* or *Reads from stdata*. NSGs, route tables and managed identities are attached in the inspector instead. |
| **Move to** | Lists the containers this box may sit in: VMs and load balancers go in subnets, subnets in virtual networks, everything else in resource groups. The container grows to fit, and anything it would now cover moves right or down (whichever is the shorter move), which can push further boxes along, so nothing ends up overlapping. |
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
| routes to | load balancer | virtual machine |
| sends outbound traffic through | subnet | NAT gateway |
| uses routes from (in the inspector) | subnet | route table |
| peered with | virtual network | virtual network (one connection peers both ways) |
| uses identity | virtual machine, scale set, storage account | managed identity |

Role grants aren't drawn as connections: they need a role, so they're made in the
inspector's Access and Roles lists (see [Access and roles](#access-and-roles)).

*Deployed in* and *belongs to* aren't drawn as lines; they come from where a box sits, so
use **Move to** to change them.

## Export a picture

**File › Export…** (++shift+ctrl+e++, ++shift+cmd+e++ on a Mac) saves the whole diagram, as it's
laid out, in one of three formats:

| Format | Good for |
|---|---|
| **PNG** | Slides, wiki pages and tickets. Drawn at twice screen size so it stays sharp. |
| **SVG** | Docs sites and print: sharp at any size, and small. |
| **draw.io** | Carrying on in draw.io (or Visio, through draw.io). Containers become groups holding their boxes, so moving a VNet moves what's in it. |

For pictures you pick **Light** or **Dark** (it starts with the app's look), and whether to add
the colour legend under the diagram. The legend is off unless you tick it, and it's only offered
while boxes are coloured by category. Selection, Review marks and the canvas grid are never drawn.

The export is drawn from the diagram itself rather than captured from the screen, so it looks the
same on every computer, whatever you've zoomed or scrolled to.

## Undo and redo

Every change is one step you can undo: adding from the toolbox, connecting, a field edit,
a menu action, removing a connection, or a whole drag on the canvas. Typing in one field counts as one step.

| | macOS | Windows / Linux |
|---|---|---|
| Undo | ⌘Z | Ctrl+Z |
| Redo | ⇧⌘Z | Ctrl+Shift+Z or Ctrl+Y |

The undo and redo buttons in the top bar show what they will undo or redo. Inside the
inspector the shortcuts undo diagram changes too.
