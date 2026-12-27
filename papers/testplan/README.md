# Rubix · Test plan for v1.0

A print-ready booklet for the one full test pass before v1.0: 16 tests (R1 to R16) in four
tiers, a lab procedure for each, the full checklist to tick, a record sheet and an issue
log, with live-session costs in CAD. It folds in the v0.7 test plan, the running
test-and-fix list (#89 onward; each PR adds its own checks here) and the v0.8 checklist, and adds the v0.9 UI items and
baselines against what Azure reports.

```console
$ pip install typst fonttools
$ python3 build.py            # → dist/rubix-test-plan.pdf, print edition (pages in fours)
$ python3 build.py --screen   # → dist/rubix-test-plan-screen.pdf, no notes pages
```

| Path | |
| --- | --- |
| `testplan.typ` | section order |
| `theme.typ` | the look: the LUX booklet layout in Rubix's colours, type and mark, plus `rtest`, `procedure` and `check` |
| `sections/` | one file per section; lab procedures in `sections/procedures/` |
| `checklist.md` | every check, grouped by test; `build.py` turns it into appendix B (`sections/*.gen.typ`) |
| `figures/make.py` | draws the mark (from `frontend/src/components/brand/markGeometry.ts`) and the three diagrams |
| `fonts/` | Inter, Space Grotesk and JetBrains Mono, each under the SIL Open Font License |

To add or change a check, edit `checklist.md` and rebuild; the counts in the summary follow.

Prices were read on 22 December 2026 and converted at 1.4426 CAD per USD (Bank of Canada,
18 December 2026). Section 7 lists every source; Rubix's cost pill reads Azure's own price
list, so test R1 checks the booklet against it before any paid session.
