// The live demo's slides, with the clips inside so they play without internet.
//   python3 scripts/live-demo/clips.py && node scripts/live-demo/deck.js
// Writes build/live-demo/rubix-live-demo.pptx. The words to say are in the speaker notes.
// Needs pptxgenjs (npm install pptxgenjs). Colours are Rubix's own (docs/design-system.md).
const fs = require("fs"), path = require("path")
const pptxgen = require("pptxgenjs")
const { applyTheme } = require("./theme.js")

const ROOT = path.resolve(__dirname, "../.."), OUT = path.join(ROOT, "build/live-demo")
const THEME = {
  name: "Rubix", headFontFace: "Arial", bodyFontFace: "Arial",
  colors: { dk1: "0A0C10", lt1: "F2F5FA", dk2: "1A212C", lt2: "AEBBCB", accent1: "50A8FF", accent2: "2FD0E4", accent3: "FFD54F", accent4: "69F0AE", accent5: "B69CFF", accent6: "FF7A80", hlink: "50A8FF", folHlink: "B69CFF" },
}
const pres = new pptxgen()
pres.layout = "LAYOUT_WIDE"
pres.title = "Rubix live demo"
pres.author = "Chris Demone"
pres.theme = { headFontFace: THEME.headFontFace, bodyFontFace: THEME.bodyFontFace }
const C = pres.SchemeColor
const BG = C.text1, WHITE = C.background1, PANEL = C.text2, DIM = C.background2
const b64 = (f, type) => `${type};base64,` + fs.readFileSync(f).toString("base64")
const MARK = b64(path.join(ROOT, "docs/assets/images/rubix-mark.png"), "image/png")

const title = { x: 0.6, y: 0.4, w: 12.1, h: 0.85, fontSize: 32, bold: true, color: WHITE, valign: "middle", align: "left", margin: 0 }
const corner = [{ image: { data: MARK, x: 12.35, y: 6.86, w: 0.38, h: 0.42 } }]
pres.defineSlideMaster({ title: "Opening", background: { color: BG }, objects: [
  { placeholder: { options: { name: "title", type: "title", x: 0.6, y: 2.25, w: 5.6, h: 1.75, fontSize: 44, bold: true, color: WHITE, valign: "bottom", align: "left", margin: 0 }, text: "Title" } },
  { placeholder: { options: { name: "body", type: "body", x: 0.6, y: 4.2, w: 5.2, h: 1.1, fontSize: 20, color: DIM, valign: "top", margin: 0 }, text: "Subtitle" } } ] })
pres.defineSlideMaster({ title: "Picture", background: { color: BG }, objects: [...corner,
  { placeholder: { options: { name: "title", type: "title", ...title }, text: "Title" } } ] })
pres.defineSlideMaster({ title: "Clip", background: { color: BG }, objects: [...corner,
  { placeholder: { options: { name: "title", type: "title", ...title }, text: "Title" } },
  { placeholder: { options: { name: "body", type: "body", x: 10.75, y: 1.5, w: 2.05, h: 4.9, fontSize: 18, color: WHITE, valign: "top", margin: 0, paraSpaceAfter: 18 }, text: "Points" } } ] })

const text = (s, t, o) => s.addText(t, { isTextBox: true, margin: 0, color: WHITE, ...o })
/** A Rubix box: rounded, a tint of its colour, its name and one line under it. */
function box(s, name, x, y, w, h, c, label, sub, o = {}) {
  s.addShape(pres.ShapeType.roundRect, { objectName: name, x, y, w, h, rectRadius: 0.09, fill: { color: PANEL }, line: { color: c, width: o.width ?? 1.5, dashType: o.dash } })
  text(s, [{ text: label, options: { bold: true, breakLine: !!sub } }, ...(sub ? [{ text: sub, options: { color: DIM, fontSize: (o.size ?? 16) - 2 } }] : [])],
    { objectName: `${name} label`, x: x + 0.15, y, w: w - 0.3, h, fontSize: o.size ?? 16, valign: "middle", align: "left" })
}
const line = (s, name, x, y, w, h, c, o = {}) => s.addShape(pres.ShapeType.line, { objectName: name, x, y, w, h, flipV: o.flipV, line: { color: c, width: o.width ?? 2, endArrowType: o.arrow === false ? "none" : "triangle", dashType: o.dash } })
function container(s, name, x, y, w, h, c, label) {
  s.addShape(pres.ShapeType.roundRect, { objectName: name, x, y, w, h, rectRadius: 0.12, fill: { color: c, transparency: 93 }, line: { color: c, width: 1.5, dashType: "dash" } })
  text(s, label, { objectName: `${name} label`, x: x + 0.25, y: y + 0.12, w: w - 0.5, h: 0.4, fontSize: 16, bold: true, color: c, valign: "middle" })
}
const badge = (s, n, x, y, c) => s.addText(String(n), { objectName: `Step ${n}`, shape: pres.ShapeType.ellipse, x, y, w: 0.5, h: 0.5, fill: { color: c }, color: BG, bold: true, fontSize: 18, align: "center", valign: "middle", margin: 0 })

function clip(section, file, heading, points, notes) {
  const s = pres.addSlide({ masterName: "Clip", sectionTitle: section })
  s.addText(heading, { placeholder: "title" })
  s.addMedia({ type: "video", path: path.join(OUT, `${file}.mp4`), cover: b64(path.join(OUT, `${file}.png`), "image/png"), x: 0.6, y: 1.45, w: 9.75, h: 5.484, objectName: `Clip ${file}`, altText: `${heading}: a recording of the app` })
  s.addText(points.map((p, i) => ({ text: p, options: { breakLine: i < points.length - 1 } })), { placeholder: "body" })
  s.addNotes(notes)
}

// ── Open ────────────────────────────────────────────────────────────────────
pres.addSection({ title: "Open" })
{
  const s = pres.addSlide({ masterName: "Opening", sectionTitle: "Open" })
  s.addImage({ data: MARK, x: 0.6, y: 1.1, w: 0.82, h: 0.92, altText: "The Rubix mark" })
  s.addText("The diagram is the deployment", { placeholder: "title" })
  s.addText("Rubix: draw Azure, check it, deploy it", { placeholder: "body" })
  s.addImage({ data: b64(path.join(OUT, "0-start.crop.png"), "image/png"), x: 6.63, y: 0, w: 6.7, h: 7.5, altText: "A small web app drawn in Rubix" })
  s.addNotes(`BEFORE YOU START: Rubix open in demo mode with web-app.rbx, this deck on slide 1. The run sheet has the full list.

SAY (30 seconds)
This is Rubix. You draw your Azure architecture, and that drawing is what gets deployed. I'll show you by doing the thing we all have to do: taking an app that works on its own and joining it to the company network.`)
}
{
  const s = pres.addSlide({ masterName: "Picture", sectionTitle: "Open" })
  s.addText("The drawing and the real thing drift apart", { placeholder: "title" })
  const side = (x, c, label, real) => {
    container(s, label, x, 1.6, 5.75, 3.75, c, label)
    box(s, `${label} load balancer`, x + 0.35, 2.75, 1.5, 0.8, C.accent2, "Load balancer", null, { size: 14 })
    line(s, `${label} to web 1`, x + 1.85, 2.75, 0.65, 0.4, DIM, { flipV: true })
    line(s, `${label} to web 2`, x + 1.85, 3.15, 0.65, 0.75, DIM)
    box(s, `${label} web 1`, x + 2.5, 2.35, 1.3, 0.8, C.accent1, "web-1")
    box(s, `${label} web 2`, x + 2.5, 3.5, 1.3, 0.8, C.accent1, "web-2")
    if (real) {
      box(s, "The test server nobody drew", x + 4.05, 2.35, 1.4, 0.8, C.accent6, "test-vm", "never drawn")
      box(s, "The port nobody drew", x + 4.05, 3.5, 1.4, 0.8, C.accent6, "Port 22", "open to all")
      line(s, "Open port to web 2", x + 3.8, 3.9, 0.25, 0, C.accent6, { arrow: false })
    }
  }
  side(0.6, C.accent2, "The diagram", false)
  side(6.95, C.accent3, "What's running", true)
  text(s, "Drawn in one tool, built again in another, then changed in the portal.", { objectName: "Why", x: 0.6, y: 5.75, w: 11.5, h: 0.6, fontSize: 22, color: DIM, valign: "middle" })
  s.addNotes(`SAY (45 seconds)
We've all seen this. The diagram goes in a document on day one. Someone builds it again in Terraform. Then a test server appears, a port gets opened, and the diagram never hears about it.
In Rubix there's one file. The drawing is the source, and it writes the Terraform.

CLICK: next.`)
}
{
  const s = pres.addSlide({ masterName: "Picture", sectionTitle: "Open" })
  s.addText("Today: a working app has to join the company network", { placeholder: "title" })
  container(s, "Hub", 0.6, 1.75, 3.7, 3.4, C.accent5, "Hub · platform team")
  box(s, "Hub firewall", 1.0, 2.65, 2.9, 0.85, C.accent6, "Firewall", "all traffic passes it")
  box(s, "Hub network", 1.0, 3.85, 2.9, 0.85, C.accent5, "10.0.0.0/16", "their addresses")
  line(s, "Peering", 4.3, 3.45, 1.55, 0, WHITE, { dash: "dash", arrow: false })
  text(s, "peering", { objectName: "Peering label", x: 4.3, y: 3.0, w: 1.55, h: 0.35, fontSize: 16, color: DIM, align: "center" })
  container(s, "Spoke", 5.85, 1.75, 6.9, 3.4, C.accent2, "Our web app · us")
  box(s, "App load balancer", 6.2, 2.95, 1.9, 0.95, C.accent2, "Load balancer", "public")
  line(s, "To web 1", 8.1, 2.95, 0.65, 0.45, DIM, { flipV: true })
  line(s, "To web 2", 8.1, 3.4, 0.65, 0.8, DIM)
  box(s, "Web 1", 8.75, 2.5, 1.5, 0.85, C.accent1, "web-1")
  box(s, "Web 2", 8.75, 3.8, 1.5, 0.85, C.accent1, "web-2")
  box(s, "Storage", 10.8, 3.15, 1.6, 0.85, C.accent4, "Storage")
  line(s, "Web 1 to storage", 10.25, 2.92, 0.55, 0.5, DIM)
  line(s, "Web 2 to storage", 10.25, 3.75, 0.55, 0.5, DIM, { flipV: true })
  ;[["The addresses can't clash", C.accent3], ["Traffic must use their firewall", C.accent6], ["The hub's owner has to agree", C.accent5]].forEach(([t, c], i) => {
    const x = 0.6 + i * 4.1
    badge(s, i + 1, x, 5.75, c)
    text(s, t, { objectName: `Step ${i + 1} text`, x: x + 0.65, y: 5.75, w: 3.35, h: 0.5, fontSize: 18, valign: "middle" })
  })
  s.addNotes(`SAY (45 seconds)
Here's the job. Our app works on its own. The company has a hub, and a platform team owns it. Three things go wrong here every time: the addresses clash, the traffic has to go through their firewall, and we can't touch the hub, so we have to ask.
Let's do all three.

CLICK: switch to Rubix, with web-app.rbx open. Stay in Rubix for the next four slides if it's going well. If anything fails, come back here and play the clip.`)
}

// ── Live ────────────────────────────────────────────────────────────────────
pres.addSection({ title: "Live demo" })
clip("Live demo", "1-join", "Rubix catches the address clash while you draw",
  ["The hub is read, never changed", "Azure would refuse this peering", "Found on the drawing, not in a failed deploy"],
  `LIVE (about 2 minutes)
1. Cmd+K (Ctrl+K), click Existing virtual network, close the toolbox.
2. Double-click it. Paste the hub's ID from the run sheet. Address space: 10.0.0.0/16.
3. Right-click the hub, Connect to, vnet-web.
4. Click the shield. Read the error out loud: both networks use 10.0.0.0/16.
5. Double-click vnet-web's name: 10.30.0.0/16. Double-click snet-app's name: 10.30.1.0/24.
6. Back to Review: the clash is gone.

SAY
In Terraform you'd find this out when the deployment fails. Here it's found while it's still a drawing.

IF IT FAILS: click the picture to play the clip. 34 seconds, no sound.`)
clip("Live demo", "2-firewall", "One click sends traffic through the hub's firewall",
  ["The route follows the hub if its firewall moves", "Review sees that replies would get lost", "The fix is one tick"],
  `LIVE (about 2 minutes)
1. Double-click the hub. Firewall private IP: 10.0.1.4. The firewall appears in the box.
2. Click Send all traffic through the hub firewall.
3. Open Review. Read the warning: replies go another way.
4. Double-click lb-web and tick Internal.
5. Click nat-web and press Delete.
6. Review: one item left.

SAY
This is the one that costs people a day. The route is right, and the website still stops answering: requests come straight in, but the replies leave through the firewall, which never saw the request and drops them. Rubix follows the traffic, so it knows.
So we make the load balancer internal, and publish the app through the hub.

IF IT FAILS: play the clip. 24 seconds.`)
clip("Live demo", "3-request", "The platform team gets a request they can act on",
  ["Their half of the peering, as Terraform or CLI", "Only the firewall rules this design needs", "They still decide"],
  `LIVE (about 1 minute)
1. Double-click the hub. Scroll to For the hub's owner.
2. Click Copy request for the hub's owner.
3. Paste it into a ticket, an email or any Markdown editor.
4. Scroll to the firewall rules.

SAY
We don't own the hub, so Rubix doesn't pretend we do. It writes the ticket: their half of the peering, ready to run, and the firewall rules, worked out from what's on the diagram. No "please open everything while we test".
If someone asks: when the hub is your own, choose Both sides and Rubix makes the whole connection. There's nobody to ask.

IF IT FAILS: play the clip. The white page in it is the copied request, shown the way a ticket would.`)
clip("Live demo", "4-plan", "The plan creates our app and leaves the hub alone",
  ["21 to create, 0 to change, 0 to destroy", "It's ordinary Terraform code underneath", "You can take that code with you"],
  `LIVE (about 1 minute)
1. Click Plan.
2. Point at the line: 21 to create, 0 to change, 0 to destroy.
3. Open Plan diff.

SAY
Before anything happens, here's exactly what will. Twenty-one things, all ours. The hub isn't in the list.
Be straight with them: this is demo mode, so the plan is simulated. Against a real subscription, OpenTofu works it out the same way.

IF IT FAILS: play the clip. 16 seconds.`)

// ── Close ───────────────────────────────────────────────────────────────────
pres.addSection({ title: "Close" })
{
  const s = pres.addSlide({ masterName: "Picture", sectionTitle: "Close" })
  s.addText("Your platform team stays in charge", { placeholder: "title" })
  const rows = [
    ["Checks every change as you draw", "Sets the roles and policies Azure enforces"],
    ["Reads the hub, and never changes it", "Owns the hub, its peerings and its firewall"],
    ["Writes the request, with the exact rules", "Approves it, or doesn't"],
    ["Keeps secrets in the computer's keychain", "Decides who signs in, and from which computers"],
  ]
  const head = (t, c) => ({ text: t, options: { bold: true, fontSize: 20, color: c } })
  s.addTable([[head("Rubix", C.accent1), head("The platform team", C.accent5)], ...rows.map((r) => r.map((t) => ({ text: t, options: { fontSize: 18, color: WHITE } })))],
    { x: 0.6, y: 1.65, w: 12.1, colW: [6.05, 6.05], rowH: [0.6, 0.85, 0.85, 0.85, 0.85], valign: "middle", margin: [0.05, 0.15, 0.05, 0.15], border: { type: "none" }, fill: { color: PANEL }, objectName: "Who does what" })
  s.addNotes(`SAY (45 seconds)
For the architects in the room: Rubix can't do anything you couldn't do yourself in the portal. It signs in as you, so your roles, policies and Conditional Access all still apply. What it adds is that the mistakes show up early, and the request to the other team is complete the first time.

The docs have a page on this called Who secures what.`)
}
{
  const s = pres.addSlide({ masterName: "Picture", sectionTitle: "Close" })
  s.addText("Try it on something of your own", { placeholder: "title" })
  ;[["1", "Download it", "macOS, Windows and Linux. Free and open source.", C.accent1],
    ["2", "Start in demo mode", "No Azure account. Nothing is created.", C.accent2],
    ["3", "Take the lessons", "Eight short ones, starting with your first network.", C.accent4]].forEach(([n, a, b, c], i) => {
    const y = 1.75 + i * 1.5
    badge(s, n, 0.6, y + 0.12, c)
    text(s, [{ text: a, options: { bold: true, fontSize: 24, breakLine: true } }, { text: b, options: { fontSize: 18, color: DIM } }], { objectName: a, x: 1.4, y, w: 6.2, h: 1.05, valign: "top" })
  })
  s.addShape(pres.ShapeType.roundRect, { objectName: "QR card", x: 8.75, y: 1.75, w: 3.6, h: 3.6, rectRadius: 0.12, fill: { color: WHITE }, line: { type: "none" } })
  s.addImage({ data: b64(path.join(OUT, "qr.png"), "image/png"), x: 8.95, y: 1.95, w: 3.2, h: 3.2, altText: "QR code for c-demone.github.io/rubix" })
  text(s, [{ text: "c-demone.github.io/rubix", options: { hyperlink: { url: "https://c-demone.github.io/rubix/" } } }], { objectName: "Site address", x: 7.95, y: 5.55, w: 5.2, h: 0.45, fontSize: 20, bold: true, align: "center" })
  s.addNotes(`SAY (15 seconds, then questions)
It's free and open source, and demo mode needs no Azure account. Questions?

CHECK BEFORE THE DAY: demo mode is in the installed app from version 0.9. If 0.9 isn't out yet, say "from the next version".

Likely questions are on the next slide. Show it only if one of them comes up.`)
}
pres.addSection({ title: "Spare" })
{
  const s = pres.addSlide({ masterName: "Picture", sectionTitle: "Spare" })
  s.addText("Questions architects ask", { placeholder: "title" })
  ;[["Our hub is Virtual WAN", "Paste the virtual hub's ID instead. Rubix writes its connection and knows about the secured hub's routes.", C.accent5],
    ["Our private DNS is shared", "Point the hub at the zones' resource group. Endpoints register there, or through your Azure Policy.", C.accent2],
    ["Where does the state live?", "Encrypted on the computer, or in your own Azure Storage with a key in your Key Vault.", C.accent4],
    ["What if the hub is ours?", "Choose Both sides, and Rubix makes the whole connection. Or draw the hub too, and deploy it all.", C.accent3]].forEach(([q, a, c], i) => {
    const x = 0.6 + (i % 2) * 6.2, y = 1.65 + Math.floor(i / 2) * 2.5
    s.addShape(pres.ShapeType.roundRect, { objectName: `Card ${i + 1}`, x, y, w: 5.9, h: 2.2, rectRadius: 0.1, fill: { color: PANEL }, line: { type: "none" } })
    text(s, [{ text: q, options: { bold: true, fontSize: 20, color: c, breakLine: true } }, { text: a, options: { fontSize: 18 } }], { objectName: q, x: x + 0.3, y: y + 0.2, w: 5.3, h: 1.8, valign: "top", paraSpaceAfter: 6 })
  })
  s.addNotes(`SPARE: only if asked.
Virtual WAN and shared private DNS: docs, Joining a hub. Both are built, but haven't been tried against a real Virtual WAN or shared zone yet. Say so.
The hub is ours: docs, Joining a hub, the first section.
State: docs, Where state lives.
Can we add our own rules? Yes, a small YAML file with rules in CEL: docs, Your first rule, or lesson 8.
Does it do AWS or Google Cloud? Not today. Azure first.`)
}

;(async () => {
  const file = path.join(OUT, "rubix-live-demo.pptx")
  await pres.writeFile({ fileName: file })
  await applyTheme(file, THEME)
  console.log(path.relative(ROOT, file), Math.round(fs.statSync(file).size / 1024 / 1024) + " MB")
})()
