# Production and live systems

A diagram that's running something real needs more than a confirmation box. Rubix
treats **production** diagrams differently, and the protection holds in Azure too, not
only in Rubix.

## Environments

Every diagram has an environment, shown next to its name in the top bar:

| Environment | What changes |
|---|---|
| **Development** (default) | Nothing: Plan, Deploy and Destroy as usual. New diagrams and templates start here. |
| **Test** | The same as development; marks the diagram as a test system. |
| **Production** | Shown in red, in the top bar and on the deploy target. Destroy is off, resource groups are locked in Azure, and Terraform won't delete what holds data. |

Click the environment to change it. It's saved in the diagram (`metadata.environment`)
and can be undone like any edit.

A **connection** can be marked production too (Connections page › *Production*). Every
diagram deployed with it then counts as production, whatever the diagram says: useful
for the identity that deploys to your production subscription.

## What production does

- **Destroy is off.** The button is disabled, and rubixd refuses a destroy for a
  production diagram, so nothing else can start one either.
- **Delete locks in Azure.** Each resource group the diagram creates gets a
  `CanNotDelete` lock (`rubix-no-delete`). Azure then refuses to delete the group or
  anything in it, whether from Rubix, the portal, the CLI or another tool. Changing
  things still works.
- **Data is kept from Terraform.** Storage accounts, disks, file shares and containers,
  Azure Managed Lustre, key vaults and their secrets get
  `lifecycle { prevent_destroy = true }`, so Terraform refuses any plan that would
  delete one, even if the lock was removed some other way.

Because the lock covers everything in the resource group, a production Deploy can't
delete or replace anything there either: Azure would refuse partway through. So Rubix
stops such a Deploy before it changes anything, shows what it would have removed, and
explains how to make the change (below).

## Deploys that delete or replace

Deploy can delete things too: a box you removed from the canvas, or a change Azure can
only make by deleting a resource and creating it again (a *replacement*, such as a new
VM size on some VMs or a renamed resource). In any environment, when the plan deletes
or replaces anything, the Deploy **stops before applying** and lists it, with anything
that holds data first. **Deploy and remove** then deploys again, and goes ahead only if
the plan still removes exactly what you reviewed.

## State backups and the deploy log

Before every Destroy, and every Deploy that deletes or replaces something, Rubix copies
the diagram's Terraform state to `state-backups/<diagram id>/` in its data folder (the
newest 20 per diagram). The state can hold secrets, so the files are readable only by
you.

Each Destroy and each deleting Deploy is also written to `deploy-log.jsonl` in the same
folder: when, which diagram and environment, which connection and signed-in identity,
which subscription, what was removed, the backup taken, and whether it succeeded. The
Deployments page will show it; until then `GET /deploy-log` returns it, newest first.

## Taking a diagram out of production

This takes two separate steps:

1. Change the environment to development or test. You type the diagram's name to
   confirm, as for Destroy.
2. **Deploy.** This removes the delete locks and the `prevent_destroy` settings in
   Azure.

Only then is Destroy turned back on. A diagram that's production because of its
connection stays production until you pick another connection or turn the connection's
*Production* off.
