#!/usr/bin/env python3
"""Films the live demo: a web app meets the company's rules and joins its hub, in one go, as five clips.

    python3 scripts/live-demo/clips.py

The clips are the backup on the slides (deck.js puts them in), and this is the
order to click in when it's done live. It drives the real app in demo mode, so
it fails if a step stops working. Clips and stills go to build/live-demo/.
Needs what `make demo-videos` needs, and `pip install pillow qrcode`. Prices show only where Azure's price list
can be reached.
"""
import asyncio
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE.parent / "demo-videos"), str(HERE.parent / "docs-screenshots")]
import qrcode  # noqa: E402
import record as R  # noqa: E402
from PIL import Image, ImageDraw  # noqa: E402
from shoot import HUB_ID  # noqa: E402
from playwright.async_api import async_playwright, expect  # noqa: E402

OUT = R.ROOT / "build" / "live-demo"
APP = R.ROOT / "examples" / "demo" / "web-app.rbx"
RULES = R.ROOT / "examples" / "demo" / "company-rules.yaml"
# 1440 × 810 filmed at 1920 × 1080: everything a third bigger, for the back of the room.
VIEW, SCALE = {"width": 1440, "height": 810}, 4 / 3


class Demo(R.Director):
    def __init__(self, page):
        super().__init__(page)
        self.insp = page.locator(".rx-insp")
        self.shield = page.locator(".rx-review-badge")
        self.review = page.locator(".rx-review")
        self.hub = page.locator(".rx-node.is-existing")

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

    async def tab(self, name):
        await self.click(self.page.locator(".rx-right [role=tab]", has_text=name).first, s=0.5)


async def rules(d):
    """The company's rules are added, and stop the plan."""
    p = d.page
    await d.caption("The app works. But is it allowed to run here?")
    await d.pause(2.4)
    await d.click(p.locator("nav[aria-label=Main] [aria-label=Settings]"), s=0.9)
    await d.click(p.get_by_role("tab", name="Rule packs"), s=0.6)
    await d.caption("Add the company's rules", "One text file, from the security team")
    await d.pause(1)
    add = p.get_by_role("button", name="Add pack…")
    await d.point(add, s=0.7)
    async with p.expect_file_chooser() as chooser:
        await add.click()
    await (await chooser.value).set_files(RULES)
    await p.locator(".rx-settings").get_by_text("Company guardrails").wait_for(timeout=5_000)
    await d.pause(2)
    await p.keyboard.press("Escape")
    await d.open_review()
    for finding in ("isn't connected to the company hub", "without going through the firewall", "lb-web is open to the internet"):
        await expect(d.review).to_contain_text(finding)
    await d.pause(0.4)
    await d.still("1-rules")
    await d.caption("Every rule it breaks, on the drawing", "What's wrong, and what to do about it")
    await d.pause(3.6)
    await d.caption("Until they're fixed, there's no plan and no deploy")
    await d.click(p.locator(".rx-btn.plan"), s=0.9)
    await expect(d.review).to_contain_text("before Plan")
    await d.pause(3.2)


async def join(d):
    """The hub is added and peered; the ranges clash; it's put right."""
    p = d.page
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
    await d.fill("Address space", "10.0.0.0/16")
    await d.pause(0.6)
    await d.caption("Connect the two networks")
    await d.point(d.hub, s=0.7)
    await d.hub.click(button="right")
    await d.click(p.get_by_role("menuitem", name="Connect to"), s=0.5)
    await d.click(p.get_by_role("menuitem", name="vnet-web").first, s=0.6)
    await d.pause(0.7)
    await d.open_review()
    await expect(d.review).to_contain_text("their address spaces overlap")
    await d.pause(0.3)
    await d.still("2-join")
    await d.caption("Both use 10.0.0.0/16, so Azure would refuse", "Caught on the drawing, not in a failed deployment")
    await d.pause(3.6)
    await d.caption("Move the app to a free range")
    for box, value in (("vnet-web", "10.30.0.0/16"), ("snet-app", "10.30.1.0/24")):
        await d.click(p.locator(".rx-container__name", has_text=box).first, s=0.8, double=True)
        await d.pause(0.4)
        await d.fill(re.compile("^Address"), value)
    await d.tab("Review")
    await expect(d.review).not_to_contain_text("overlap (")
    await d.caption("The clash is gone")
    await d.pause(2.4)


async def firewall(d):
    """Everything goes through the hub's firewall; Review explains what that breaks."""
    p = d.page
    await d.caption("Rule two: traffic leaves through the firewall")
    await d.click(d.hub, s=0.9, double=True)
    await d.pause(0.5)
    await d.fill("Firewall private IP", "10.0.1.4")
    await d.pause(0.8)
    await d.caption("One click routes every subnet to it")
    send = p.get_by_role("button", name="Send all traffic through the hub firewall")
    await send.scroll_into_view_if_needed()
    await d.click(send, s=0.8)
    await d.pause(2.2)
    await d.tab("Review")
    await expect(d.review).to_contain_text("sends the replies elsewhere")
    await d.pause(0.5)
    await d.still("3-firewall")
    await d.caption("But now the website would stop answering", "Requests arrive directly; the replies leave through the firewall, which drops them")
    await d.pause(4.6)
    await d.caption("Rule three: nothing is published directly", "Make the load balancer internal, and publish through the hub")
    await d.click(p.locator(".rx-node", has_text="lb-web"), s=0.9, double=True)
    await d.pause(0.4)
    await d.click(d.insp.get_by_text("Internal", exact=True).first, s=0.8)
    await d.pause(1.2)
    await d.caption("And drop the NAT gateway: nothing uses it any more")
    await d.click(p.locator(".rx-node", has_text="nat-web"), s=0.9)
    await d.pause(0.4)
    await p.keyboard.press("Delete")
    await d.pause(0.6)
    await d.tab("Review")
    await expect(d.review).not_to_contain_text("sends the replies elsewhere")
    await expect(d.review).to_contain_text("side of the peering is pending")
    await expect(d.review).to_contain_text("0 errors")
    await d.caption("Every company rule is met", "One thing left, and it isn't ours to fix")
    await d.pause(3)


async def request(d):
    """The ticket for the platform team."""
    p = d.page
    await d.caption("The hub's owner has to do their half")
    await d.click(d.hub, s=0.9, double=True)
    await d.pause(0.5)
    copy = p.get_by_role("button", name="Copy request for the hub's owner")
    await copy.scroll_into_view_if_needed()
    await d.pause(0.4)
    await d.click(copy, s=0.8)
    await d.pause(0.9)
    text = await p.evaluate("navigator.clipboard.readText()")
    assert "azure.archive.ubuntu.com" in text and "azurerm_virtual_network_peering" in text
    await d.caption("Rubix writes the request", "Paste it into their ticket")
    await d.pause(1.4)
    await p.evaluate(TICKET, text)
    await d.pause(3)
    await d.caption("Their side of the peering, as Terraform or CLI")
    await p.evaluate("() => document.querySelector('#ticket div').scrollTo({top: 430, behavior: 'smooth'})")
    await d.pause(4)
    await d.caption("And the firewall rules this design needs", "Only what it really uses")
    await p.evaluate("() => document.querySelector('#ticket div').scrollTo({top: 99999, behavior: 'smooth'})")
    await d.pause(1.5)
    await d.still("4-request")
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
    await d.caption("Now the plan, before anything is created")
    await d.click(p.locator(".rx-btn.plan"), s=0.9)
    await p.locator(".rx-dock").get_by_text("Finished").wait_for(timeout=20_000)
    await d.fit()
    await d.pause(1)
    await expect(p.locator(".rx-dock")).to_contain_text("21 to create · 0 to change · 0 to destroy")
    await d.caption("21 to create, 0 to change, 0 to destroy", "The hub isn't in the list: Rubix only reads it")
    await d.pause(3.6)
    await d.click(p.locator(".rx-dock").get_by_text("Plan diff"), s=0.9)
    await d.pause(3.4)
    await d.still("5-plan")
    await d.caption("The same file is the drawing and the deployment")
    await d.pause(3)


CLIPS = [("1-rules", rules), ("2-join", join), ("3-firewall", firewall), ("4-request", request), ("5-plan", plan)]


async def film() -> None:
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
        async with page.expect_file_chooser() as chooser:
            await page.get_by_role("button", name="Open…", exact=True).click()
        await (await chooser.value).set_files(APP)
        await page.locator(".react-flow__node").first.wait_for()
        await page.get_by_text("Choose where this deploys").click()
        await page.wait_for_timeout(600)
        await page.get_by_role("button", name="Save", exact=True).click()
        d = Demo(page)
        await d.fit()
        await page.mouse.move(VIEW["width"] / 2, VIEW["height"] - 6)
        await page.wait_for_timeout(800)
        await page.screenshot(path=OUT / "0-start.png")
        for name, scene in CLIPS:
            frames = Path(tempfile.mkdtemp(prefix="rubix-live-"))
            cast = R.Screencast(page, frames)
            await cast.start()
            await d.pause(0.6)
            await scene(d)
            end = await cast.stop()
            raw = OUT / f"{name}.raw.mp4"
            cast.encode(end, raw)
            shutil.rmtree(frames, ignore_errors=True)
            # Small enough to travel inside the slides.
            subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-r", "30", "-c:v", "libx264", "-preset", "slow", "-crf", "23",
                            "-pix_fmt", "yuv420p", "-movflags", "+faststart", str(OUT / f"{name}.mp4")], check=True)
            raw.unlink()
            await d.caption(None)
            await d.pause(0.5)
        await browser.close()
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
    if not APP.exists():
        sys.exit(f"{APP} is missing")
    R.serve(lambda: asyncio.run(film()))
