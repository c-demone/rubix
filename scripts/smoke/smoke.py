#!/usr/bin/env python3
"""Opens the real app in Chrome, in demo mode, and fails on any page error.

    make smoke     # builds rubixd, then runs this

Unit tests check pieces; this checks the app as a person meets it: every
template opens and draws, the panels open, Settings' tabs load, and the
assistant answers. Any uncaught error, React update loop or blocked request
(CORS) fails it. Needs Python 3 with Playwright, and Chrome (or Playwright's
Chromium: set SMOKE_CHROME to its path).
"""
import asyncio
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "docs-screenshots"))
import shoot as S  # noqa: E402  (servers, ports, wait_for)
from playwright.async_api import async_playwright  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
CHROME = os.environ.get("SMOKE_CHROME", "/usr/bin/google-chrome")
TEMPLATES = ["HPC cluster (Slurm)", "Web tier", "Secure HPC landing zone", "Small-business web app", "Azure CycleCloud", "Network starter"]
problems: list[str] = []


def watch(page) -> None:
    page.on("pageerror", lambda e: problems.append(f"page error: {e}"))

    def console(m):
        t = m.text
        if m.type == "error" and ("CORS" in t or "Maximum update depth" in t or "getSnapshot should be cached" in t):
            problems.append(f"console: {t[:200]}")
        elif m.type == "warning" and "getSnapshot should be cached" in t:
            problems.append(f"console: {t[:200]}")
    page.on("console", console)


async def step(name: str, coro) -> None:
    before = len(problems)
    try:
        await coro
    except Exception as e:  # a step that can't finish is a problem too
        problems.append(f"{name}: {str(e).splitlines()[0]}")
    status = "ok" if len(problems) == before else "FAILED"
    print(f"  {status:6} {name}")


async def open_template(page, name: str) -> None:
    picker = page.locator("[aria-label='Start a diagram']")
    if not await picker.count():
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="New from Template…").click()
    await page.get_by_text(name, exact=True).first.click()
    await page.wait_for_timeout(1500)
    discard = page.get_by_role("button", name="Don't Save")
    if await discard.count():
        await discard.first.click()
        await page.wait_for_timeout(1200)
    await page.locator(".react-flow__node").first.wait_for(timeout=10_000)


async def assistant(page) -> None:
    await page.locator("nav[aria-label=Main] [aria-label=Assistant]").click()
    await page.get_by_label("Message").fill("Review the open diagram")
    await page.keyboard.press("Enter")
    await page.get_by_text("Review finds").wait_for(timeout=15_000)


async def assistant_build(page) -> None:
    await page.get_by_role("button", name="New chat").click()
    await page.get_by_label("Message").fill("Build a small web app for my shop behind a load balancer")
    await page.keyboard.press("Enter")
    await page.get_by_text("checks are clean").wait_for(timeout=30_000)
    await page.get_by_text("sent it back").first.wait_for(timeout=5_000)


async def design_doc(page) -> None:
    await page.get_by_role("button", name="File").click()
    await page.get_by_role("menuitem", name="Write Design Doc…").click()
    await page.get_by_role("button", name="Write it").click()
    await page.locator(".rx-docdlg__preview").wait_for(timeout=30_000)
    await page.locator(".rx-docdlg").get_by_role("button", name="Close", exact=True).click()


async def settings_tabs(page) -> None:
    await page.locator("nav[aria-label=Main] [aria-label=Settings]").click()
    tabs = page.locator(".rx-settings__tabs [role=tab]")
    for i in range(await tabs.count()):
        await tabs.nth(i).click()
        await page.wait_for_timeout(300)
    await page.keyboard.press("Escape")


async def run(base: str) -> None:
    async with async_playwright() as p:
        browser = await p.chromium.launch(executable_path=CHROME, args=["--no-sandbox"])
        page = await (await browser.new_context(viewport=S.SIZE)).new_page()
        watch(page)
        await page.goto(base)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        for t in TEMPLATES:
            await step(f"open template: {t}", open_template(page, t))
        await step("Review panel", page.locator(".rx-review-badge").click())
        await step("Assistant: Review the open diagram", assistant(page))
        await step("Assistant: build from a statement", assistant_build(page))
        await step("Design doc", design_doc(page))
        await step("Settings tabs", settings_tabs(page))
        await page.wait_for_timeout(2500)  # agent polling, autosave
        await browser.close()


def main() -> None:
    rubixd = ROOT / "bin" / "rubixd"
    data = tempfile.mkdtemp(prefix="rubix-smoke-")
    env = {**os.environ, "RUBIX_TOKEN": S.TOKEN, "RUBIX_ORIGINS": f"http://localhost:{S.WEB_PORT}", "RUBIX_NO_PRICE_LOOKUP": "1"}
    api = subprocess.Popen([str(rubixd), "--demo", "--port", str(S.API_PORT), "--data-dir", data], env=env,
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    web = subprocess.Popen(["npx", "vite", "--port", str(S.WEB_PORT), "--strictPort"], cwd=ROOT / "frontend",
                           env={**os.environ, "VITE_RUBIX_URL": f"http://127.0.0.1:{S.API_PORT}", "VITE_RUBIX_TOKEN": S.TOKEN},
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        S.wait_for(f"http://localhost:{S.WEB_PORT}/")
        print("Smoke test (demo mode):")
        asyncio.run(run(f"http://localhost:{S.WEB_PORT}/"))
    finally:
        for proc in (web, api):
            proc.terminate()
        shutil.rmtree(data, ignore_errors=True)
    if problems:
        print("\n".join(["", "Problems:"] + [f"  - {x}" for x in problems]))
        sys.exit(1)
    print("No page errors.")


if __name__ == "__main__":
    main()
