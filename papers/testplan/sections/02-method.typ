// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("compass", [How each test works])

#lead[Every test is written the same way: a question that could have the wrong answer, a
setup someone else could repeat, steps with what you should see, and a rule written before
the run that says whether it passed. A test that fails is good news found early; it becomes
an issue, a patch and a second run.]

#fig("loop", [The loop every test follows. Anything unexpected becomes an issue, and the test runs again on the patched build.])

== Four tiers, cheapest first

#fig("tiers", [The four tiers. CI already runs on every push; this plan adds the three hands-on tiers above it.])

The order matters for money and for time. A broken canvas found in demo mode costs nothing;
the same bug found halfway through the landing-zone session costs a firewall hour. So the
pass runs the desk tests first (R1 to R9 and R17), then the read-only Plans (R10), and only then the
live sessions, cheapest first (R7's free loop, then sessions A to F).

== The rules of the pass

#cards(columns: 2,
  ("gate", [One build for the whole pass], [Every test runs on the same commit of master, built on your Mac (`rubixd --version` on every record sheet). A patch starts a new build; tests it touches run again on it.]),
  ("ledger", [Tick, or write it down], [A box is ticked only when what it says happened. Anything else goes in the issue log with where, what happened, what you expected and the build. A box is never ticked "mostly".]),
  ("flag", [Issues have a weight], [*Blocker:* data lost, the wrong subscription touched, a secret written in plain text, production deletable. *Major:* a feature doesn't do what its docs say. *Minor:* looks or words. #proposed]),
  ("coin", [Money only on the final build], [Live sessions wait until every desk test passes on the build you'd tag, so a patch never forces a second paid run of the same session.]),
)

== What a test looks like in this booklet

Sections 5 and 6 give each test its question, the rule for passing, why it matters and how
it's set up. Appendix A has its lab procedure: numbered steps, the exact command, what you
should see and what to record. Appendix B is the full checklist, every box grouped by test,
with a small tag naming where each check came from (`v0.7 §2`, `#113`, `v0.9`, `baseline`).
Appendix C is the record sheet and the issue log, to print and copy.

#callout(kind: "decided", title: [Your rule from 18 December])[
  No test passes until Rubix is ready for v1.0, to save tokens and time; feature PRs keep
  their own unit and CI tests in the meantime. Everything the pass turns up ships as v0.9.x
  patches.
]
