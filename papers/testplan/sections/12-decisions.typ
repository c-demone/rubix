// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("gate", [What the results decide])

#lead[The pass ends with one decision: tag v1.0.0, or patch and run again. This section
writes the rule down before any result exists, so it can't bend to fit.]

== The bar for v1.0 #proposed

#cards(columns: 2,
  ("check", [Every box ticked or explained], [Each of the boxes in appendix B is ticked, or has an issue in the log that is fixed and re-checked, or is marked *not run* with a reason you accept (no second subscription, for example).]),
  ("shield", [No open blocker or major], [No issue weighted blocker or major is open. Minors can ship in v1.0 and be fixed in 1.0.x, each with its own GitHub issue.]),
  ("cloud", [Sessions A to D on the final build], [The cheap live sessions pass on the commit you tag. A patch that touches deploy, state or the compiler means running the affected session again.]),
  ("flag", [E and F, or preview], [R15 and R16 pass, or their templates are labelled *preview* in the v1.0 docs and the Templates page until they do. Either is a fair release.]),
)

== What each kind of result leads to

#table(
  columns: (1fr, 1.8fr),
  [Result], [What happens next],
  [A box ticks], [Nothing. Note the build on the record sheet.],
  [Rubix is wrong], [An issue in the log and on GitHub (the Bug form, with Copy Diagnostics), a v0.9.x patch, and the test's boxes run again on the patched build.],
  [Azure disagrees with the docs], [A docs fix, or a Review rule that warns about it. Azure's behaviour is the baseline; Rubix adapts.],
  [A price is off by more than the rule], [Correct section 7, and if the cost pill was the one wrong, a pricing issue.],
  [A step can't be run], [Mark it *not run* with the reason. It counts against the bar only if the reason is Rubix's.],
)

== What's left in v0.9 before the pass starts

#table(
  columns: (1fr, 2fr),
  [Item], [From],
  [Right-side panel as one box with tabs (Inspector, Review, Assistant)], [Your notes, 5 and 19 December],
  [Header badges that fit their box at any size and zoom], [Your note, 19 December],
  [Top bar at 1440 px; dock with only the terminal; the `ComingSoon` component; the thinking mark's brightness], [The v0.9 UI review list],
  [Chat history per diagram, with Settings › Assistant › keep for N days], [Your decision, 19 December],
  [Docs review, then the automated issue triage], [After the pass, before v1.0.0],
  [Code signing and notarization], [After v1.0, as you decided on 19 December],
)

