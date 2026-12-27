#!/usr/bin/env python3
"""Takes the Assistant's docs screenshots in demo mode (the demo assistant
needs no key): building from a statement, and Explain on a Review finding.

    make backend && python3 scripts/docs-screenshots/assistant.py

Uses shoot.py's servers and helpers; writes to docs/assets/screenshots/.
"""
import asyncio
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import shoot as S  # noqa: E402
from playwright.async_api import async_playwright  # noqa: E402

CHROME = os.environ.get("SMOKE_CHROME", "/usr/bin/google-chrome")
BUILD = "Build a small web app for my shop: two web servers behind a load balancer, secrets in Key Vault, nothing else public"


async def open_template(page, name: str) -> None:
    await page.get_by_role("button", name="File").click()
    await page.get_by_role("menuitem", name="New from Template…").click()
    await page.wait_for_timeout(600)
    discard = page.get_by_role("button", name="Don't Save")
    if await discard.count():
        await discard.first.click()
        await page.wait_for_timeout(800)
    await page.get_by_text(name, exact=True).first.click()
    await page.get_by_role("button", name="Use this template").click()
    await page.wait_for_timeout(1500)
    discard = page.get_by_role("button", name="Don't Save")
    if await discard.count():
        await discard.first.click()
        await page.wait_for_timeout(1200)


async def run(base: str, only: set[str]) -> None:
    async with async_playwright() as p:
        browser = await p.chromium.launch(executable_path=CHROME if Path(CHROME).exists() else None, args=["--no-sandbox"])
        page = await (await browser.new_context(viewport=S.SIZE)).new_page()
        await page.goto(base)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        await page.get_by_text("Blank diagram", exact=True).click()
        await page.wait_for_timeout(1200)

        # Build from a statement: the draft goes back, the fixed one is proposed.
        await page.locator("nav[aria-label=Main] [aria-label=Assistant]").click()
        await page.get_by_label("Message").fill(BUILD)
        await page.keyboard.press("Enter")
        await page.get_by_text("checks are clean").wait_for(timeout=30_000)
        await page.wait_for_timeout(1500)
        await S.fit(page)
        if not only or "assistant-build" in only:
            await S.shoot(page, "assistant-build")
        await page.get_by_role("button", name="Accept").first.click()
        await page.wait_for_timeout(1500)
        await S.fit(page)
        if not only or "assistant-accepted" in only:
            await S.shoot(page, "assistant-accepted")

        # Earlier chats, behind the clock.
        for ask in ("Can the internet reach the web servers on port 22?", "Review the open diagram and explain the errors"):
            await page.get_by_role("button", name="New chat").click()
            await page.get_by_label("Message").fill(ask)
            await page.keyboard.press("Enter")
            await page.get_by_role("button", name="Send").wait_for(timeout=15_000)
        await page.get_by_role("button", name="Earlier chats").click()
        if not only or "assistant-history" in only:
            await S.shoot(page, "assistant-history", clip={"x": 1060, "y": 74, "width": 380, "height": 520})
        await page.keyboard.press("Escape")

        # Explain a Review finding.
        await page.get_by_role("button", name="New chat").click()
        await open_template(page, "Web tier")
        await page.locator(".rx-review-badge").click()
        await page.wait_for_timeout(800)
        await page.locator(".rx-review__list li, .rx-review li").first.get_by_role("button", name="Explain").click()
        await page.get_by_text("demo assistant, which explains").wait_for(timeout=15_000)
        await page.wait_for_timeout(800)
        if not only or "review-explain" in only:
            await S.shoot(page, "review-explain")
        await browser.close()


def main() -> None:
    rubixd = S.ROOT / "bin" / ("rubixd.exe" if os.name == "nt" else "rubixd")
    if not rubixd.exists():
        sys.exit("bin/rubixd is missing: run `make backend`")
    S.OUT.mkdir(parents=True, exist_ok=True)
    data = tempfile.mkdtemp(prefix="rubix-shots-")
    env = {**os.environ, "RUBIX_TOKEN": S.TOKEN, "RUBIX_ORIGINS": f"http://localhost:{S.WEB_PORT}"}
    api = subprocess.Popen([str(rubixd), "--demo", "--port", str(S.API_PORT), "--data-dir", data],
                           env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    web = subprocess.Popen(["npx", "vite", "--port", str(S.WEB_PORT), "--strictPort"], cwd=S.ROOT / "frontend",
                           env={**os.environ, "VITE_RUBIX_URL": f"http://127.0.0.1:{S.API_PORT}", "VITE_RUBIX_TOKEN": S.TOKEN},
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        S.wait_for(f"http://localhost:{S.WEB_PORT}/")
        asyncio.run(run(f"http://localhost:{S.WEB_PORT}/", set(sys.argv[1:])))
    finally:
        for proc in (web, api):
            proc.terminate()
        shutil.rmtree(data, ignore_errors=True)


if __name__ == "__main__":
    main()
