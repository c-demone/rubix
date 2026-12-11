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
delete or replace anything there either: Azure would refuse partway through.

## Taking a diagram out of production

This takes two separate steps:

1. Change the environment to development or test. You type the diagram's name to
   confirm, as for Destroy.
2. **Deploy.** This removes the delete locks and the `prevent_destroy` settings in
   Azure.

Only then is Destroy turned back on. A diagram that's production because of its
connection stays production until you pick another connection or turn the connection's
*Production* off.
