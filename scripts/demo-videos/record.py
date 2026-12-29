#!/usr/bin/env python3
"""Records the demo videos from the real app, in demo mode.

    make demo-videos                  # every scene
    python3 scripts/demo-videos/record.py review-fix outro

Needs what `make screenshots` needs (Python 3, Playwright and its Chromium)
plus ffmpeg. Like the screenshots, it starts rubixd (--demo, a throwaway data
folder) and the Vite dev server on their own ports, drives the app like a
person would and stops both servers. Each scene becomes a 1080p, 60 fps MP4
in build/videos/. Run it again whenever the UI changes.

The browser has no pointer of its own, so the script draws one, moves it
smoothly and shows a ripple on each click. Captions are drawn on the page in
the app's own type, so they're burned into the video.

Recording: the app runs in real time and Chromium's screencast sends a frame
each time the screen changes; the frames keep their timestamps and ffmpeg
turns them into a steady 60 fps. Animations that are pure CSS (the outro) are
instead stepped frame by frame, which never drops a frame.

Costs need Azure's public price list (prices.azure.com); without it the cost
pill shows "—".
"""
import asyncio
import base64
import os
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

from playwright.async_api import async_playwright

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "build" / "videos"
API_PORT = int(os.environ.get("VIDEO_API_PORT", "9167"))
WEB_PORT = int(os.environ.get("VIDEO_WEB_PORT", "5193"))
TOKEN = "dev-token-change-me-0123"
SIZE = {"width": 1920, "height": 1080}
FPS = 60

# Pointer and captions, added to every page. Kept out of the app itself.
OVERLAY = r"""
addEventListener('DOMContentLoaded', () => {
  const css = document.createElement('style');
  css.textContent = `
    #demo-ptr{position:fixed;left:0;top:0;z-index:2147483647;pointer-events:none;width:26px;height:26px;
      transform:translate(-100px,-100px);filter:drop-shadow(0 2px 4px rgba(0,0,0,.55))}
    .demo-ripple{position:fixed;z-index:2147483646;pointer-events:none;width:44px;height:44px;margin:-22px 0 0 -22px;
      border-radius:50%;border:2px solid #4fc3ff;background:rgba(79,195,255,.18);animation:demo-rip .55s ease-out forwards}
    @keyframes demo-rip{from{transform:scale(.3);opacity:1}to{transform:scale(1.4);opacity:0}}
    #demo-cap{position:fixed;left:50%;bottom:56px;z-index:2147483645;pointer-events:none;translate:-50% 0;
      padding:14px 26px;border-radius:14px;background:rgba(10,12,16,.82);backdrop-filter:blur(12px);
      border:1px solid rgba(255,255,255,.12);box-shadow:0 12px 40px rgba(0,0,0,.45);
      font:600 26px/1.3 "Space Grotesk",Inter,sans-serif;color:#f2f3f7;letter-spacing:.01em;white-space:nowrap;
      opacity:0;transition:opacity .35s,translate .35s}
    #demo-cap.on{opacity:1}
    #demo-cap small{display:block;font:400 17px/1.4 Inter,sans-serif;color:#aab1bd;margin-top:2px}`;
  document.head.appendChild(css);
  const p = document.createElement('div');
  p.id = 'demo-ptr';
  p.innerHTML = '<svg viewBox="0 0 24 24" width="26" height="26"><path d="M4 2.5l15.5 9.2-6.9 1.4 3.9 7.3-2.6 1.4-3.9-7.3-5 4.8z" fill="#fff" stroke="#0a0c10" stroke-width="1.3" stroke-linejoin="round"/></svg>';
  document.body.appendChild(p);
  const c = document.createElement('div');
  c.id = 'demo-cap';
  document.body.appendChild(c);
  // The pointer glides on its own (CSS), so its speed doesn't depend on how
  // fast the script can send mouse events.
  window.__demoMove = (x, y, ms) => {
    p.style.transition = `transform ${ms}ms cubic-bezier(.45,0,.25,1)`;
    p.style.transform = `translate(${x - 3}px,${y - 2}px)`;
  };
  addEventListener('mousedown', e => {
    const r = document.createElement('div');
    r.className = 'demo-ripple'; r.style.left = e.clientX + 'px'; r.style.top = e.clientY + 'px';
    document.body.appendChild(r); setTimeout(() => r.remove(), 600);
  }, true);
  window.__demoCaption = (html) => {
    if (!html) { c.classList.remove('on'); return; }
    const show = () => { c.innerHTML = html; c.classList.add('on'); };
    if (c.classList.contains('on')) { c.classList.remove('on'); setTimeout(show, 350); } else show();
  };
});
"""


class Director:
    """Moves the pointer like a person and keeps the captions."""

    def __init__(self, page):
        self.page = page
        self.x, self.y = SIZE["width"] / 2, SIZE["height"] / 2

    async def pause(self, s: float) -> None:
        await self.page.wait_for_timeout(int(s * 1000))

    async def caption(self, title: str | None, sub: str = "") -> None:
        html = None if title is None else title + (f"<small>{sub}</small>" if sub else "")
        await self.page.evaluate("h => window.__demoCaption(h)", html)

    async def move_to(self, x: float, y: float, s: float = 0.7) -> None:
        """Glides the drawn pointer to (x, y) over s seconds, then moves the real mouse there."""
        await self.page.evaluate("([x, y, ms]) => window.__demoMove(x, y, ms)", [x, y, int(s * 1000)])
        await self.page.wait_for_timeout(int(s * 1000))
        await self.page.mouse.move(x, y)
        self.x, self.y = x, y

    async def point(self, locator, s: float = 0.7, dx: float = 0.5, dy: float = 0.5) -> None:
        box = await locator.bounding_box()
        if box is None:
            raise RuntimeError(f"not on screen: {locator}")
        await self.move_to(box["x"] + box["width"] * dx, box["y"] + box["height"] * dy, s)

    async def click(self, locator, s: float = 0.7, double: bool = False, **kw) -> None:
        await self.point(locator, s, **kw)
        await self.pause(0.15)
        if double:
            await self.page.mouse.dblclick(self.x, self.y)
        else:
            await self.page.mouse.click(self.x, self.y)


class Screencast:
    """Collects Chromium's screencast frames with their timestamps."""

    def __init__(self, page, folder: Path):
        self.page, self.folder, self.frames, self.cdp = page, folder, [], None

    async def start(self) -> None:
        self.cdp = await self.page.context.new_cdp_session(self.page)
        self.cdp.on("Page.screencastFrame", lambda f: asyncio.ensure_future(self._frame(f)))
        await self.cdp.send("Page.startScreencast", {"format": "jpeg", "quality": 92,
                                                     "maxWidth": SIZE["width"], "maxHeight": SIZE["height"]})

    async def _frame(self, f) -> None:
        path = self.folder / f"{len(self.frames):05d}.jpg"
        path.write_bytes(base64.b64decode(f["data"]))
        self.frames.append((f["metadata"]["timestamp"], path))
        await self.cdp.send("Page.screencastFrameAck", {"sessionId": f["sessionId"]})

    async def stop(self) -> float:
        """Stops, holds the last frame a moment, returns the end time."""
        end = time.time()
        await self.cdp.send("Page.stopScreencast")
        await asyncio.sleep(0.3)
        return end

    def encode(self, end: float, out: Path) -> None:
        """Frames as shown on screen → constant 60 fps H.264."""
        frames = sorted(self.frames)
        if not frames:
            raise RuntimeError("no frames were captured")
        lst = self.folder / "frames.txt"
        with lst.open("w") as fh:
            for (t, p), nxt in zip(frames, frames[1:] + [(end, None)]):
                fh.write(f"file '{p.name}'\nduration {max(nxt[0] - t, 1 / FPS):.4f}\n")
            fh.write(f"file '{frames[-1][1].name}'\n")
        ffmpeg(["-f", "concat", "-safe", "0", "-i", str(lst), "-vf", f"fps={FPS},format=yuv420p"], out)


def ffmpeg(args: list[str], out: Path) -> None:
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", *args, "-c:v", "libx264", "-preset", "medium",
                    "-crf", "16", "-pix_fmt", "yuv420p", "-movflags", "+faststart", str(out)], check=True)
    print(f"  {out.relative_to(ROOT)}  {out.stat().st_size // 1024} KB")


async def open_template(page, name: str) -> None:
    """Off camera: a template on the canvas with a deploy target chosen."""
    await page.goto(BASE)
    await page.wait_for_selector("[aria-label='Start a diagram']")
    await page.wait_for_timeout(1200)
    await page.get_by_text(name).first.click()
    await page.get_by_role("button", name="Use this template").click()
    await page.wait_for_timeout(1500)
    await page.get_by_role("button", name="Choose where this deploys").click()
    await page.wait_for_selector("[aria-label='Where this diagram deploys'] select >> nth=1")
    await page.wait_for_timeout(500)
    await page.get_by_role("button", name="Save", exact=True).click()
    await page.wait_for_timeout(600)
    await page.locator(".react-flow__controls-fitview").click()
    await page.mouse.move(SIZE["width"] - 4, SIZE["height"] - 4)
    await page.wait_for_timeout(1200)


# --- Scenes -------------------------------------------------------------------

async def scene_review_fix(page, d: Director) -> None:
    """Demo 1: a public IP on the login node, Review flags it, one click fixes it."""
    review = page.locator(".rx-review-badge")
    await d.pause(0.8)
    await d.caption("An HPC cluster, from a template", "Slurm controller, login node, compute pool, shared storage")
    await d.pause(2.4)

    await d.caption("Give the login node a public IP…")
    await d.click(page.get_by_text("vm-login", exact=True).first, s=1.0, double=True)
    await d.pause(0.9)
    await d.click(page.get_by_text("Public IP address", exact=True), s=0.9)
    await d.pause(0.6)
    await d.point(review, s=0.9)
    await d.caption("…and Review flags it as you draw", "Every change is checked: security, networking, reliability")
    await d.pause(2.0)

    await d.click(review, s=0.2)
    await d.pause(0.6)
    await d.caption("It says why it matters, and what to do instead", "Here: reach the node through a jump host or Azure Bastion")
    first = page.locator(".rx-review").get_by_role("button", name="Fix").first
    await d.point(first, s=1.1, dx=-1.5)
    await d.pause(2.6)

    await d.caption("One click applies the fix", "And it's one undoable edit")
    await d.click(first, s=0.6)
    await d.pause(0.9)
    fixes = page.locator(".rx-review").get_by_role("button", name="Fix")
    for _ in range(4):
        if not await fixes.count():
            break
        await d.click(fixes.first, s=0.6)
        await d.pause(0.8)
    await d.point(review, s=1.0)
    await d.caption("Clean, before anything reaches Azure")
    await d.pause(2.6)
    await d.caption(None)
    await d.pause(0.6)


SCENES = {
    "review-fix": ("HPC cluster (Slurm)", scene_review_fix),
}


async def record(names: list[str]) -> None:
    async with async_playwright() as p:
        browser = await p.chromium.launch(args=["--force-device-scale-factor=1"])
        for name in names:
            if name == "outro":
                await record_outro(browser)
                continue
            template, scene = SCENES[name]
            ctx = await browser.new_context(viewport=SIZE)
            await ctx.add_init_script(OVERLAY)
            page = await ctx.new_page()
            await open_template(page, template)
            frames = Path(tempfile.mkdtemp(prefix=f"rubix-{name}-"))
            cast = Screencast(page, frames)
            await cast.start()
            await scene(page, Director(page))
            end = await cast.stop()
            cast.encode(end, OUT / f"{name}.mp4")
            shutil.rmtree(frames, ignore_errors=True)
            await ctx.close()
        await browser.close()


async def record_outro(browser, seconds: float = 8) -> None:
    """The Rubix loader full screen, stepped frame by frame (pure CSS animation)."""
    page = await browser.new_page(viewport=SIZE)
    await page.goto(BASE + "?showcase=loader&size=360")
    await page.wait_for_selector(".rl svg")
    await page.wait_for_timeout(500)
    await page.evaluate("document.getAnimations().forEach(a => a.pause())")
    frames = Path(tempfile.mkdtemp(prefix="rubix-outro-"))
    for i in range(int(seconds * FPS)):
        await page.evaluate(f"document.getAnimations().forEach(a => a.currentTime = {i * 1000 / FPS})")
        await page.screenshot(path=str(frames / f"{i:05d}.jpg"), type="jpeg", quality=95)
    ffmpeg(["-framerate", str(FPS), "-i", str(frames / "%05d.jpg")], OUT / "outro.mp4")
    shutil.rmtree(frames, ignore_errors=True)
    await page.close()


def wait_for(url: str, timeout: float = 60) -> None:
    end = time.time() + timeout
    while time.time() < end:
        try:
            urllib.request.urlopen(url, timeout=2)
            return
        except Exception:
            time.sleep(0.5)
    sys.exit(f"{url} didn't come up")


BASE = f"http://localhost:{WEB_PORT}/"


def main() -> None:
    names = sys.argv[1:] or [*SCENES, "outro"]
    unknown = [n for n in names if n not in SCENES and n != "outro"]
    if unknown:
        sys.exit(f"unknown scene: {', '.join(unknown)} (have: {', '.join([*SCENES, 'outro'])})")
    OUT.mkdir(parents=True, exist_ok=True)
    print(f"Writing videos to {OUT.relative_to(ROOT)}/")
    serve(lambda: asyncio.run(record(names)))


DATA = None  # rubixd's data folder while serve runs, for an agent to find the app by


def serve(run) -> None:
    global DATA
    """Starts rubixd (demo mode, a throwaway data folder) and Vite, calls run, stops both."""
    if not shutil.which("ffmpeg"):
        sys.exit("ffmpeg is missing (brew install ffmpeg)")
    rubixd = ROOT / "bin" / ("rubixd.exe" if os.name == "nt" else "rubixd")
    if not rubixd.exists():
        sys.exit("bin/rubixd is missing: run `make backend` (or `make demo-videos`)")
    DATA = data = tempfile.mkdtemp(prefix="rubix-videos-")
    env = {**os.environ, "RUBIX_TOKEN": TOKEN, "RUBIX_ORIGINS": f"http://localhost:{WEB_PORT}"}
    api = subprocess.Popen([str(rubixd), "--demo", "--port", str(API_PORT), "--data-dir", data],
                           env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    web_env = {**os.environ, "VITE_RUBIX_URL": f"http://127.0.0.1:{API_PORT}", "VITE_RUBIX_TOKEN": TOKEN}
    web = subprocess.Popen(["npx", "vite", "--port", str(WEB_PORT), "--strictPort"], cwd=ROOT / "frontend",
                           env=web_env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        wait_for(BASE)
        run()
    finally:
        for proc in (web, api):
            proc.terminate()
            try:
                proc.wait(timeout=10)
            except subprocess.TimeoutExpired:
                proc.kill()
        shutil.rmtree(data, ignore_errors=True)


if __name__ == "__main__":
    main()
