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

![The environment menu next to the diagram name: development, test and production](assets/screenshots/environment-menu.png)
*The environment menu, next to the diagram's name.*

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

![The top bar of a production diagram: a red Production chip, a Prod tag on the target, and Destroy turned off](assets/screenshots/environment-production.png)
*Production is shown in red; Destroy is off.*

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
    run -. fails .-> fix["Retry or Roll back<br/><small>from the dock; locks stay on</small>"]
    log --> ver["Kept as a deployed version<br/><small>for rollback</small>"]
```

### Replacements mean downtime

A replacement deletes the old resource before creating the new one, so it's down in
between. The change window marks each one. If creating the new one fails, it stays down
until you fix it, which is what Retry and Roll back are for.

### If a change fails

Terraform has no automatic rollback: what finished stays, the rest doesn't happen, and
its state records which is which. The locks still go back (they only block deletes, so
a fix that creates or updates things deploys straight away). The dock then offers:

- **Retry:** deploy again. Many Azure failures are temporary (throttling, timeouts, a
  dependency not ready yet); the new plan shows only what's left. If it still deletes or
  replaces something, a change window opens again.
- **Roll back…:** opens the dock's **Versions** tab (below).

## Deployed versions and rollback

Each successful Deploy that changes the design keeps a copy of the design it applied: a
normal `.rbx` file you can open in Rubix. A Deploy that changes nothing in the design
(only the layout, say) doesn't add a version, and a failed Deploy never becomes one.

![The deploy dock Versions tab listing a deployed version](assets/screenshots/versions-tab.png)
*The dock's Versions tab.*

- **How many:** the newest **10** per diagram by default; *Settings › General › Deployed versions
  kept* (1–100). The oldest goes first.
- **Rolling back:** the dock's **Versions** tab lists them, newest first, with when, who
  and whether it was a change window. **Roll back to this** makes the diagram match that
  version as one undoable edit: its resources, lines and region, keeping the diagram's
  current name, target and environment. Then Plan to check it and Deploy to apply it;
  a change window opens if the rollback deletes or replaces anything. Nothing is
  redeployed without that review.

### Where Rubix keeps it

All in the Rubix data folder (`~/Library/Application Support/Rubix` on macOS,
`%APPDATA%\Rubix` on Windows, `~/.config/Rubix` on Linux, unless rubixd is started with
`--data-dir`). Files can hold secrets, so they're readable only by you.

| Path | What | Kept |
|---|---|---|
| `deployed/<diagram id>/v0007-20261211T192233Z.rbx` | The design version 7 deployed, at that UTC time | newest 10 (Settings) |
| `deployed/<diagram id>/versions.json` | Each version: number, file, time, identity, connection, subscription, environment, change window, state backup | with the files |
| `state-backups/<diagram id>/20261211T192233Z-deploy.rbxstate` | The state from just before a Destroy or deleting Deploy, [encrypted](state.md) | newest 20 |
| `deploy-log.jsonl` | Every Destroy and deleting Deploy, one JSON object per line | all |

Folders are named by the diagram's ID, not its name, so renaming a diagram keeps its
history. Version numbers are never reused. Versions are for rolling back the design;
state backups are for recovering Terraform's own records by hand, if it ever comes to
that.

## Promote: rehearse in dev, then promote

For a change you'd rather try before it touches production, work on a **dev copy**:

1. Open the production diagram and choose **File › Make Dev Copy…**. Rubix saves a new
   diagram named `<name> (dev)`: same design, a new ID, development, and no target. It
   remembers which production diagram it belongs to (`metadata.promotes_to`).
2. In the dev copy, choose a **dev subscription** in the top bar, make the change, and
   Plan and Deploy it there as often as you need. The top bar shows **Dev copy ·
   Promote…**.
3. When it works, click **Dev copy · Promote…**. Rubix finds the production diagram in
   your recent files (or asks for its file), and refuses any other diagram. It lists
   what changes by resource (added, changed, removed), lines added or removed, and the
   region if it changed. Moving boxes isn't a change.
4. **Promote** writes the dev copy's design (resources, lines, layout, region) into the
   production file. The production diagram keeps its own name, target and environment.
   Nothing is deployed.
5. **Open production diagram**, Plan to check, then Deploy. If the change deletes or
   replaces anything, a change window opens, as for any production change.

![The Promote dialog listing a removed virtual machine](assets/screenshots/promote-dialog.png)
*Promote lists what changes before it writes anything.*

A dev copy can't be production, and can't be made from another dev copy. Keep using
the same dev copy for later changes, or make a fresh one from production.

## Deploys that delete or replace, outside production

In development and test there are no locks, but a Deploy whose plan deletes or replaces
anything still **stops before applying** and lists it, data first. **Deploy and remove**
deploys again, and goes ahead only if the plan still removes exactly what you reviewed.

## State backups and the deploy log

Before every Destroy, and every Deploy that deletes or replaces something, Rubix copies
the diagram's state to `state-backups/<diagram id>/` in its data folder (the newest 20 per
diagram). The state holds secrets, so the backups are the [encrypted](state.md) files,
readable only by you.

Each Destroy and each deleting Deploy (change windows marked) is also written to `deploy-log.jsonl` in the same
folder: when, which diagram and environment, which connection and signed-in identity,
which subscription, what was removed, the backup taken, and whether it succeeded. The
[Deployments](deployments.md) page lists every run; `GET /deploy-log` returns this log, newest first.

## Taking a diagram out of production

Only for retiring a system, not for changing it (use a change window for that):

1. Change the environment to development or test. You type the diagram's name to
   confirm, as for Destroy.
2. **Deploy.** This removes the delete locks in Azure.

Only then is Destroy turned back on. A diagram that's production because of its
connection stays production until you pick another connection or turn the connection's
*Production* off.
