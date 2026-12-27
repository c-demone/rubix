// SPDX-License-Identifier: AGPL-3.0-only
#import "../theme.typ": *

#section("flask", [Tests that cost nothing])

#lead[Eleven tests, R1 to R10 and R17, at no charge: CI, demo mode, a deploy of free resources and read-only Plans against your subscription. They run first, so a problem found here never costs a live session.]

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

== Look, feel and interaction

R2 asks whether the canvas works; this test asks whether Rubix is good to use. Run it straight
after R2. It judges Rubix against two published yardsticks and its own design system:

#table(
  columns: (1.05fr, 1.7fr, 1.35fr),
  [Principle], [What it means in Rubix], [How it's judged],
  [Show what's happening], [A run, a save, a price or an answer from the Assistant always says where it is], [Feedback at once; a sign of progress for anything over 1 second],
  [Speak the user's language], [Azure's own words: resource group, subnet, NSG, plan], [No internal names, no error codes on their own],
  [Give control and a way back], [Undo for every edit, Esc and ✕ that close, Cancel for every run], [Each edit undone in one step],
  [Be consistent], [The same action looks and reads the same on every page], [Compared with the design system],
  [Prevent mistakes], [Destroy lists what goes and asks for the name; production can't be destroyed], [Try to do each one by accident],
  [Show, don't make people remember], [Names on hover, recent files, the target always in the top bar], [Nothing to copy down from one screen to the next],
  [Quick for experts], [Shortcuts, right-click, multi-select], [Common jobs done without the mouse],
  [Keep it quiet], [Diagrams look like reference architectures; detail waits in the inspector], [Nothing on screen you can't justify],
  [Help people recover], [Errors say what happened, why, and what to do], [Every message has a next step],
  [Help where it's needed], [Hints beside fields, docs one click away], [New users get unstuck alone],
)

These ten are Jakob Nielsen's usability heuristics, put in Rubix's terms. The second yardstick
is the Web Content Accessibility Guidelines, WCAG 2.2 level AA, which gives numbers: text
contrast of 4.5 to 1 (3 to 1 for large text, icons and the edges of controls), targets of at
least 24 by 24 pixels, everything reachable by keyboard with a focus ring you can see, and no
meaning carried by colour alone.

#rtest("R17", [Look, feel and interaction], tiers: ("desk",), cost: "free",
  question: [Can someone new to Rubix do real work with it, without help, without a costly mistake, and whatever their eyesight or way of working?],
  pass: [Every R17 box ticked, or its issue logged and weighed; no blocker or major left; contrast and target sizes meet WCAG 2.2 AA in both themes; at least four of five people finish all five tasks alone, with an average score of 75 or more on the usability questionnaire.],
)[
  #part("Why")[A first look on 26 December, with a tool and then by eye, found what no other test
  had: Connections drawn over its own title, a Costs page still showing sample numbers, light-theme
  text at half the contrast it needs, and no focus ring on canvas boxes.]
  #part("Setup")[Demo mode, a 1440 by 900 window, dark then light. Install the free _axe DevTools_
  browser extension and run it on the Vite dev server (`make demo`).]
  #part("With people")[Five people who draw or run Azure, one at a time, about 40 minutes each.
  You give the task, stay quiet and write down where they stop. Five is usually enough to
  find most problems #proposed.]
  #part("The score")[The System Usability Scale: ten statements, each marked 1 to 5, giving 0 to 100.
  About 68 is average; 75 is the bar for v1.0 #proposed.]
]
