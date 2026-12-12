# Deployments

The **Deployments** page (rail) lists every Plan, Deploy and Destroy, newest first and
grouped by day: for the open diagram, or for **All diagrams**.

Each row shows the time, what ran (*Deploy (change window)* when a production change went
through one), production in red, the outcome, what the plan said (`+3 ~1 −2`: to add,
change and remove), the deployed version it kept (`v7`) and who was signed in. Outcomes:

| Outcome | Meaning |
|---|---|
| **Done** | Finished. |
| **Failed** | Stopped with an error; open it for the message and the log. |
| **Cancelled** | You cancelled it in the dock. |
| **Waiting for review** | A Deploy that stopped before applying because it deletes or replaces something. Nothing was changed. |

Open a row to see its subscription, how long it took, each resource and what happened to
it, and the full log.

Rubix keeps the record of every run in its data folder (`history/runs.jsonl`) and the
full log of the newest 200 (`history/events/`). Destroys and deleting deploys are also in
`deploy-log.jsonl`, and the designs that were deployed are the dock's **Versions** (see
[Production and live systems](production.md)).
