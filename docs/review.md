# Review

Review checks the diagram after every change and lists everything that needs attention
in one place, before you plan or deploy.

## The badge

The shield in the top bar shows the state of the diagram:

| Badge | Meaning |
|---|---|
| Green shield with a check | No problems |
| Red count | Errors: the diagram can't be planned or deployed until they're fixed |
| Amber count | Warnings: worth a look, but they don't block anything |
| Grey shield | rubixd isn't running, so nothing has been checked |

Click it to open or close the **Review panel**. It takes the inspector's place on the
right; press **Esc** or ✕ to close it.

Boxes with problems get a small marker in their top-left corner: red **!** for errors,
amber **▲** for warnings.

## The Review panel

Findings are grouped by severity (errors, warnings, information) and then by
[Well-Architected](https://learn.microsoft.com/azure/well-architected/) pillar:
reliability, security, cost optimization, operational excellence and performance
efficiency. Problems that stop a diagram deploying at all, such as an invalid address,
are listed under **Deployability**.

Each finding shows:

- the resource and what's wrong, with a hint on how to fix it
- for network findings, the path traffic takes (for example
  *the internet → vm-login public IP → vm-login*) and the rule that decides it
- the rule that found it (for example `schema` or `graph.loop`) and where that rule
  comes from (**Rubix** for built-in checks)

Click a finding to select its box and zoom to it. **Edit** opens the box in the
inspector, with the field highlighted. When Rubix knows the fix, **Fix** makes the change
for you as one step you can undo.

## Plan and Deploy

**Plan** and **Deploy** don't start while there are errors: the Review panel opens
instead and says what to fix. **Destroy** always works, so you can still remove what's
deployed.

## Export

**Export** saves the review as a Markdown file (`<diagram>-review.md`) with a table per
severity: resource, pillar, finding, path and rule. It's ready to paste into a design
document or a pull request.
