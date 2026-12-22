// SPDX-License-Identifier: AGPL-3.0-only
// Rubix · Test plan for v1.0
// Build: python3 build.py            (print edition, pages in fours)
//        python3 build.py --screen   (screen edition, no notes pages)
#import "theme.typ": *

#let edition = sys.inputs.at("edition", default: "Plan for the v0.9 test pass")
#let date = sys.inputs.at("date", default: "December 2026")

#show: booklet.with(edition: edition, date: date)

#include "sections/00-about.typ"
#contents()

#counter(page).update(1)
#set page(numbering: "1")

#include "sections/01-summary.typ"
#include "sections/02-method.typ"
#include "sections/03-lab.typ"
#include "sections/04-baselines.typ"
#include "sections/05-build-canvas.typ"
#include "sections/06-access-network-review.typ"
#include "sections/07-operate-engine.typ"
#include "sections/08-assistant-install.typ"
#include "sections/09-plans-live.typ"
#include "sections/10-state-templates.typ"
#include "sections/11-costs.typ"
#include "sections/12-decisions.typ"

#show: appendices
#include "sections/a-procedures.typ"
#include "sections/b-checklist.typ"
#include "sections/c-records.typ"

#back-matter()
