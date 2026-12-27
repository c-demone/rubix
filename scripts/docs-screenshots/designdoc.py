#!/usr/bin/env python3
"""Writes a design doc in demo mode and keeps what it makes: the dialog's
screenshot (docs/assets/screenshots/design-doc.png) and the Word, Markdown
and PDF files (build/design-doc/). The PDF is printed from the same HTML by
Chrome, as the desktop app prints it.

    make backend && python3 scripts/docs-screenshots/designdoc.py ["Template name"]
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
OUT = S.ROOT / "build" / "design-doc"


async def run(base: str, template: str) -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    async with async_playwright() as p:
        browser = await p.chromium.launch(executable_path=CHROME if Path(CHROME).exists() else None, args=["--no-sandbox"])
        ctx = await browser.new_context(viewport=S.SIZE, accept_downloads=True)
        page = await ctx.new_page()
        await page.goto(base)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        await page.get_by_text(template, exact=True).first.click()
        await page.get_by_role("button", name="Use this template").click()
        await page.locator(".react-flow__node").first.wait_for()
        await page.wait_for_timeout(1500)

        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="Write Design Doc…").click()
        await page.wait_for_timeout(500)
        await page.get_by_role("button", name="Write it").click()
        frame = page.locator(".rx-docdlg__preview")
        await frame.wait_for(timeout=30_000)
        await page.wait_for_timeout(1500)
        await S.shoot(page, "design-doc")

        for label in ("Word", "Markdown"):
            async with page.expect_download() as d:
                await page.get_by_role("button", name=label, exact=True).click()
            dl = await d.value
            await dl.save_as(OUT / dl.suggested_filename)
            print(f"  {OUT.relative_to(S.ROOT)}/{dl.suggested_filename}")

        html = await frame.get_attribute("srcdoc")
        pdf = await ctx.new_page()
        await pdf.set_content(html)
        name = template.replace(" ", "-").lower() + "-design.pdf"
        await pdf.pdf(path=str(OUT / name), format="A4", print_background=True)
        print(f"  {OUT.relative_to(S.ROOT)}/{name}")
        await browser.close()


def main() -> None:
    template = sys.argv[1] if len(sys.argv) > 1 else "Small-business web app"
    data = tempfile.mkdtemp(prefix="rubix-doc-")
    env = {**os.environ, "RUBIX_TOKEN": S.TOKEN, "RUBIX_ORIGINS": f"http://localhost:{S.WEB_PORT}"}
    api = subprocess.Popen([str(S.ROOT / "bin" / "rubixd"), "--demo", "--port", str(S.API_PORT), "--data-dir", data],
                           env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    web = subprocess.Popen(["npx", "vite", "--port", str(S.WEB_PORT), "--strictPort"], cwd=S.ROOT / "frontend",
                           env={**os.environ, "VITE_RUBIX_URL": f"http://127.0.0.1:{S.API_PORT}", "VITE_RUBIX_TOKEN": S.TOKEN},
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        S.wait_for(f"http://localhost:{S.WEB_PORT}/")
        asyncio.run(run(f"http://localhost:{S.WEB_PORT}/", template))
    finally:
        for proc in (web, api):
            proc.terminate()
        shutil.rmtree(data, ignore_errors=True)


if __name__ == "__main__":
    main()
