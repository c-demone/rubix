# Compute, storage and logs

What Rubix sets up for virtual machines, scale sets, Lustre and Log Analytics, and the choices each
one gives you. For adding, connecting and arranging boxes, see [Editing a diagram](editing.md).

## Choices from Azure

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

Plan and Deploy run the same check as their **Check VM sizes & quota** step, before anything
else runs. It covers:

- every VM and scale set size is offered in its region and zone;
- there's regional vCPU quota for them: the family, the regional total, and Spot vCPUs for
  Spot scale sets.

If a size can't be used, Deploy stops; Plan only warns, because it changes nothing. Quota
is always a warning, because VMs already deployed from the diagram count as in use. The
check is read-only.

Review runs the same check as you edit, a moment after each change and whenever you pick
another connection, so these problems show before you click Plan. They appear as
warnings from *Your subscription* (`preflight.size`, `preflight.quota`).

## SSH keys

A Linux VM uses **the connection's key** by default, set per connection on the
[Connections](connections.md) page. Choose **A key for this VM only** to paste a different
public key for one VM.

## Your own images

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

## Windows admin passwords

A Windows VM or scale set has no SSH key. It has an **Admin password vault** instead,
shown only when the operating system is Windows. Pick a key vault in the diagram, or
**New key vault** to add one to the VM's resource group. On deploy, Rubix generates a
24-character password and keeps it in that vault as the secret `<name>-admin-password`.
Nobody types the password, and it's never written in the diagram file or in `main.tf`.
To sign in, read the secret from the vault (it needs a role such as Key Vault Secrets
User on the vault).

- The deploying account gets **Key Vault Secrets Officer** on the vault so it can write
  the secret. Rubix waits a minute after granting it, because Azure takes that long to
  apply a new role.
- The secret is written from the machine running the deploy. If the vault is on
  *selected networks*, that machine's public address must be in its **Allowed IP
  ranges**. Review warns when it can't be (`kv.password-vault-closed`).
- The password is kept in the [state](state.md), as every generated secret is. Rubix
  stores the state encrypted.
- An older diagram with a password typed into its file still deploys. Review flags it
  (`secrets.password-in-diagram`), and **Fix** moves it to the diagram's key vault when
  there is exactly one.

## VM scale sets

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

## Azure Managed Lustre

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

## Logs: Log Analytics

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
