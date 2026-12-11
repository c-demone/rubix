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
| **Production** | Shown in red, in the top bar and on the deploy target. Destroy is off, resource groups are locked in Azure, and changes that delete or replace go through a change window. |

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
- **Data needs an explicit release.** Rubix won't delete a storage account, disk, file
  share or container, Azure Managed Lustre, key vault or vault secret in production
  unless you release that one resource in a change window. While a change window
  applies, everything you didn't release keeps `lifecycle { prevent_destroy = true }`,
  so Terraform itself refuses to delete it.

Editing is never locked: a production diagram can be changed on the canvas at any time,
like any drawing. The locks only matter when a Deploy would delete or replace something.

## Changing production: the change window

A Deploy that only creates or changes things works as usual, and the locks stay on. A
Deploy whose plan **deletes or replaces** anything (a box removed from the canvas, or a
change Azure can only make by replacing, such as some VM size changes) stops before
applying and opens a **change window**:

1. Review the list of what goes, data first.
2. Tick each data-holding resource you agree to lose.
3. Type the diagram's name (pasting is blocked).

Then one run does it all: it removes Rubix's delete locks, plans the change again (it
must match what you reviewed, or nothing is applied), applies it, and puts the locks
back. The locks go back **even if the change fails** or you cancel it. The diagram stays
production throughout: there's no need to take it out of production to change it.

```mermaid
flowchart TD
    dev["Dev copy (optional)<br/><small>rehearse in a dev subscription</small>"] -- Promote --> prod["Production diagram<br/><small>edit any time, never locked</small>"]
    prod --> plan["Plan<br/><small>lists deletes and replaces</small>"]
    plan --> q{"Deletes or replaces?"}
    q -- No --> normal["Normal deploy<br/><small>locks stay on</small>"]
    q -- Yes --> cw["Change window<br/><small>review list, release data, type name</small>"]
    cw --> run["Unlock, apply, relock<br/><small>one run; relock even on failure</small>"]
    run --> log["Logged and backed up<br/><small>who, what, when, state</small>"]
```

## Deploys that delete or replace, outside production

In development and test there are no locks, but a Deploy whose plan deletes or replaces
anything still **stops before applying** and lists it, data first. **Deploy and remove**
deploys again, and goes ahead only if the plan still removes exactly what you reviewed.

## State backups and the deploy log

Before every Destroy, and every Deploy that deletes or replaces something, Rubix copies
the diagram's Terraform state to `state-backups/<diagram id>/` in its data folder (the
newest 20 per diagram). The state can hold secrets, so the files are readable only by
you.

Each Destroy and each deleting Deploy (change windows marked) is also written to `deploy-log.jsonl` in the same
folder: when, which diagram and environment, which connection and signed-in identity,
which subscription, what was removed, the backup taken, and whether it succeeded. The
Deployments page will show it; until then `GET /deploy-log` returns it, newest first.

## Taking a diagram out of production

Only for retiring a system, not for changing it (use a change window for that):

1. Change the environment to development or test. You type the diagram's name to
   confirm, as for Destroy.
2. **Deploy.** This removes the delete locks in Azure.

Only then is Destroy turned back on. A diagram that's production because of its
connection stays production until you pick another connection or turn the connection's
*Production* off.
