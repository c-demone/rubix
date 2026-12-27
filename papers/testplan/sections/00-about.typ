// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#page(header: none, footer: none, {
  v(1fr)
  text(size: 8pt, weight: 800, fill: azure-text, tracking: 0.2em, [ABOUT THIS PLAN])
  v(8pt)
  text(font: display, size: 19pt, weight: 600, fill: ink, tracking: -0.01em, [How Rubix will be tested before v1.0, what each test must show, and what it costs])
  v(12pt)
  block(width: 400pt, [
    Rubix makes promises: a diagram compiles to the Terraform you meant, Review catches what
    would hurt you, production can't be deleted by accident, state never sits in plain text,
    and what the cost pill says is what Azure bills. This plan turns each promise into a test,
    checked against what Azure itself reports, on one person's Mac and one personal
    subscription.

    It covers Rubix v0.8.0 (tagged 19 December 2026) and the v0.9 changes still to come. It
    gathers the v0.7 test plan, the running test-and-fix list (every PR from \#89 to \#125)
    and the v0.8 checklist into one booklet; nothing from them is dropped. Nothing here has
    been run yet, and no money has been spent.
  ])
  v(16pt)
  text(size: 8pt, weight: 800, fill: slate, tracking: 0.12em, [HOW TO READ THE MARKS])
  v(8pt)
  table(
    columns: (auto, 1fr), stroke: none, inset: (x: 0pt, y: 5pt), column-gutter: 10pt,
    table.header([], []),
    tier-chip("ci"), [Runs on every push in GitHub Actions. Already exists; the test only confirms it's green.],
    tier-chip("desk"), [Runs at your desk in demo mode or against files. Free, nothing in Azure.],
    tier-chip("read"), [Signs in to your subscription and runs Plans only. Free; creates nothing.],
    tier-chip("live"), [Deploys to your subscription and destroys the same day. Costs cents.],
    tier-chip("dear"), [Deploys something that costs more than a dollar an hour. Run alone, with a timer.],
    decided, [A bar already set in Rubix's own docs or by you, such as "under USD 10 a session".],
    proposed, [A number or rule this plan suggests, to be confirmed or changed by you.],
  )
  v(16pt)
  text(size: 8pt, fill: slate, [
    Prices were read on 22 December 2026 and converted at 1.4426 CAD per USD, the Bank of
    Canada rate for 18 December 2026 that the LUX test plan also uses. Azure's own price list
    couldn't be reached from where this plan was written, so section 7 names the
    third-party sources used; Rubix's cost pill reads Azure's list directly, and test R1 checks
    the two against each other before any money is spent.
  ])
  v(1fr)
})
