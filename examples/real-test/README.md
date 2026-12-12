# Live tests on a real subscription

Small diagrams for proving Rubix against real Azure, and for demos. Each one is cheap,
deploys in minutes and is destroyed the same day. They're made by
`scripts/real-test/make_examples.py`, and CI checks that every one validates, compiles
and passes Review, so a live session only tests Azure itself.

**Budget: under USD 10 for a full session, hard ceiling USD 20.** Prices are approximate
pay-as-you-go list prices in Canada Central; check the cost pill in Rubix before deploying.

## The files

| File | What it proves | Approx. cost |
|---|---|---|
| `01-network-only.rbx` | Resource group, VNet, two subnets, NSGs and a route table: Deploy and Destroy end to end. Also used for the production, change-window, budget and retire checks | free |
| `02-one-vm-entra.rbx` | A B1s Linux VM with no public IP and Microsoft Entra ID sign-in (`az ssh vm`); NAT gateway for outbound | ≈ USD 0.06/h |
| `03-storage-private.rbx` | Storage account private only, access keys off, blob private endpoint with its `privatelink` zone; the VM reads it with its identity; logs to Log Analytics | ≈ USD 0.07/h |
| `04-bastion-dev.rbx` | Bastion Developer (free) to reach a VM with no public IP from the Azure portal | ≈ USD 0.06/h (the VM and NAT) |
| `05-peering.rbx` | Two small VNets peered, both halves | free (data transfer only) |
| `06-key-vault.rbx` | RBAC-only Key Vault, private only, vault private endpoint; audit logs to Log Analytics | ≈ USD 0.01/h |
| `07-targets.rbx` | Choose your subscription, then change it to one you can't reach: Plan and Deploy must refuse before anything runs | free |
| `08-second-subscription.rbx` | The 01 network in a second subscription, with the same connection. _Only if you have one_ | free |
| `09-bastion-terminal.rbx` | **Separate session.** Bastion Standard with Native client and a VM: *Open terminal* from Rubix | ≈ USD 0.36/h |

Log Analytics workspaces are billed per GB collected (a few MB in these tests); the
workspaces in 03 and 06 have a 1 GB daily cap anyway.

**Never in these sessions:** Azure Firewall (≈ USD 1.25/h and up), Azure Managed Lustre
(its minimum size costs hundreds a month), Bastion Premium, GPU or HPC VM sizes.

## Before you start

1. **A budget on the subscription:** USD 20 with email alerts at 50% and 100% (Azure
   portal › Cost Management › Budgets). Rubix's own budgets cover a diagram, not the whole
   subscription.
2. **A browser sign-in connection** in Rubix (Connections page) for that subscription's
   tenant. Its identity needs Contributor plus User Access Administrator (or Owner): the
   examples create role assignments, and production locks need `Microsoft.Authorization/locks/*`.
3. **Your SSH public key** on the connection (Connections page): the VMs are created with it.
4. For 09: the **Azure CLI** installed, and your private key in `ssh-agent` (`ssh-add`) or
   unencrypted in `~/.ssh`.

## Running one

For each file, the same day:

1. **File › Open** the `.rbx`. The top bar says *Choose where this deploys*: pick your
   connection and subscription, **Save**.
2. **Review** (shield in the top bar): no errors.
3. **Plan**, read it, then **Deploy**. Watch the dock; the boxes light up as Azure creates
   them.
4. **Check in the portal** (see below).
5. **Destroy**: check the list (data first), type the diagram's name. Confirm in the portal
   that the resource group is gone.

Target under an hour per file. The next day, Cost Management should show only cents.

### What to check

- **01:** names and tags in the portal; the route table on `snet-app`.
  - *Production:* switch it to **Production** (chip next to the name) and Deploy: a
    `rubix-no-delete` lock on the resource group; Destroy is off; deleting the resource
    group in the portal is refused.
  - *Change window:* delete `snet-data` on the canvas and Deploy: the change-window dialog
    opens. Type the name, **Unlock, deploy, relock**: the subnet is gone and the lock is
    back. The dock's Versions tab has a new version; `deploy-log.jsonl` says `change_window`.
  - *Budget:* set a USD 5 budget with your email and Deploy: Cost Management › Budgets lists
    `rubix-rt-01-network`.
  - *Retire:* switch back to Development (type the name), Deploy (it removes the lock),
    then Destroy.
- **02:** the VM has no public IP; `az ssh vm -n vm-rt-02 -g rg-rt-02` signs you in with
  Entra ID (grant yourself *Virtual Machine Administrator Login* on the VM first: its
  inspector › Entra sign-in › Who can sign in).
- **03:** portal › `vm-rt-03` › Run command › RunShellScript:
  `nslookup strt03data.blob.core.windows.net` returns a 10.42.x address. In the portal the
  account shows *Allow storage account key access: Disabled*, and the workspace receives
  `StorageBlobLogs` after a few minutes.
- **04:** portal › the VM › Connect › Bastion: you get a shell with no public IP.
- **05:** both peerings show *Connected*.
- **06:** the vault's networking shows public access disabled and an approved private
  endpoint; Access policies is replaced by Azure RBAC.
- **07:** change the subscription in the target picker to one your identity can't reach (or
  edit `metadata.target.scope` in the file): Plan stops at sign-in with a clear message and
  nothing runs.
- **08:** the same as 01, in the second subscription, with the same connection.

## Terminal session (09)

Bastion Standard is billed by the hour while it exists, so run 09 on its own and destroy
it within the hour:

1. Open `09-bastion-terminal.rbx`, choose the subscription, Plan, Deploy (Bastion takes
   about 10 minutes).
2. Right-click `vm-rt-09` › **Open terminal**. The first time, the Azure CLI adds its
   *bastion* extension (a minute). The Terminal tab shows `azureuser@vm-rt-09` and the
   VM's host key.
3. Try `hostname`, `df -h`, `curl -I https://www.microsoft.com` (outbound through the NAT).
4. **Disconnect**, then **Destroy**.

If it fails, the dock's Terminal tab says why (Bastion SKU, Native client off, NSG, SSH
key). The NSG in this file already allows SSH from `AzureBastionSubnet` only.

## Demos

The same files make good demos: 01 shows the whole Plan → Deploy → Destroy loop for free,
01 in production shows change windows and rollback, 03 shows private-by-default storage
with Entra-only access, and 09 shows a terminal on a VM with no public IP.

## Remaking the files

```sh
python3 scripts/real-test/make_examples.py
cd backend && go test ./rules -run TestRealTestExamples
```
