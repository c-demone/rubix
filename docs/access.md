# Identity, access and secrets

Who can reach what: managed identities, roles, signing in to VMs, and key vaults.

## Managed identities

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

## Access and roles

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

### Entra users, groups and apps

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

### Custom roles

When no built-in role fits, define your own with just the permissions a job needs. Custom
roles aren't boxes on the canvas: select a resource group and use **Custom roles › New
custom role** in its inspector (click its badge, or **Edit** beside a box's Resource group). A custom role has:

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

### On the canvas

Grants can be drawn as dashed violet lines from who to what, labelled with the roles.
They're hidden by default, since a real design has many. **View** in the top bar chooses:

- **Hide grant lines** (default): none; grants stay in the inspector.
- **Show the selected box's**: only the selected box's grants.
- **Show every grant line**: every grant, drawn on top of the diagram.
- **Access**: a view of its own, showing who can reach what, for a security review. Every grant is drawn, all
  other lines are hidden, the boxes that hold or are granted a role keep their look,
  and everything else fades. VNets and subnets stay as faint outlines
  so you can still see where things are. It only changes the view: the diagram is the
  same, and you can still select and edit any box. Roles given to Azure's own services
  (such as Lustre Blob integration) aren't diagram grants, so they don't show here.

A role on a whole resource group has a line in the **resource group view**, where the group is a
box to point at.

## Signing in with Entra ID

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

## Access keys off: Entra ID only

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

Rubix creates containers and shares through Azure Resource Manager and uses Entra ID
for anything else in storage (`storage_use_azuread`), so it doesn't need the keys either.

## Key vaults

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
  - *Private only*: no public access at all. VMs reach it through a
    [private endpoint](networking.md#private-endpoints); Review warns when it has none
    (`net.private-without-endpoint`).
- **Advanced:** tier (Standard, or Premium for HSM-backed keys), how many days deleted
  items can be recovered (7–90, default 90), and **Allow purging deleted items early**.
  Purge protection is on by default: nobody, including an attacker, can destroy a secret
  for good before the recovery period ends. Review warns if you turn it off
  (`kv.purge-protection-off`); once a vault has it, Azure won't turn it off.

Vault names are global (they become `<name>.vault.azure.net`): 3 to 24 letters, digits
and single hyphens, starting with a letter.
