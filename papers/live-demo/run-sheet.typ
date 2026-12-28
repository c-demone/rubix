// The live demo on one page. Build: python3 papers/live-demo/build.py
#set page(paper: "us-letter", margin: (x: 1.5cm, y: 1.25cm))
#set text(font: "Inter", size: 9.8pt, fill: rgb("#111827"))
#set par(leading: 0.55em)
#let azure = rgb("#0067b8")
#let mono(x) = text(font: "JetBrains Mono", size: 8.6pt, x)
#show heading.where(level: 1): it => block(below: 0.6em, text(size: 18pt, weight: "bold", it.body))
#show heading.where(level: 2): it => block(above: 1.05em, below: 0.55em, text(size: 11.5pt, weight: "bold", fill: azure, it.body))
#let tick = box(width: 8pt, height: 8pt, stroke: 0.7pt + rgb("#56657a"), radius: 1.5pt, baseline: 1pt)

= Rubix live demo: run sheet
Ten minutes, for cloud architects. The words to say are in the slides' speaker notes.

== Before
#grid(columns: (1fr, 1fr), column-gutter: 14pt, row-gutter: 6pt,
  [#tick Rubix in #strong[demo mode] (Settings › General), window full size],
  [#tick #strong[web-app.rbx] open, #strong[Demo subscription] chosen at the top],
  [#tick Slides open, one clip tested on the room's screen],
  [#tick A blank ticket or Markdown editor ready, to paste into],
  [#tick Notifications off, screen lock off, power in],
  [#tick Run it once from start to end, then reopen web-app.rbx])

== During
#let row(m, s, c, w) = (strong(m), s, c, w)
#table(columns: (1.15cm, 3.4cm, 1fr, 4.5cm), inset: (x: 5pt, y: 5pt), stroke: 0.5pt + rgb("#d0d8e4"), align: left + top,
  fill: (_, y) => if y == 0 { rgb("#eef4fb") },
  table.header([*Min*], [*Slide*], [*Click*], [*What should happen*]),
  ..row([0–2], [1 to 3: the problem and the job], [Slides only], []),
  ..row([2–4], [4: join the hub], [
    1. ⌘K or Ctrl+K › *Existing virtual network*. Close the toolbox.
    2. Double-click it. Paste the ID below. Address space #mono[10.0.0.0/16]
    3. Right-click it › *Connect to* › *vnet-web*. Click the shield.
    4. Double-click *vnet-web*: #mono[10.30.0.0/16]
    5. Double-click *snet-app*: #mono[10.30.1.0/24]
  ], [Red after step 3: _address spaces overlap_. \ Gone after step 5.]),
  ..row([4–6], [5: the firewall], [
    1. Double-click the hub. Firewall private IP #mono[10.0.1.4]
    2. *Send all traffic through the hub firewall*. Open *Review*.
    3. Double-click *lb-web*, tick *Internal*
    4. Click *nat-web*, press Delete
  ], [The firewall appears in the hub's box. \ Two warnings about replies, gone after step 3. One left: the hub's side is pending.]),
  ..row([6–7], [6: the request], [Double-click the hub › *Copy request for the platform team*. Paste it.], [_Copied_. Four outbound firewall rules in the request.]),
  ..row([7–8], [7: the plan], [*Plan*, then *Plan diff*], [21 to create, 0 to change, 0 to destroy.]),
  ..row([8–10], [8 and 9, then questions], [Slides. Slide 10 only if someone asks.], []))

#block(fill: rgb("#f6f8fb"), inset: 8pt, radius: 4pt, width: 100%)[
  *The hub's ID, to paste:* \
  #mono[/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-connectivity/providers/ Microsoft.Network/virtualNetworks/vnet-hub-prod]
  #h(4pt) #text(size: 8pt, fill: rgb("#56657a"))[Also in #mono[examples/demo/hub-id.txt], which is easier to copy from.]
]

== If something goes wrong
#table(columns: (4.6cm, 1fr), inset: (x: 5pt, y: 4.5pt), stroke: 0.5pt + rgb("#d0d8e4"),
  [*A click did the wrong thing*], [⌘Z or Ctrl+Z. Every change is one step.],
  [*You're lost in the app*], [Go to the slide for that step and play its clip. They have captions and no sound, and need no internet.],
  [*Rubix won't start*], [Do the whole demo from slides 4 to 7. The clips are one continuous run.],
  [*Running late at minute 7*], [Skip the plan. Say "21 things to create, and the hub isn't one of them", and go to slide 8.])

== Be straight about
Demo mode simulates the plan and the deploy. Virtual WAN and shared private DNS are built, but haven't been tried against a real one yet. Rubix deploys to Azure only. Demo mode is in the installed app from version 0.9.
