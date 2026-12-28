// The live demo on one page. Build: python3 papers/live-demo/build.py
#set page(paper: "us-letter", margin: (x: 1.5cm, y: 1.05cm))
#set text(font: "Inter", size: 9.6pt, fill: rgb("#111827"))
#set par(leading: 0.55em)
#let azure = rgb("#0067b8")
#let mono(x) = text(font: "JetBrains Mono", size: 8.2pt, x)
#show heading.where(level: 1): it => block(below: 0.6em, text(size: 18pt, weight: "bold", it.body))
#show heading.where(level: 2): it => block(above: 0.9em, below: 0.5em, text(size: 11.5pt, weight: "bold", fill: azure, it.body))
#let tick = box(width: 8pt, height: 8pt, stroke: 0.7pt + rgb("#56657a"), radius: 1.5pt, baseline: 1pt)

= Rubix live demo: run sheet
Ten minutes, for cloud architects. The words to say are in the slides' speaker notes.

== Before
#grid(columns: (1fr, 1fr), column-gutter: 14pt, row-gutter: 6pt,
  [#tick Rubix in #strong[demo mode] (Settings › General), window full size],
  [#tick #strong[web-app.rbx] open, #strong[Demo subscription] chosen, #strong[company-rules.yaml] within reach],
  [#tick Slides open, one clip tested on the room's screen],
  [#tick A blank ticket or Markdown editor ready, to paste into],
  [#tick Notifications off, screen lock off, power in],
  [#tick Run it once, then reopen web-app.rbx and #strong[remove the rule pack]])

== During
#let row(m, s, c, w) = (strong(m), s, c, w)
#table(columns: (1.15cm, 3.4cm, 1fr, 4.5cm), inset: (x: 5pt, y: 4pt), stroke: 0.5pt + rgb("#d0d8e4"), align: left + top,
  fill: (_, y) => if y == 0 { rgb("#eef4fb") },
  table.header([*Min*], [*Slide*], [*Click*], [*What should happen*]),
  ..row([0–2], [1 to 4: the problem, the job and a rule], [Slides only], []),
  ..row([2–3], [5: the rules], [
    1. *Settings* › *Rule packs* › *Add pack…* › company-rules.yaml
    2. Close Settings. Click the shield, then *Plan*
  ], [Four errors. Plan refuses.]),
  ..row([3–5], [6: join the hub], [
    1. ⌘K or Ctrl+K › *Existing virtual network*. Close the toolbox.
    2. Double-click it. Paste the ID below. Address space #mono[10.0.0.0/16]
    3. Right-click it › *Connect to* › *vnet-web*. Click the shield.
    4. Double-click *vnet-web*: #mono[10.30.0.0/16]
    5. Double-click *snet-app*: #mono[10.30.1.0/24]
  ], [Red after step 3: _address spaces overlap_. \ Gone after step 5. Three rule errors left.]),
  ..row([5–7], [7: the firewall], [
    1. Double-click the hub. Firewall private IP #mono[10.0.1.4]
    2. *Send all traffic through the hub firewall*. Open *Review*.
    3. Double-click *lb-web*, tick *Internal*
    4. Click *nat-web*, press Delete
  ], [The firewall appears in the hub's box. \ Two warnings about replies, gone after step 3. No errors, one warning: the hub's side is pending.]),
  ..row([7–8], [8: the request], [Double-click the hub › *Copy request for the hub's owner*. Paste it.], [_Copied_. Four outbound firewall rules in the request.]),
  ..row([8–9], [9: the plan], [*Plan*, then *Plan diff*], [21 to create, 0 to change, 0 to destroy.]),
  ..row([9–10], [10 and 11, then questions], [Slides. Slide 12 only if someone asks.], []))

#block(fill: rgb("#f6f8fb"), inset: 8pt, radius: 4pt, width: 100%)[
  *The hub's ID, to paste:* \
  #mono[/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-connectivity/providers/ Microsoft.Network/virtualNetworks/vnet-hub-prod]
  #h(4pt) #text(size: 8pt, fill: rgb("#56657a"))[Also in #mono[examples/demo/hub-id.txt], which is easier to copy from.]
]

== If something goes wrong
#table(columns: (4.6cm, 1fr), inset: (x: 5pt, y: 4.5pt), stroke: 0.5pt + rgb("#d0d8e4"),
  [*A click did the wrong thing*], [⌘Z or Ctrl+Z. Every change is one step.],
  [*You're lost in the app*], [Go to the slide for that step and play its clip. They have captions and no sound, and need no internet.],
  [*Rubix won't start*], [Do the whole demo from slides 5 to 9. The clips are one continuous run.],
  [*Running late at minute 8*], [Skip the plan. Say "21 things to create, and the hub isn't one of them", and go to slide 10.])

== Be straight about
Demo mode simulates the plan and the deploy. Virtual WAN and shared private DNS haven't been tried against real ones yet. The company rules cover work done in Rubix, not the portal. Rubix deploys to Azure only; AWS is next, with no date. Demo mode is in the installed app from version 0.9.
