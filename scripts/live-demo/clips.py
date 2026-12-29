#!/usr/bin/env python3
"""Films the live demo: from a template to a deployed web app in the company's hub, in one go, as nine clips.

    python3 scripts/live-demo/clips.py                        # the slides' clips, with captions in the picture
    python3 scripts/live-demo/clips.py --captions off         # the same, with a clean picture
    python3 scripts/live-demo/clips.py --narrated VOICE_DIR   # one film, paced by a voice: 01.wav, 02.wav… one a line

The narrated film speaks narration.txt, one paragraph a file. Its picture is clean, and its subtitles are a track in the
file that people turn on or off, with an .srt beside it. With no files in VOICE_DIR it's silent, at reading speed.

The clips are the backup on the slides (deck.js puts them in), and this is the
order to click in when it's done live. It drives the real app in demo mode, so
it fails if a step stops working. Clips and stills go to build/live-demo/.
Needs what `make demo-videos` needs, and `pip install pillow qrcode`. Prices show only where Azure's price list
can be reached.
"""
import argparse
import asyncio
import copy
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE.parent / "demo-videos"), str(HERE.parent / "docs-screenshots"), str(HERE.parent / "training")]
import qrcode  # noqa: E402
import record as R  # noqa: E402
from PIL import Image, ImageDraw  # noqa: E402
from shoot import HUB_ID  # noqa: E402
from training import closing  # noqa: E402
from windows import Windows  # noqa: E402
from playwright.async_api import async_playwright, expect  # noqa: E402

OUT = R.ROOT / "build" / "live-demo"
NARRATION = [x.strip() for x in (HERE / "narration.txt").read_text().split("\n\n") if x.strip()]
GAP, WORDS_PER_SECOND = 0.45, 2.35
MY_RULE = R.ROOT / "examples" / "demo" / "my-rule.yaml"
RULES = R.ROOT / "examples" / "demo" / "company-rules.yaml"
# 1440 × 810 filmed at 1920 × 1080: everything a third bigger, for the back of the room.
VIEW, SCALE = {"width": 1440, "height": 810}, 4 / 3


def duration(path):
    return float(subprocess.run(["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", str(path)],
                                check=True, capture_output=True, text=True).stdout)


class Demo(Windows, R.Director):
    def __init__(self, page):
        super().__init__(page)
        self.insp = page.locator(".rx-insp")
        self.shield = page.locator(".rx-review-badge")
        self.review = page.locator(".rx-review")
        self.hub = page.locator(".rx-node.is-existing")
        self.captions, self.voice, self.said, self.free_at = True, None, [], 0.0

    async def caption(self, title, sub=""):
        if self.captions:
            await super().caption(title, sub)

    async def say(self, n):
        """Starts paragraph n of the narration, once the one before has finished. Nothing when there's no narration."""
        if self.voice is None:
            return
        await self.quiet()
        assert n == len(self.said) + 1, f"paragraph {n} comes after {len(self.said)}"
        text, wav = NARRATION[n - 1], next(iter(sorted(self.voice.glob(f"{n:02d}*.*"))), None)
        length = duration(wav) if wav else len(text.split()) / WORDS_PER_SECOND
        self.said.append((time.time(), length, text, wav))
        self.free_at = time.monotonic() + length

    async def quiet(self):
        """Waits for the voice to finish, and a breath."""
        left = self.free_at + GAP - time.monotonic()
        if self.said and left > 0:
            await self.pause(left)

    async def fill(self, label, value, delay=45):
        field = self.insp.get_by_label(label).first
        await field.scroll_into_view_if_needed()
        await self.click(field, s=0.5)
        await field.press("ControlOrMeta+a")
        await self.page.keyboard.type(value, delay=delay)
        await field.press("Tab")
        await self.pause(0.3)

    async def fit(self):
        await self.page.locator(".react-flow__controls-fitview").click()
        await self.pause(0.7)

    async def still(self, name):
        """The clip's picture on its slide: the moment it's about."""
        await self.page.evaluate("() => document.querySelector('#demo-cap').style.visibility = 'hidden'")
        await self.page.screenshot(path=OUT / f"{name}.png")
        await self.page.evaluate("() => document.querySelector('#demo-cap').style.visibility = ''")

    async def open_review(self):
        await self.click(self.shield, s=0.7)
        await self.pause(0.6)

    async def add_pack(self, path, name):
        """Settings › Rule packs › Add pack…"""
        p = self.page
        await self.click(p.locator("nav[aria-label=Main] [aria-label=Settings]"), s=0.8)
        await self.click(p.get_by_role("tab", name="Rule packs"), s=0.5)
        await self.pause(0.6)
        add = p.get_by_role("button", name="Add pack…")
        await self.point(add, s=0.6)
        await self.pick(add, path, ["web-app.rbx", "standards.docx"], look=1.2)
        await p.locator(".rx-settings").get_by_text(name).wait_for(timeout=5_000)
        await self.pause(1.6)
        await p.keyboard.press("Escape")

    async def tab(self, name):
        await self.click(self.page.locator(".rx-right [role=tab]", has_text=name).first, s=0.5)


async def start(d):
    """The templates, and the one the rest is about."""
    p = d.page
    row = lambda name: p.locator(".rx-start__row", has_text=name).first  # noqa: E731
    await d.say(1)
    await d.caption("Start from a design that already works", "Or from a blank page, or a file")
    await d.pause(2.6)
    for name, about in (("Secure HPC landing zone", "A cluster behind its own hub and firewall"), ("Small-business web app", "Servers, storage and secrets, private by default")):
        await row(name).scroll_into_view_if_needed()
        await d.click(row(name), s=0.8)
        await d.caption(name, about)
        await d.pause(2.6)
    await d.say(2)
    own = p.get_by_text("My templates").first
    await own.scroll_into_view_if_needed()
    await d.point(own, s=0.8)
    await d.caption("Your team's own designs go here too", "Save any diagram as a template, and share the file")
    await d.pause(3)
    await row("Web tier").scroll_into_view_if_needed()
    await d.click(row("Web tier"), s=0.8)
    await d.caption(None)
    await d.pause(1)
    await d.still("1-start")
    await d.pause(1)


async def build(d):
    """The Assistant drafts a design, and Rubix's checks send it back until it's right."""
    p = d.page
    await d.say(3)
    await d.caption("Or describe what you need")
    await d.click(p.get_by_role("button", name="Blank diagram"), s=0.8)
    await d.pause(0.8)
    await d.click(p.locator("nav[aria-label=Main] [aria-label=Assistant]"), s=0.8)
    await d.click(p.get_by_label("Message"), s=0.5)
    await p.keyboard.type("Build a small web app for my shop behind a load balancer.", delay=38)
    await d.pause(0.5)
    await p.keyboard.press("Enter")
    await p.get_by_text("sent it back").first.wait_for(timeout=30_000)
    await p.get_by_text("checks are clean").wait_for(timeout=30_000)
    await d.say(4)
    await d.caption("Its first draft had four mistakes", "Rubix checked it, and sent it back until it was right")
    await d.pause(4)
    await d.still("2-build")
    await d.caption("It only proposes. You decide")
    await d.click(p.get_by_role("button", name="Accept", exact=True), s=0.9)
    await p.get_by_label("Close Assistant").click()
    await d.fit()
    await d.caption("Servers, network, security and storage, on the canvas", "Every box is still yours to move and change")
    await d.pause(3.2)
    await d.say(5)
    await d.caption("For today, a simpler one from the templates")
    await d.click(p.get_by_role("button", name="File"), s=0.7)
    await d.click(p.get_by_role("menuitem", name="New from Template…"), s=0.5)
    row = lambda name: p.locator(".rx-start__row", has_text=name).first  # noqa: E731
    await row("Web tier").wait_for()
    await row("Web tier").scroll_into_view_if_needed()
    await d.click(row("Web tier"), s=0.8)
    await d.caption("Today: a web app", "Two servers behind a load balancer")
    await d.pause(2.4)
    await d.click(p.locator(".rx-start__use"), s=0.8)
    await d.pause(1)
    discard = p.get_by_role("button", name="Don't Save")
    if await discard.count():
        await d.click(discard.first, s=0.5)
    await p.locator(".rx-node", has_text="lb-web").wait_for()
    await d.fit()
    await d.caption("A drawing you can change, check and deploy")
    await d.pause(1.6)
    await d.say(6)
    await d.click(p.get_by_text("Choose where this deploys"), s=0.8)
    await d.pause(0.6)
    await d.click(p.get_by_role("button", name="Save", exact=True), s=0.6)
    await d.caption("Choose where it goes")
    await d.pause(2)
    await d.fit()
    await d.caption(None)
    await p.mouse.move(VIEW["width"] / 2, VIEW["height"] - 6)
    await d.pause(0.8)
    await p.screenshot(path=OUT / "0-start.png")


async def rules(d):
    """The company's rules are added, and stop the plan."""
    p = d.page
    await d.say(7)
    await d.caption("The app works. But is it allowed to run here?")
    await d.pause(2.4)
    await d.say(8)
    await d.caption("Add the company's rules", "One text file, from the security team")
    await d.add_pack(RULES, "Company guardrails")
    await d.open_review()
    for finding in ("isn't connected to the company hub", "without going through the firewall", "lb-web is open to the internet"):
        await expect(d.review).to_contain_text(finding)
    await d.pause(0.4)
    await d.still("3-rules")
    await d.say(9)
    await d.caption("Every rule it breaks, on the drawing", "What's wrong, and what to do about it")
    await d.pause(3.6)
    await d.say(10)
    await d.caption("Not sure what one means? Ask the Assistant")
    finding = d.review.locator("li, article, .rx-finding").filter(has_text="vm-web-1 reaches the internet").last
    await d.click(finding.get_by_role("button", name="Explain"), s=0.8)
    await p.locator(".rx-right").get_by_text("demo assistant, which explains").wait_for(timeout=10_000)
    await d.pause(4)
    await p.get_by_label("Close Assistant").click()
    await d.say(11)
    await d.caption("Until they're fixed, there's no plan and no deploy")
    await d.click(p.locator(".rx-btn.plan"), s=0.9)
    await expect(d.review).to_contain_text("before Plan")
    await d.pause(3.2)


async def join(d):
    """The hub is added and peered; the ranges clash; it's put right."""
    p = d.page
    await d.say(12)
    await d.caption("Rule one: join the company network")
    await d.pause(2)
    await p.keyboard.press("Control+k")
    await d.pause(0.5)
    await d.click(p.locator(".rx-toolbox__item", has=p.get_by_text("Existing virtual network", exact=True)), s=0.9)
    await d.click(p.locator("[aria-label='Close toolbox']"), s=0.5)
    await d.caption("The hub belongs to someone else", "Rubix reads it, and never changes it")
    if not await d.insp.count():
        await d.click(d.hub, s=0.6, double=True)
    await d.fill("Azure resource ID", HUB_ID, delay=6)
    await d.fill("Address space", "10.30.0.0/16")
    await d.pause(0.6)
    await d.say(13)
    await d.caption("Connect the two networks")
    await d.point(d.hub, s=0.7)
    await d.hub.click(button="right")
    await d.click(p.get_by_role("menuitem", name="Connect to"), s=0.5)
    await d.click(p.get_by_role("menuitem", name="vnet-web").first, s=0.6)
    await d.pause(0.7)
    await d.open_review()
    await expect(d.review).to_contain_text("their address spaces overlap")
    await d.pause(0.3)
    await d.still("4-join")
    await d.say(14)
    await d.caption("Both use 10.30.0.0/16, so Azure would refuse", "Caught on the drawing, not in a failed deployment")
    await d.pause(3.6)
    await d.say(15)
    await d.caption("Move the app to a free range")
    for box, value in (("vnet-web", "10.40.0.0/16"), ("snet-app", "10.40.1.0/24")):
        await d.click(p.locator(".rx-container__name", has_text=box).first, s=0.8, double=True)
        await d.pause(0.4)
        await d.fill(re.compile("^Address"), value)
    await d.tab("Review")
    await expect(d.review).not_to_contain_text("overlap (")
    await d.say(16)
    await d.caption("The clash is gone")
    await d.pause(2.4)


async def firewall(d):
    """Everything goes through the hub's firewall; Review explains what that breaks."""
    p = d.page
    await d.say(17)
    await d.caption("Rule two: traffic leaves through the firewall")
    await d.click(d.hub, s=0.9, double=True)
    await d.pause(0.5)
    await d.fill("Firewall private IP", "10.30.1.4")
    await d.pause(0.8)
    await d.say(18)
    await d.caption("One click routes every subnet to it")
    send = p.get_by_role("button", name="Send all traffic through the hub firewall")
    await send.scroll_into_view_if_needed()
    await d.click(send, s=0.8)
    await d.pause(2.2)
    await d.tab("Review")
    await expect(d.review).to_contain_text("sends the replies elsewhere")
    await d.pause(0.5)
    await d.still("5-firewall")
    await d.say(19)
    await d.caption("But now the website would stop answering", "Requests arrive directly; the replies leave through the firewall, which drops them")
    await d.pause(4.6)
    await d.say(20)
    await d.caption("Rule three: nothing is published directly", "Make the load balancer internal, and publish through the hub")
    await d.click(p.locator(".rx-node", has_text="lb-web"), s=0.9, double=True)
    await d.pause(0.4)
    await d.click(d.insp.get_by_text("Internal", exact=True).first, s=0.8)
    await d.pause(1.2)
    await d.say(21)
    await d.caption("And drop the NAT gateway: nothing uses it any more")
    await d.click(p.locator(".rx-node", has_text="nat-web"), s=0.9)
    await d.pause(0.4)
    await p.keyboard.press("Delete")
    await d.pause(0.6)
    await d.tab("Review")
    await expect(d.review).not_to_contain_text("sends the replies elsewhere")
    await expect(d.review).to_contain_text("side of the peering is pending")
    await expect(d.review).to_contain_text("0 errors")
    await d.say(22)
    await d.caption("Every company rule is met", "One thing left, and it isn't ours to fix")
    await d.pause(3)


async def own_rule(d):
    """A rule of your own: written, added, broken, fixed."""
    p = d.page
    await d.say(23)
    await d.caption("Now write a rule of your own", "Any text editor will do")
    await p.evaluate(WINDOW, ["my-rule.yaml", 820, 390])
    text = MY_RULE.read_text()
    head, body = text.split("rules:\n")
    await p.evaluate("(t) => window.demoWrite(t)", head + "rules:\n")
    await d.pause(1.4)
    await d.say(24)
    captions = {"applies_to": ("What it's about",), "when": ("What must not be true", "This group has no Owner tag"),
                "message": ("What people read, and what to do about it",)}
    for line in body.splitlines(keepends=True):
        key = line.strip(" -").split(":")[0]
        if key in captions:
            await d.caption(*captions[key])
        for i in range(0, len(line), 3):
            await p.evaluate("(t) => window.demoWrite(t)", line[i:i + 3])
            await d.pause(0.035)
        await d.pause(1.1 if key in captions else 0.12)
    await d.pause(0.6)
    await d.still("6-own-rule")
    await d.pause(1.6)
    await p.evaluate("() => document.querySelector('#demo-window').remove()")
    await d.say(25)
    await d.caption("Add it like the first one", "Pick the file you just saved")
    await d.add_pack(MY_RULE, "My first rule")
    await d.tab("Review")
    await expect(d.review).to_contain_text("Nobody owns rg-web")
    await d.caption("It's checked straight away")
    await d.pause(2.4)
    await d.say(26)
    finding = d.review.locator("li, article, .rx-finding").filter(has_text="Nobody owns rg-web").last
    await d.click(finding.get_by_role("button", name="Edit"), s=0.8)
    await d.pause(0.6)
    await d.click(d.insp.locator("summary", has_text="Advanced").first, s=0.6)
    await d.pause(0.4)
    await d.fill("Tags", "Owner=web-team@example.com", delay=30)
    await d.tab("Review")
    await expect(d.review).not_to_contain_text("Nobody owns")
    await d.say(27)
    await d.caption("Fixed, and nobody has to remember it again")
    await d.pause(2.8)


# A small window over the app, for what happens outside Rubix: a text editor, or an agent's terminal.
WINDOW = r"""([title, w, h, low]) => {
  const t = document.createElement('div'); t.id = 'demo-window'
  t.innerHTML = `<style>#demo-window{position:fixed;z-index:2147482000;left:${low ? 'auto' : '50%'};${low ? 'right:24px;bottom:96px' : 'top:120px;transform:translateX(-50%)'};width:${w}px;height:${h}px;
    border-radius:12px;background:#0d1117;border:1px solid #39424f;box-shadow:0 24px 70px rgba(0,0,0,.6);display:flex;flex-direction:column;overflow:hidden}
    #demo-window header{padding:9px 14px;background:#1b222c;color:#c3ccd8;font:600 13px Inter,sans-serif}
    #demo-window pre{margin:0;padding:14px 18px;flex:1;overflow:hidden;color:#e6edf3;font:${low ? 13 : 14}px/1.65 "JetBrains Mono",monospace;white-space:pre-wrap}
    #demo-window .k{color:#4da3ff}#demo-window .ok{color:#6ee7a0}#demo-window .no{color:#ff7b7b}#demo-window .dim{color:#8b97a7}</style><header></header><pre></pre>`
  t.querySelector('header').textContent = title
  document.body.appendChild(t)
  let all = ''
  const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;')
  window.demoWrite = (s) => { all += s; t.querySelector('pre').innerHTML = esc(all).replace(/^( *-? *)([a-z_]+:)/gm, '$1<span class="k">$2</span>') }
  window.demoLine = (s, c) => { const l = document.createElement('div'); l.className = c || ''; l.textContent = s; t.querySelector('pre').appendChild(l) }
}"""


async def request(d):
    """The ticket for the platform team."""
    p = d.page
    await d.say(28)
    await d.caption("The hub's owner has to do their half")
    await d.click(d.hub, s=0.9, double=True)
    await d.pause(0.5)
    copy = p.get_by_role("button", name="Copy request for the hub's owner")
    await copy.scroll_into_view_if_needed()
    await d.pause(0.4)
    await d.say(29)
    await d.click(copy, s=0.8)
    await d.pause(0.9)
    text = await p.evaluate("navigator.clipboard.readText()")
    assert "azure.archive.ubuntu.com" in text and "azurerm_virtual_network_peering" in text
    await d.caption("Rubix writes the request", "Paste it into their ticket")
    await d.pause(1.4)
    await p.evaluate(TICKET, text)
    await d.pause(3)
    await d.say(30)
    await d.caption("Their side of the peering, as Terraform or CLI")
    await p.evaluate("() => document.querySelector('#ticket div').scrollTo({top: 430, behavior: 'smooth'})")
    await d.pause(4)
    await d.say(31)
    await d.caption("And the firewall rules this design needs", "Only what it really uses")
    await p.evaluate("() => document.querySelector('#ticket div').scrollTo({top: 99999, behavior: 'smooth'})")
    await d.pause(1.5)
    await d.still("7-request")
    await d.pause(3.5)
    await p.evaluate("() => document.querySelector('#ticket').remove()")


# The copied Markdown as a ticket would show it: the request's own text, nothing added.
TICKET = r"""(md) => {
  const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;')
  const inline = (s) => esc(s).replace(/\*\*(.+?)\*\*/g, '<b>$1</b>').replace(/`(.+?)`/g, '<code>$1</code>')
  const out = []; let code = null, rows = []
  const flush = () => { if (rows.length) { out.push('<table>' + rows.map((r) => '<tr>' + r.map((c) => `<td>${inline(c)}</td>`).join('') + '</tr>').join('') + '</table>'); rows = [] } }
  for (const l of md.split('\n')) {
    if (l.startsWith('```')) { if (code === null) { flush(); code = [] } else { out.push('<pre>' + esc(code.join('\n')) + '</pre>'); code = null } continue }
    if (code !== null) { code.push(l); continue }
    if (l.startsWith('|')) { const r = l.slice(1, -1).split('|').map((c) => c.trim()); if (r.some((c) => c && !/^-+$/.test(c))) rows.push(r); continue }
    flush()
    if (l.startsWith('#')) out.push(`<h3>${inline(l.replace(/^#+ /, ''))}</h3>`)
    else if (l.trim()) out.push(`<p>${inline(l)}</p>`)
  }
  flush()
  const t = document.createElement('div'); t.id = 'ticket'
  t.innerHTML = `<style>#ticket{position:fixed;inset:0;z-index:2147483000;display:grid;justify-items:center;align-items:start;padding-top:34px;background:rgba(5,7,10,.72)}
    #ticket div{width:980px;height:620px;box-sizing:border-box;overflow:auto;padding:26px 34px;border-radius:14px;background:#fff;color:#1b2430;font:16px/1.5 Inter,sans-serif}
    #ticket h3{font-size:21px;margin:14px 0 8px}#ticket p{margin:8px 0}#ticket table{border-collapse:collapse;margin:10px 0}#ticket td{border:1px solid #d5dce6;padding:5px 10px;font-size:14px;word-break:break-word}
    #ticket code,#ticket pre{font:13px/1.5 "JetBrains Mono",monospace;background:#f1f4f8;border-radius:5px}#ticket pre{padding:12px 14px;white-space:pre-wrap}</style><div>${out.join('')}</div>`
  document.body.appendChild(t)
}"""


async def plan(d):
    """The plan: only this app, and the hub untouched."""
    p = d.page
    await p.locator("[aria-label='Close Inspector']").click()
    if await p.locator("[aria-label='Close Review']").count():
        await p.locator("[aria-label='Close Review']").click()
    await d.fit()
    await d.say(32)
    await d.caption("Now the plan, before anything is created")
    await d.click(p.locator(".rx-btn.plan"), s=0.9)
    await p.locator(".rx-dock").get_by_text("Finished").wait_for(timeout=20_000)
    await d.fit()
    await d.pause(1)
    await expect(p.locator(".rx-dock")).to_contain_text("21 to create · 0 to change · 0 to destroy")
    await d.say(33)
    await d.caption("21 to create, 0 to change, 0 to destroy", "The hub isn't in the list: Rubix only reads it")
    await d.pause(3.6)
    await d.click(p.locator(".rx-dock").get_by_text("Plan diff"), s=0.9)
    await d.pause(3.4)
    await d.still("8-plan")
    await d.say(34)
    await d.caption("Deploy", "Checked again, planned again, then created")
    await d.click(p.locator(".rx-btn.deploy, .rx-btn.apply").or_(p.get_by_role("button", name="Deploy", exact=True)).first, s=0.9)
    await p.locator(".rx-dock").get_by_text("Working on").first.wait_for(timeout=20_000)
    await d.pause(3)
    await d.caption("Each box lights up as Azure creates it")
    await d.pause(5)


class Agent:
    """An AI agent's side of MCP, played by this script: the calls and the answers are real."""

    async def start(self):
        exe = R.ROOT / "bin" / ("rubixd.exe" if os.name == "nt" else "rubixd")
        self.proc = await asyncio.create_subprocess_exec(str(exe), "mcp", "--data-dir", R.DATA, stdin=subprocess.PIPE,
                                                         stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, limit=2**24)
        self.n = 0
        await self.call("initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "demo", "title": "Your agent"}})

    async def call(self, method, params):
        self.n += 1
        self.proc.stdin.write((json.dumps({"jsonrpc": "2.0", "id": self.n, "method": method, "params": params}) + "\n").encode())
        await self.proc.stdin.drain()
        return json.loads(await self.proc.stdout.readline())["result"]

    async def tool(self, name, **args):
        """The tool's answer, or its error's text."""
        r = await self.call("tools/call", {"name": name, "arguments": args})
        return r["content"][0]["text"] if r.get("isError") else r["structuredContent"]

    async def stop(self):
        self.proc.stdin.close()
        await self.proc.wait()


def third_server(diagram, public):
    d = copy.deepcopy(diagram)
    vm = copy.deepcopy(next(r for r in d["resources"] if r["name"] == "vm-web-2"))
    old = vm["id"]
    vm.update(id="vm-web3", name="vm-web-3", canvas={"x": 268, "y": 164})
    if public:
        vm["properties"]["public_ip"] = True
    d["resources"].append(vm)
    for e in [e for e in d["edges"] if old in (e["source"], e["target"])]:
        d["edges"].append({**e, "id": e["id"] + "-3", "source": vm["id"] if e["source"] == old else e["source"],
                           "target": vm["id"] if e["target"] == old else e["target"]})
    return d


async def agent(d):
    """An outside agent changes the open diagram over MCP, under the same rules."""
    p = d.page
    await p.locator(".rx-dock").get_by_role("button", name=re.compile("Hide")).click()
    await d.fit()
    await d.say(35)
    await d.caption("Already use an AI agent? Connect it to Rubix", "Claude Code, Copilot, Cursor: anything that speaks MCP")
    a = Agent()
    await a.start()
    await p.evaluate(WINDOW, ["Your agent", 468, 330, True])

    async def line(text, cls="", s=0.9):
        await p.evaluate("([t, c]) => window.demoLine(t, c)", [text, cls])
        await d.pause(s)

    await line("> We expect more traffic. Add a third web server.", s=1.6)
    diagram = (await a.tool("open_diagram"))["diagram"]
    await line("✓ rubix: open_diagram", "ok")
    refused = await a.tool("propose_change", summary="Add a third web server with its own public address", diagram=third_server(diagram, True))
    print("  sent back:", str(refused)[:700])
    assert isinstance(refused, str) and "not shown" in refused, refused
    await d.say(36)
    await d.caption("The rules hold for the agent too", "Its first draft gave the server a public address")
    await line("✗ rubix: propose_change", "no", 0.4)
    await line("  Sent back: vm-web-3 has a public IP address", "no", 3)
    good = await a.tool("propose_change", summary="Add a third web server, private, behind the load balancer", diagram=third_server(diagram, False))
    assert isinstance(good, dict) and good["status"] == "pending", good
    await line("✓ rubix: propose_change", "ok", 0.4)
    await line("  Waiting for you to accept it in Rubix", "dim", 0.5)
    accept = p.get_by_role("button", name="Accept", exact=True)
    await accept.wait_for(timeout=10_000)
    await d.say(37)
    await d.caption("It can propose. It can't deploy")
    await d.pause(1.8)
    await d.still("9-agent")
    await d.pause(1.4)
    await d.click(accept, s=0.9)
    await expect(p.locator(".rx-node", has_text="vm-web-3")).to_be_visible(timeout=5_000)
    await line("✓ Accepted", "ok", 0.6)
    await d.say(38)
    await d.caption("Drawn by hand, by the Assistant or by your agent", "One diagram, one set of rules, and you press Deploy")
    await d.pause(4)
    await p.evaluate("() => document.querySelector('#demo-window').remove()")
    await a.stop()


CLIPS = [("1-start", start), ("2-build", build), ("3-rules", rules), ("4-join", join), ("5-firewall", firewall),
         ("6-own-rule", own_rule), ("7-request", request), ("8-plan", plan), ("9-agent", agent)]


def narrate(parts, said) -> None:
    """The parts as one film, with the voice laid in and the subtitles as a track."""
    assert len(said) == len(NARRATION), f"{len(said)} of {len(NARRATION)} paragraphs were said"
    (OUT / "parts.txt").write_text("".join(f"file '{p.name}'\n" for p, _ in parts))
    # Where each part starts in the whole film; a line belongs to the last part that had begun when it was said.
    starts, at = [], 0.0
    for part, zero in parts:
        starts.append((zero, at))
        at += duration(part)
    lines = []
    for when, length, text, wav in said:
        zero, base = max((x for x in starts if x[0] <= when + 0.5), key=lambda x: x[0])
        lines.append((base + max(when - zero, 0), length, text, wav))
    srt, film = OUT / "rubix-live-demo-narrated.srt", OUT / "rubix-live-demo-narrated.mp4"
    srt.write_text(subtitles(lines))
    args, chain = [], []
    spoken = [(a, w) for a, _, _, w in lines if w]
    for i, (a, w) in enumerate(spoken, 2):
        args += ["-i", str(w)]
        chain.append(f"[{i}:a]aresample=48000,aformat=channel_layouts=mono,adelay={int(a * 1000)}[a{i}]")
    sound = []
    if spoken:
        chain.append("".join(f"[a{i}]" for i in range(2, len(spoken) + 2)) + f"amix=inputs={len(spoken)}:normalize=0,apad[a]")
        sound = ["-filter_complex", ";".join(chain), "-map", "[a]", "-c:a", "aac", "-b:a", "160k"]
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-f", "concat", "-safe", "0", "-i", str(OUT / "parts.txt"), "-i", str(srt), *args,
                    "-map", "0:v", *sound, "-map", "1:s", "-c:s", "mov_text", "-metadata:s:s:0", "language=eng", "-disposition:s:0", "0",
                    "-r", "30", "-c:v", "libx264", "-preset", "slow", "-crf", "21", "-pix_fmt", "yuv420p", "-t", f"{at:.2f}",
                    "-movflags", "+faststart", str(film)], check=True)
    for part, _ in parts:
        part.unlink()
    (OUT / "parts.txt").unlink()
    print(f"  {film.relative_to(R.ROOT)}  {duration(film):.0f} s, {film.stat().st_size // 1024} KB")


def subtitles(lines) -> str:
    """SubRip: each paragraph cut into sentences, timed by their length."""
    stamp = lambda t: f"{int(t // 3600):02d}:{int(t % 3600 // 60):02d}:{int(t % 60):02d},{int(t % 1 * 1000):03d}"  # noqa: E731
    out = []
    for start, length, text, _ in lines:
        parts = []
        for s in re.split(r"(?<=[.?!:])\s+", text):
            if parts and len(parts[-1]) + len(s) < 60:
                parts[-1] += " " + s
            else:
                parts.append(s)
        at, chars = start, sum(map(len, parts))
        for x in parts:
            end = at + length * len(x) / chars
            out.append(f"{len(out) + 1}\n{stamp(at)} --> {stamp(end - 0.04)}\n{x}\n")
            at = end
    return "\n".join(out)


async def film(captions: bool, voice: Path | None) -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    async with async_playwright() as p:
        browser = await p.chromium.launch(executable_path=os.environ.get("TRAINING_CHROME") or None, args=[
            f"--force-device-scale-factor={SCALE:.6f}", f"--window-size={VIEW['width']},{VIEW['height']}"])
        ctx = await browser.new_context(viewport=VIEW, permissions=["clipboard-read", "clipboard-write"])
        await ctx.add_init_script("delete window.showSaveFilePicker; delete window.showOpenFilePicker;")
        await ctx.add_init_script(R.OVERLAY)
        page = await ctx.new_page()
        await page.goto(R.BASE)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        await page.wait_for_timeout(1000)
        d = Demo(page)
        d.captions, d.voice = captions and not voice, voice
        parts = []
        for name, scene in CLIPS:
            if scene is agent:
                await page.locator(".rx-dock").get_by_text("Finished").wait_for(timeout=90_000)
            frames = Path(tempfile.mkdtemp(prefix="rubix-live-"))
            cast = R.Screencast(page, frames)
            await cast.start()
            await d.pause(0.6)
            try:
                await scene(d)
                await d.quiet()
            except Exception:
                await page.screenshot(path=OUT / "failed.png")
                raise
            end = await cast.stop()
            if voice:
                part = OUT / f"part-{name}.mp4"
                cast.encode(end, part)
                parts.append((part, min(t for t, _ in cast.frames)))
                shutil.rmtree(frames, ignore_errors=True)
                continue
            raw = OUT / f"{name}.raw.mp4"
            cast.encode(end, raw)
            shutil.rmtree(frames, ignore_errors=True)
            # Small enough to travel inside the slides.
            subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-r", "30", "-c:v", "libx264", "-preset", "slow", "-crf", "23",
                            "-pix_fmt", "yuv420p", "-movflags", "+faststart", str(OUT / f"{name}.mp4")], check=True)
            raw.unlink()
            await d.caption(None)
            await d.pause(0.5)
        if voice:  # the Rubix mark, to finish on
            frames, part = Path(tempfile.mkdtemp(prefix="rubix-live-")), OUT / "part-end.mp4"
            await closing(browser, frames, 6, part, "c-demone.github.io/rubix")
            parts.append((part, time.time()))
            shutil.rmtree(frames, ignore_errors=True)
        await browser.close()
    if voice:
        return narrate(parts, d.said)
    # A slide shows a clip's still until it's clicked: a play button says there's more.
    for name, _ in CLIPS:
        with Image.open(OUT / f"{name}.png") as im:
            im = im.convert("RGBA")
            big = Image.new("RGBA", (880, 880))  # drawn at four times the size, for smooth edges
            pen = ImageDraw.Draw(big)
            pen.ellipse((8, 8, 872, 872), fill=(0, 120, 212, 240), outline=(255, 255, 255, 255), width=20)
            pen.polygon([(340, 250), (340, 630), (660, 440)], fill="white")
            button = big.resize((220, 220), Image.LANCZOS)
            im.alpha_composite(button, ((im.width - 220) // 2, (im.height - 220) // 2))
            im.convert("RGB").save(OUT / f"{name}.png")
    # For the first slide: the app, close up. For the last: the site's address as a code to scan.
    with Image.open(OUT / "0-start.png") as im:
        w, h = im.size
        tall = round(h * 6.7 / 7.5)
        im.crop((round(w * 0.5 - tall / 2), 0, round(w * 0.5 - tall / 2) + tall, h)).save(OUT / "0-start.crop.png")
    qrcode.make("https://c-demone.github.io/rubix/", border=1, box_size=16).save(OUT / "qr.png")


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description="Films the live demo.")
    ap.add_argument("--captions", choices=("on", "off"), default="on", help="captions in the picture of the slides' clips")
    ap.add_argument("--narrated", type=Path, metavar="VOICE_DIR", help="one film paced by a voice, with subtitles as a track")
    a = ap.parse_args()
    R.serve(lambda: asyncio.run(film(a.captions == "on", a.narrated)))
