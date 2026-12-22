// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("flask", [Tests that cost nothing])

#lead[Ten tests, R1 to R10, at no charge: CI, demo mode, a deploy of free resources and read-only Plans against your subscription. They run first, so a problem found here never costs a live session.]

== Build and canvas

The first two tests run before anything else: if master doesn't build on your Mac, or
the canvas misbehaves, nothing after them means much.

#rtest("R1", [Build, CI and price names], tiers: ("ci", "desk"), cost: "free",
  question: [Does master build and pass every test on your Mac, and do Rubix's price names still match Azure's live price list?],
  pass: [`make test`, `make smoke` and `make docs-build` pass; `make price-check` prices every resource in Canada Central and East US; this booklet's prices agree with the cost pill within 10%.],
)[
  #part("Why")[CI runs on Linux and Windows runners; your Mac is where the app is used. The
  price check isn't in CI because it needs the internet, and a renamed meter at Microsoft
  shows up as *no price* in the cost pill, which would make every cost test after this one
  meaningless.]
  #part("Setup")[A clean checkout of the commit you'll tag, `npm ci`, Go and Node as in CI.
  The price check reads Azure's public list and needs no sign-in.]
  #part("Also covers")[`make azure-enums` (no git changes), `make screenshots`, `make
  demo-videos`, and the docs read-through, so the docs are checked against the same build.]
]

#rtest("R2", [Drawing on the canvas], tiers: ("desk",), cost: "free",
  question: [Does editing the canvas behave as the docs say, in light and dark, including the v0.9 tabbed panel and badges that fit their box?],
  pass: [Every R2 box in appendix B ticked; no layout breaks at 1440 px; nothing overflows its box at any zoom.],
)[
  #part("Why")[The canvas is where you'll spend all your time with Rubix. It's also where
  React state bugs hide: the blank-canvas crash on 19 December (a legend selector building a
  new list on every render) was found by hand, not by a test.]
  #part("Setup")[Demo mode (the app from `make app`, with each diagram's target set to *Demo
  (simulated)*), the HPC cluster template, and a diagram of 40 resources or more for the loader.
  The Azure icon pack needs the internet.]
  #part("Covers")[Selection, containers, lines, the VM size picker, badges and line labels,
  the loader, category colours, the icon pack, PNG, SVG and draw.io export, and the v0.9 UI
  review items once they land.]
]
