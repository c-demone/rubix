// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R1", [Build, CI and price names],
  materials: [Your Mac with Go, Node and Python as in CI; a clean checkout of the commit you'll tag; Chromium for Playwright; internet access for the price list. About an hour.],
  lab([Get master and install the frontend's packages from the lock file.],
    cmd: ```sh
git checkout master && git pull --ff-only
cd frontend && npm ci && cd ..
```,
    record: [The commit hash, and `rubixd --version` once built.]),
  lab([Run every test, then the smoke test, which opens the real app in Chrome in demo mode.],
    cmd: ```sh
make test
make smoke
```,
    see: [Go vet and race tests, lint, frontend tests and the build all pass; the smoke test reports no page errors and the Assistant reviews the open diagram.],
    record: [Pass or fail, and the minutes each took.]),
  lab([Open the commit's CI run on GitHub (Actions › ci).],
    see: [Every job green: backend on Linux and Windows, golden validate, templates with both engines, static checks, frontend, smoke.]),
  lab([Check every price name against Azure's live list, in two regions and currencies.],
    cmd: ```sh
make price-check
make price-check ARGS="-region eastus -currency USD"
```,
    see: [Both end with *All N resources priced*.],
    record: [N, and any candidate names it prints for a resource it couldn't price.]),
  lab([Open real-test 02 and 09 in demo mode and read the cost pill's hourly figures for the B1s, the NAT gateway and Bastion Standard. Compare them with section 7.],
    see: [Each within 10% of the booklet's table.],
    record: [The three pairs of figures. If one is off, correct section 7 before any live session.]),
  lab([Optional checks, then the docs.],
    cmd: ```sh
make azure-enums && git status --short   # no changes
make screenshots
make demo-videos
make docs-build
```,
    see: [`ok …/ir` and a clean tree; screenshots and videos written without errors; the docs build with no warnings.],
    record: [Anything that differs. Read the pages each release touched against the screenshots.]),
)
