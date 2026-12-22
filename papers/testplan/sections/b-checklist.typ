// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *
#import "counts.gen.typ": check-total, check-counts

#section("check", [The full checklist])

#lead[All #check-total checks, grouped by test. Tick each box on paper or with any PDF markup
tool as you go; anything that doesn't happen as written goes in the issue log in appendix C.]

The small tag at the right of each check says where it came from: `v0.5` to `v0.7` and `§`
numbers are the v0.7 test plan; `#89` to `#125` are the pull requests in the running
test-and-fix list; `part 3` and `real-test` are the live session; `v0.9` is new in this
plan; `baseline` is a comparison with Azure from section 4. The source is `checklist.md`;
edit that file, and the build regenerates this appendix.

#columns(1)[#include "b-checklist.gen.typ"]
