// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("ledger", [Record sheet and issue log])

#lead[One record sheet per test per run, and one issue log for the whole pass. Copy the next
two pages as many times as you need.]

Each lab procedure says what to write down at each step; it goes on the record sheet. The
issue log is the list that becomes v0.9.x patches: one line per problem, in the same format
as the running test-and-fix list (date · where · what happened · what you expected · the PR
that fixed it), so it can be copied there unchanged.

#pagebreak()
#let field(label) = box(width: 100%, {
  text(size: 7pt, weight: 800, fill: slate, tracking: 0.08em, upper(label))
  v(12pt)
  line(length: 100%, stroke: 0.5pt + rule)
})
#text(size: 8pt, weight: 800, fill: azure-text, tracking: 0.2em, [RUBIX TEST PLAN · RECORD SHEET])
#v(10pt)
#grid(columns: (1fr, 1fr, 1fr, 1fr), column-gutter: 12pt, row-gutter: 14pt,
  field[Test], field[Session], field[Date], field[Platform],
  field[Build (`rubixd --version`)], field[Engine and version], grid.cell(colspan: 2, field[Connection and subscription (name only)]),
)
#v(14pt)
#table(
  columns: (26pt, 1.6fr, 0.9fr, 0.7fr, 0.6fr, 1.7fr),
  rows: (auto,) + (19pt,) * 16,
  stroke: 0.5pt + rule,
  [Step], [What was done], [Took (min)], [Cost pill], [Pass?], [What you saw],
  ..range(16 * 6).map(_ => []),
)
#v(12pt)
#table(
  columns: (1fr, 1fr, 1fr),
  rows: (auto, 19pt, 19pt),
  stroke: 0.5pt + rule,
  [Baseline], [Rubix said], [Azure said],
  ..range(2 * 3).map(_ => []),
)
#v(12pt)
#grid(columns: (1fr, 1fr, 1fr), column-gutter: 12pt, field[Boxes ticked], field[Issues logged], field[Everything destroyed (time)])

#pagebreak()
#text(size: 8pt, weight: 800, fill: azure-text, tracking: 0.2em, [RUBIX TEST PLAN · ISSUE LOG])
#v(10pt)
#table(
  columns: (40pt, 28pt, 1fr, 1.4fr, 1.2fr, 44pt, 40pt),
  rows: (auto,) + (30pt,) * 16,
  stroke: 0.5pt + rule,
  [Date], [Test], [Where], [What happened], [What you expected], [Weight], [Fix PR],
  ..range(16 * 7).map(_ => []),
)
#v(8pt)
#text(size: 8pt, fill: slate, [Weight: *B* blocker (data lost, wrong subscription, secret in plain text, production deletable) · *M* major (doesn't do what its docs say) · *m* minor (looks or words).])
