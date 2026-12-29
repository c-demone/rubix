#!/usr/bin/env python3
"""Makes the training videos: the real app, paced by a recorded voice.

    python3 scripts/training/training.py script 04          # the lines to read out
    python3 scripts/training/training.py split 04 take.m4a  # one recording → one file a line
    python3 scripts/training/training.py record 04          # the video, with voice and captions

A lesson is a file in lessons/: a list of lines, each with what is said and what
happens on screen. `record` plays the voice's timing to the app, so the pointer
is where the words are, whoever is speaking and however fast. With no voice
recorded, it uses the time the words would take, and the video is silent.

Everything goes to build/training/<lesson>/ (not in git): voice/, the MP4 and
its captions (.vtt). Lines that need Azure's price list are left out when it
can't be reached, so record the final version where it can be.

Needs what `make demo-videos` needs (Playwright and its Chromium, ffmpeg); it
uses the same servers, pointer and screen capture.
"""
import asyncio
import importlib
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
sys.path[:0] = [str(HERE), str(HERE.parent / "demo-videos"), str(HERE.parent / "smoke")]
import record as R  # noqa: E402
from windows import Windows  # noqa: E402
from smoke import open_template  # noqa: E402
from playwright.async_api import async_playwright  # noqa: E402

OUT = R.ROOT / "build" / "training"
# The app at 1440 × 810, filmed at 1920 × 1080: everything a third bigger, so it reads on a small screen.
VIEW, SCALE = {"width": 1440, "height": 810}, 4 / 3
FASTER = 8                # how much quicker a wait goes by
ENDING_TITLE = "Try it yourself: the steps are on this lesson's page"
GAP = 0.55                # a breath between lines
WORDS_PER_SECOND = 2.35   # about 140 words a minute, when there's no voice yet
ENDING = (HERE / "ending.txt").read_text().strip()   # every film's last line, said over the Rubix mark

CARDS = r"""
addEventListener('DOMContentLoaded', () => {
  const css = document.createElement('style');
  css.textContent = `
    .tr-card{position:fixed;inset:0;z-index:2147483640;display:flex;flex-direction:column;justify-content:center;
      padding:0 130px;background:rgba(10,12,16,.93);color:#f2f3f7;opacity:0;transition:opacity .6s;pointer-events:none}
    .tr-card.on{opacity:1}
    .tr-card span{font:500 22px/1.3 "JetBrains Mono",monospace;color:#50a8ff}
    .tr-card h1{margin:10px 0 0;font:700 68px/1.1 "Space Grotesk",Inter,sans-serif;letter-spacing:-.02em}
    .tr-card p{margin:0;padding:12px 0;font:500 38px/1.3 "Space Grotesk",Inter,sans-serif;opacity:0;translate:0 10px;transition:opacity .5s,translate .5s}
    .tr-card p.on{opacity:1;translate:0 0}
    #tr-ring{position:fixed;z-index:2147483600;pointer-events:none;border:3px solid #ffd257;border-radius:14px;opacity:0;
      box-shadow:0 0 0 5px rgba(255,210,87,.22);transition:opacity .25s}
    #tr-ring.on{opacity:1}`;
  document.head.appendChild(css);
  const card = document.body.appendChild(Object.assign(document.createElement('div'), {className: 'tr-card'}));
  const ring = document.body.appendChild(Object.assign(document.createElement('div'), {id: 'tr-ring'}));
  window.__card = (html, now) => {
    if (html === null) { card.classList.remove('on'); return; }
    if (now) card.style.transition = 'none';
    card.innerHTML = html; card.classList.add('on'); card.offsetWidth; card.style.transition = '';
  };
  window.__cardLine = (i) => card.querySelectorAll('p')[i].classList.add('on');
  window.__ring = (b) => {
    if (!b) { ring.classList.remove('on'); return; }
    Object.assign(ring.style, {left: b.x - 7 + 'px', top: b.y - 7 + 'px', width: b.width + 8 + 'px', height: b.height + 8 + 'px'});
    ring.classList.add('on');
  };
});
"""


# Whether this computer reaches Azure's public price list.
PRICES = "() => fetch('https://prices.azure.com/api/retail/prices?$top=1', {mode: 'no-cors', signal: AbortSignal.timeout(4000)}).then(() => true, () => false)"

class Teacher(Windows, R.Director):
    """A Director that knows how long the current line lasts."""

    def __init__(self, page):
        super().__init__(page)
        self.x, self.y = VIEW["width"] / 2, VIEW["height"] / 2
        self.began, self.length = time.monotonic(), 0.0
        self.shield = page.locator(".rx-review-badge")
        self.cost = page.locator(".rx-cost-btn")

        self.fast: list[tuple[float, float]] = []  # waits to speed up, as (start, end)
        self.dock, self.panel, self.root = page.locator(".rx-dock"), page.locator(".rx-right"), R.ROOT

    def node(self, name):
        return self.page.locator(".rx-node", has_text=name).first

    async def deployed(self) -> None:
        """Waits for the deploy to finish. The film shows the wait eight times as fast."""
        began = time.time()
        await self.dock.get_by_text("Finished").wait_for(timeout=90_000)
        self.fast.append((began, time.time()))

    def warp(self, t: float) -> float:
        """A moment's place in the film, with the waits sped up."""
        return t - sum((min(t, b) - a) * (1 - 1 / FASTER) for a, b in self.fast if t > a)

    def button(self, name):
        return self.page.get_by_role("button", name=name, exact=True)

    def review_card(self, text):
        """The innermost card in the side panel that holds this text and has buttons of its own."""
        return self.panel.locator("li, article, .rx-finding").filter(has_text=text).filter(has=self.page.get_by_role("button")).last

    async def opening(self, title: str) -> None:
        """Holds the title card for the first words, then shows the app."""
        await self.until(0.55)
        await self.title(None)
        await self.until(1)

    async def glide(self, x: float, y: float, s: float = 0.7) -> None:
        await self.move_to(x, y, s)

    async def glide_to(self, locator, s: float = 0.7) -> None:
        await self.point(locator, s)

    async def fit(self) -> None:
        await self.page.locator(".react-flow__controls-fitview").click()
        await self.pause(0.6)

    async def add(self, name: str) -> None:
        """Clicks a resource in the open toolbox."""
        item = self.page.locator(".rx-toolbox__item", has=self.page.get_by_text(name, exact=True)).first
        await item.scroll_into_view_if_needed()
        await self.click(item, s=0.6)
        await self.pause(0.4)

    async def demo_target(self) -> None:
        await self.click(self.page.get_by_text("Choose where this deploys"), s=0.7)
        await self.pause(0.5)
        await self.click(self.button("Save"), s=0.6)
        await self.page.locator(".rx-target__label", has_text="Demo subscription").wait_for(timeout=5_000)

    def box(self, name):
        return self.page.get_by_text(name, exact=True).first

    def finding(self, text):
        """The card in the Review panel that holds this text."""
        return self.page.locator(".rx-review li").filter(has_text=text).first

    async def until(self, part: float) -> None:
        """Waits until this much of the line has been said (0 to 1)."""
        left = self.began + self.length * part - time.monotonic()
        if left > 0:
            await self.pause(left)

    async def type(self, locator, text: str, move: bool = True) -> None:
        if move:
            await self.click(locator, s=0.4)
        await locator.press("ControlOrMeta+a")
        await self.page.keyboard.type(text, delay=70)

    async def ring(self, locator) -> None:
        """Rings an element, or a box as x, y, width and height."""
        box = locator if locator is None or isinstance(locator, dict) else await locator.bounding_box()
        await self.page.evaluate("b => window.__ring(b)", box)

    async def title(self, small: str | None, big: str = "") -> None:
        html = None if small is None else f"<span>{small}</span><h1>{big}</h1>"
        await self.page.evaluate("h => window.__card(h)", html)

    async def recap(self, title: str, lines: list[str]) -> None:
        body = f"<span>{title}</span>" + "".join(f"<p>{x}</p>" for x in lines)
        await self.page.evaluate("h => window.__card(h)", body)
        for i in range(len(lines)):
            await self.until(0.03 + i * 0.13)
            await self.page.evaluate("i => window.__cardLine(i)", i)


def lesson(number: str):
    return importlib.import_module(f"lessons.l{int(number):02d}")


def spoken(le) -> list[str]:
    """Everything the voice says: the lesson's lines, then the ending every film has."""
    return [text for _, text, _, _ in le.BEATS] + [ENDING]


def folder(le) -> Path:
    return OUT / f"{le.NUMBER}-{le.SLUG}"


def duration(path: Path) -> float:
    out = subprocess.run(["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "json", str(path)],
                         check=True, capture_output=True, text=True).stdout
    return float(json.loads(out)["format"]["duration"])


def voice_for(le, i: int) -> Path | None:
    return next(iter(sorted((folder(le) / "voice").glob(f"{i + 1:02d}*.*"))), None)


# --- script ---------------------------------------------------------------------

def script(le) -> None:
    out = folder(le) / "script.md"
    out.parent.mkdir(parents=True, exist_ok=True)
    lines = [f"# Lesson {int(le.NUMBER)}: {le.TITLE}", "",
             "Read each numbered line out loud. Stop for about three seconds between lines.", ""]
    lines += [f"{i}. {text}\n" for i, text in enumerate(spoken(le), 1)]
    out.write_text("\n".join(lines))
    print(out.relative_to(R.ROOT))


# --- split ----------------------------------------------------------------------

CLEAN = "highpass=f=75,afftdn=nf=-28,loudnorm=I=-16:TP=-1.5:LRA=9"


def listen(take: Path, what: str) -> str:
    return subprocess.run(["ffmpeg", "-hide_banner", "-i", str(take), "-af", what, "-f", "null", "-"],
                          capture_output=True, text=True).stderr


def split(le, take: Path) -> None:
    """Cuts one recording into a file a line, at its longest silences."""
    need = len(spoken(le))
    # Quiet means well below this recording's own average, whatever the microphone.
    mean = float(re.search(r"mean_volume: (-?[\d.]+)", listen(take, "volumedetect")).group(1))
    log = listen(take, f"highpass=f=75,silencedetect=noise={mean - 16:.0f}dB:d=0.5")
    starts = [float(x) for x in re.findall(r"silence_start: (-?[\d.]+)", log)]
    ends = [float(x) for x in re.findall(r"silence_end: ([\d.]+)", log)]
    total = duration(take)
    gaps = [(max(s, 0), e) for s, e in zip(starts, ends + [total])]
    head = gaps[0][1] if gaps and gaps[0][0] < 0.05 else 0.0
    tail = gaps[-1][0] if gaps and gaps[-1][1] > total - 0.05 else total
    inner = [g for g in gaps if g[0] > head and g[1] < tail]
    if len(inner) < need - 1:
        sys.exit(f"heard {len(inner) + 1} lines, the script has {need}: leave a longer pause between lines")
    cuts = sorted(sorted(inner, key=lambda g: g[0] - g[1])[:need - 1])
    shortest = min(e - s for s, e in cuts)
    others = [e - s for s, e in inner if (s, e) not in cuts]
    if others and max(others) > shortest * 0.8:
        print(f"check the cuts: a pause inside a line ({max(others):.1f} s) is nearly as long as one between lines ({shortest:.1f} s)")
    dest = folder(le) / "voice"
    shutil.rmtree(dest, ignore_errors=True)
    dest.mkdir(parents=True)
    spans = zip([head] + [e for _, e in cuts], [s for s, _ in cuts] + [tail])
    for i, ((a, b), text) in enumerate(zip(spans, spoken(le)), 1):
        a, b = max(a - 0.08, 0), min(b + 0.15, total)
        out = dest / f"{i:02d}.wav"
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-ss", f"{a:.3f}", "-to", f"{b:.3f}", "-i", str(take),
                        "-af", CLEAN, "-ar", "48000", "-ac", "1", str(out)], check=True)
        print(f"  {out.name}  {b - a:5.1f} s  {text[:60]}…")


# --- record ---------------------------------------------------------------------

def stamp(t: float) -> str:
    return f"{int(t // 3600):02d}:{int(t % 3600 // 60):02d}:{t % 60:06.3f}"


def captions(said: list[tuple[float, float, str]]) -> str:
    """WebVTT: each line cut into sentences, timed by their length."""
    out = ["WEBVTT", ""]
    for start, length, text in said:
        parts: list[str] = []
        for s in re.split(r"(?<=[.?!])\s+", text):
            if parts and len(parts[-1]) + len(s) < 42:
                parts[-1] += " " + s
            else:
                parts.append(s)
        at, chars = start, sum(map(len, parts))
        for p in parts:
            end = at + length * len(p) / chars
            out += [f"{stamp(at)} --> {stamp(end - 0.04)}", p, ""]
            at = end
    return "\n".join(out)


async def closing(browser, frames: Path, seconds: float, out: Path, line: str = "", size: int = 300) -> None:
    """The Rubix mark putting itself together, stepped frame by frame. The line comes up under it."""
    page = await (await browser.new_context(viewport=VIEW)).new_page()
    await page.goto(R.BASE + f"?showcase=loader&size={size}&bg=0a0c10")
    await page.wait_for_selector(".rl svg")
    await page.wait_for_timeout(400)
    await page.evaluate("""line => {
      const p = document.body.appendChild(document.createElement('p')); p.textContent = line
      p.style.cssText = 'position:fixed;left:0;right:0;bottom:11%;margin:0;text-align:center;color:#f2f3f7;font:500 34px/1.3 "Space Grotesk",Inter,sans-serif'
      p.animate([{opacity: 0, translate: '0 10px'}, {opacity: 1, translate: '0 0'}], {duration: 600, delay: 500, fill: 'both', easing: 'ease-out'})
      document.getAnimations().forEach(a => a.pause())
    }""", line)
    step = 2  # 30 pictures a second is smooth enough, and half the work
    for i in range(int(seconds * R.FPS / step)):
        await page.evaluate("t => document.getAnimations().forEach(a => a.currentTime = t)", i * step * 1000 / R.FPS)
        await page.screenshot(path=frames / f"end-{i:04d}.jpg", type="jpeg", quality=94, scale="device")
    await page.context.close()
    R.ffmpeg(["-framerate", str(R.FPS / step), "-i", str(frames / "end-%04d.jpg"), "-vf",
              f"scale={R.SIZE['width']}:{R.SIZE['height']},fade=in:st=0:d=0.3,fps={R.FPS},format=yuv420p"], out)


def join(parts: list[Path], out: Path) -> None:
    """One film from parts made the same way."""
    names = out.with_suffix(".txt")
    names.write_text("".join(f"file '{p.name}'\n" for p in parts))
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-f", "concat", "-safe", "0", "-i", str(names), "-c", "copy", str(out)], check=True)
    names.unlink()
    for p in parts:
        p.unlink()


async def film(le) -> None:
    dest = folder(le)
    dest.mkdir(parents=True, exist_ok=True)
    async with async_playwright() as p:
        # The scale is set on the browser, not the page: a page's own scale isn't in the film.
        browser = await p.chromium.launch(executable_path=os.environ.get("TRAINING_CHROME") or None, args=[
            f"--force-device-scale-factor={SCALE:.6f}", f"--window-size={VIEW['width']},{VIEW['height']}"])
        ctx = await browser.new_context(viewport=VIEW)
        await ctx.add_init_script("delete window.showSaveFilePicker; delete window.showOpenFilePicker;")
        await ctx.add_init_script(R.OVERLAY)
        await ctx.add_init_script(CARDS)
        page = await ctx.new_page()
        await page.goto(R.BASE)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        await page.wait_for_timeout(1200)
        # START: a template's name, a diagram's path, "blank", or nothing for the start screen.
        start = getattr(le, "START", None)
        if start and start.endswith(".rbx"):
            async with page.expect_file_chooser() as chooser:
                await page.get_by_role("button", name="Open…", exact=True).click()
            await (await chooser.value).set_files(R.ROOT / start)
            await page.locator(".react-flow__node").first.wait_for(timeout=10_000)
        elif start == "blank":
            await page.get_by_role("button", name="Blank diagram", exact=True).click()
        elif start:
            await open_template(page, start)
        if start and start != "blank":
            await page.locator(".react-flow__controls-fitview").click()
        await page.mouse.move(VIEW["width"] / 2, VIEW["height"] - 6)
        await page.wait_for_timeout(1500)
        d = Teacher(page)
        if hasattr(le, "prepare"):
            await le.prepare(d)
        # The start screen's own prices are built in, so ask the price list itself.
        prices = await page.evaluate(PRICES)

        frames = Path(tempfile.mkdtemp(prefix="rubix-lesson-"))
        cast = R.Screencast(page, frames)
        await page.evaluate("h => window.__card(h, true)", f"<span>Lesson {int(le.NUMBER)}</span><h1>{le.TITLE}</h1>")
        await cast.start()
        await d.pause(0.8)
        said, tracks, skipped = [], [], []
        for i, (name, text, act, needs) in enumerate(le.BEATS):
            if needs == "prices" and not prices:
                skipped.append(name)
                continue
            voice = voice_for(le, i)
            d.length = duration(voice) if voice else len(text.split()) / WORDS_PER_SECOND
            d.began, at = time.monotonic(), time.time()
            said.append((at, d.length, text))
            if voice:
                tracks.append((at, voice))
            try:
                await act(d)
            except Exception:
                await page.screenshot(path=dest / "failed.png")
                raise
            late = time.monotonic() - d.began - d.length
            if late > 0.4:
                print(f"  {name}: the screen runs {late:.1f} s past the voice")
            await d.until(1)
            await d.pause(GAP)
        await d.pause(1.2)
        end = await cast.stop()
        cast.frames = [(d.warp(t), f) for t, f in cast.frames]
        end, said, tracks = d.warp(end), [(d.warp(a), n, t) for a, n, t in said], [(d.warp(a), v) for a, v in tracks]
        zero = min(t for t, _ in cast.frames)
        silent, main_part, last_part = (dest / f"{x}.mp4" for x in ("silent", "part-1", "part-2"))
        cast.encode(end, main_part)
        print(f"  {len(cast.frames) / (end - zero):.0f} new frames a second")
        voice = voice_for(le, len(le.BEATS))
        length = duration(voice) if voice else len(ENDING.split()) / WORDS_PER_SECOND
        await closing(browser, frames, max(length + 2, 6), last_part, ENDING_TITLE)
        said.append((zero + duration(main_part) + 0.9, length, ENDING))
        if voice:
            tracks.append((said[-1][0], voice))
        join([main_part, last_part], silent)
        shutil.rmtree(frames, ignore_errors=True)
        await browser.close()

    video = dest / f"{le.NUMBER}-{le.SLUG}.mp4"
    said = [(a - zero, n, t) for a, n, t in said]
    (dest / f"{le.NUMBER}-{le.SLUG}.vtt").write_text(captions(said))
    if tracks:
        args, chain = [], []
        for n, (at, v) in enumerate(tracks, 1):
            args += ["-i", str(v)]
            ms = int((at - zero) * 1000)
            chain.append(f"[{n}:a]aresample=48000,aformat=channel_layouts=mono,adelay={ms}[a{n}]")
        mix = "".join(f"[a{n}]" for n in range(1, len(tracks) + 1)) + f"amix=inputs={len(tracks)}:normalize=0,apad[a]"
        subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(silent), *args, "-filter_complex", ";".join(chain + [mix]),
                        "-map", "0:v", "-map", "[a]", "-shortest", "-c:v", "copy", "-c:a", "aac", "-b:a", "160k",
                        "-movflags", "+faststart", str(video)], check=True)
        silent.unlink()
    else:
        silent.replace(video)
    print(f"  {video.relative_to(R.ROOT)}  {duration(video):.0f} s, {video.stat().st_size // 1024} KB")
    if skipped:
        print(f"  left out, because Azure's prices can't be reached: {', '.join(skipped)}")


def main() -> None:
    if len(sys.argv) < 3 or sys.argv[1] not in ("script", "split", "record"):
        sys.exit(__doc__)
    what, le = sys.argv[1], lesson(sys.argv[2])
    if what == "script":
        script(le)
    elif what == "split":
        split(le, Path(sys.argv[3]))
    else:
        R.serve(lambda: asyncio.run(film(le)))


if __name__ == "__main__":
    main()
