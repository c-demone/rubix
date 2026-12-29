// The live demo on one sheet: the steps in front, the rest on the back. Build: python3 papers/live-demo/build.py
#set page(paper: "us-letter", margin: (x: 1.6cm, y: 1.4cm))
#set text(font: "Inter", size: 10pt, fill: rgb("#111827"))
#set par(leading: 0.55em)
#let azure = rgb("#0067b8")
#let mono(x) = text(font: "JetBrains Mono", size: 8.2pt, x)
#show heading.where(level: 1): it => block(below: 0.6em, text(size: 18pt, weight: "bold", it.body))
#show heading.where(level: 2): it => block(above: 0.9em, below: 0.5em, text(size: 11.5pt, weight: "bold", fill: azure, it.body))
#let tick = box(width: 8pt, height: 8pt, stroke: 0.7pt + rgb("#56657a"), radius: 1.5pt, baseline: 1pt)

= Rubix live demo: run sheet
Fifteen minutes, for cloud architects. The words to say are in the slides' speaker notes. \
#strong[Only ten minutes?] Leave out the rows marked #strong[+].

#let row(m, s, c, w) = (strong(m), s, c, w)
#table(columns: (1.35cm, 3.1cm, 1fr, 4.6cm), inset: (x: 5pt, y: 5pt), stroke: 0.5pt + rgb("#d0d8e4"), align: left + top,
  fill: (_, y) => if y == 0 { rgb("#eef4fb") },
  table.header([*Min*], [*Slide*], [*Click*], [*What should happen*]),
  ..row([0–2], [1 to 3: the problem and the job], [Slides only], []),
  ..row([2–3], [4: the templates], [Click *Secure HPC landing zone*, *Small-business web app*. Point at *My templates*.], [A picture and a price for each.]),
  ..row([3–4], [5: describe it #strong[+]], [
    1. *Blank diagram*, then the Assistant (sparkle, on the left)
    2. _Build a small web app for my shop behind a load balancer._ › *Accept*
  ], [Four mistakes sent back, then a clean design.]),
  ..row([], [Web tier], [*File* › *New from Template…* › *Web tier* › *Use this template*, *Don't Save*. \ *Choose where this deploys* › *Save*], [Demo subscription at the top.]),
  ..row([4–6], [6, 7: a rule, then the company's rules], [
    1. *Settings* › *Rule packs* › *Add pack…* › company-rules.yaml
    2. Close Settings. Click the shield, then *Explain* on one
    3. Close the Assistant. Click *Plan*
  ], [Four errors. Plan refuses.]),
  ..row([6–8], [8: join the hub], [
    1. ⌘K or Ctrl+K › *Existing virtual network*. Close the toolbox.
    2. Double-click it. Paste the ID (back of this sheet). Address space #mono[10.30.0.0/16]
    3. Right-click it › *Connect to* › *vnet-web*. Click the shield.
    4. Double-click *vnet-web*: #mono[10.40.0.0/16]
    5. Double-click *snet-app*: #mono[10.40.1.0/24]
  ], [Red after step 3: _address spaces overlap_. \ Gone after step 5. Three rule errors left.]),
  ..row([8–9], [9: the firewall], [
    1. Double-click the hub. Firewall private IP #mono[10.30.1.4]
    2. *Send all traffic through the hub firewall*. Open *Review*.
    3. Double-click *lb-web*, tick *Internal*
    4. Click *nat-web*, press Delete
  ], [The firewall appears in the hub's box. \ Two warnings about replies, gone after step 3. No errors, one warning: the hub's side is pending.]),
  ..row([9–11], [10: your own rule #strong[+]], [
    1. Show my-rule.yaml in a text editor, then add it as a pack
    2. Review: *Edit* on _Nobody owns rg-web_ › *Advanced* › Tags #mono[Owner=web-team\@example.com]
  ], [One new warning, then gone.]),
  ..row([11–12], [11: the request], [Double-click the hub › *Copy request for the hub's owner*. Paste it.], [_Copied_. Four outbound firewall rules in the request.]),
  ..row([12–13], [12: plan and deploy], [*Plan*, *Plan diff*, then *Deploy*. Talk over it.], [21 to create, 0 to change, 0 to destroy. The deploy takes about 30 seconds.]),
  ..row([13–14], [13: your agent #strong[+]], [Play the clip], [One change sent back, one accepted.]),
  ..row([14–15], [14 to 16, then questions], [Slides. Slide 17 only if someone asks.], []))

#pagebreak()
== Before
#grid(columns: (1fr, 1fr), column-gutter: 14pt, row-gutter: 8pt,
  [#tick Rubix in #strong[demo mode] (Settings › General), window full size, on #strong[Start a diagram]],
  [#tick #strong[company-rules.yaml] and #strong[my-rule.yaml] in a folder you can find quickly],
  [#tick Slides open, one clip tested on the room's screen],
  [#tick A text editor open, for my-rule.yaml and to paste the request into],
  [#tick Notifications off, screen lock off, power in],
  [#tick Run it once. Then #strong[remove both rule packs] in Settings and restart Rubix])

#block(fill: rgb("#f6f8fb"), inset: 8pt, radius: 4pt, width: 100%)[
  *The hub's ID, to paste:* \
  #mono[/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-connectivity/providers/ Microsoft.Network/virtualNetworks/vnet-hub-prod]
  #h(4pt) #text(size: 8pt, fill: rgb("#56657a"))[Also in #mono[examples/demo/hub-id.txt], which is easier to copy from.]
]

== If something goes wrong
#table(columns: (4.6cm, 1fr), inset: (x: 5pt, y: 4.5pt), stroke: 0.5pt + rgb("#d0d8e4"),
  [*A click did the wrong thing*], [⌘Z or Ctrl+Z. Every change is one step.],
  [*You're lost in the app*], [Go to the slide for that step and play its clip. They have captions and no sound, and need no internet.],
  [*The Assistant's design turns red*], [The rule packs are still there from practice. Remove them in Settings › Rule packs.],
  [*Rubix won't start*], [Do the whole demo from slides 4 to 13. The clips are one continuous run.],
  [*Running late*], [Leave out your own rule and the agent. Never leave out the plan.])

== Be straight about
Demo mode simulates the plan and the deploy, and its Assistant has a few designs ready: a real model designs its own. In the agent clip, a script plays the agent; the calls and Rubix's answers are real. Virtual WAN and shared private DNS haven't been tried against real ones yet. The company rules cover work done in Rubix, not the portal. Rubix deploys to Azure only; AWS is next, with no date. Demo mode is in the installed app from version 0.9.
