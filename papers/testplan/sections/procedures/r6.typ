// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R6", [Operate, in demo mode],
  materials: [Demo mode with the demo connection (three made-up subscriptions); two saved diagrams; the web-tier template; a text editor for `.rbx` files; the data folder open in the Finder. About two hours.],
  lab([New diagram: press Plan before choosing a target; then pick *Demo (simulated)* and a subscription, Save, undo, Save again. Save the file and reopen it.],
    see: [Plan opens the picker; the top bar shows the subscription and connection; `metadata.target` holds IDs and names only.]),
  lab([Open the second diagram with another subscription and Plan both. Edit one file's tenant to one you have no connection for; then change it back.],
    see: [Each Plan signs in to its own subscription; the unknown tenant turns the pill red and turns Plan and Deploy off.],
    record: [The subscription named in each Plan's log.]),
  lab([Switch a diagram to Production; try Destroy; switch back (type the name, try pasting). Mark the demo connection Production, then unmark it. Plan a production diagram.],
    see: [Destroy disabled with a tooltip; paste blocked; every diagram on the connection becomes production; `rubix-no-delete` locks and `prevent_destroy` in the Plan, none in development.]),
  lab([Deploy the web-tier template, then Destroy it.],
    see: [One row per box, data first in red; the name is required; a `deploy-log.jsonl` entry and a state backup.]),
  lab([Deploy, deploy again unchanged, add a subnet and deploy; roll back to v1; undo. Set *Deployed versions kept* to 2 and deploy three changes. Open a `v000N` file.],
    see: [v1 and v2 only when the design changed; rollback is one undoable edit that keeps name, target and environment; only two versions kept.]),
  lab([Make Dev Copy…, change the copy (add, change, delete, move), Promote…. Remove the production file from the recent list and Promote again; choose a wrong diagram.],
    see: [Added, Changed and Removed by name, moves ignored; a wrong file refused by name; production keeps its name, target and environment.]),
  lab([Open Deployments for this diagram and for all; cancel a run; restart Rubix. Then Help › Copy Diagnostics and paste it into a text file.],
    see: [Runs grouped by day with outcome, counts and version, kept after restart; the diagnostics hold no password, key or user data, GUIDs end in four characters, emails show only the domain.]),
)
