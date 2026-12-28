#!/usr/bin/env python3
"""Takes the screenshots in the docs, in demo mode.

    make screenshots          # builds rubixd, then runs this

Needs Python 3, Playwright and its Chromium:

    pip install playwright pillow && python3 -m playwright install chromium

It starts rubixd (--demo, a throwaway data folder) and the Vite dev server on
their own ports, drives the app like a person would, writes PNGs to
docs/assets/screenshots/ and stops both servers. Run it again whenever the UI
changes; the file names stay the same, so the pages don't need editing.

Cost screenshots need Azure's public price list (prices.azure.com); without
it the cost pill says "—" and those shots are skipped.
"""
import asyncio
import os
import shutil
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

from PIL import Image
from playwright.async_api import async_playwright

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "docs" / "assets" / "screenshots"
API_PORT = int(os.environ.get("SHOTS_API_PORT", "9157"))
WEB_PORT = int(os.environ.get("SHOTS_WEB_PORT", "5183"))
TOKEN = "dev-token-change-me-0123"
SIZE = {"width": 1440, "height": 900}
MAX_COLOURS = 256


def wait_for(url: str, timeout: float = 60) -> None:
    end = time.time() + timeout
    while time.time() < end:
        try:
            urllib.request.urlopen(url, timeout=2)
            return
        except Exception:
            time.sleep(0.5)
    sys.exit(f"{url} didn't come up")


def save(png: bytes, name: str) -> None:
    """Writes a screenshot as an 8-bit palette PNG, which keeps it small."""
    path = OUT / f"{name}.png"
    tmp = path.with_suffix(".full.png")
    tmp.write_bytes(png)
    with Image.open(tmp) as im:
        im.convert("RGB").quantize(colors=MAX_COLOURS, method=Image.Quantize.FASTOCTREE).save(path)
    tmp.unlink()
    print(f"  {path.relative_to(ROOT)}  {path.stat().st_size // 1024} KB")


async def shoot(page, name: str, locator=None, clip=None, mouse=True) -> None:
    if mouse:
        await page.mouse.move(1430, 890)  # no hover highlights or tooltips
    await page.wait_for_timeout(400)  # let animations settle
    if locator is not None:
        png = await locator.screenshot()
    else:
        png = await page.screenshot(clip=clip)
    save(png, name)


async def fit(page) -> None:
    """Fits the diagram to the canvas (React Flow's fit view button)."""
    btn = page.locator(".react-flow__controls-fitview")
    if await btn.count():
        await btn.click()
    await page.wait_for_timeout(900)


HUB_ID = ("/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-connectivity"
          "/providers/Microsoft.Network/virtualNetworks/vnet-hub-prod")


async def behind_hub(page) -> None:
    """Joins the open Web tier to a hub someone else owns, by hand as a person would, and routes it through the hub's firewall."""
    await page.keyboard.press("Control+k")
    await page.locator(".rx-toolbox__item", has=page.get_by_text("Existing virtual network", exact=True)).click()
    await page.locator("[aria-label='Close toolbox']").click()
    hub = page.locator(".rx-node.is-existing")
    if not await page.locator(".rx-insp").count():
        await hub.dblclick()
    for label, value in (("Azure resource ID", HUB_ID), ("Address space", "10.0.0.0/16"), ("Firewall private IP", "10.0.1.4")):
        box = page.locator(".rx-insp").get_by_label(label).first
        await box.fill(value)
        await box.press("Tab")
    await hub.click(button="right")
    await page.get_by_role("menuitem", name="Connect to").hover()
    await page.get_by_role("menuitem", name="vnet-web").first.click()
    await page.get_by_role("button", name="Send all traffic through the hub firewall").click()
    await page.get_by_text("goes through it").first.wait_for(timeout=5_000)


async def run(base: str) -> None:
    async with async_playwright() as p:
        browser = await p.chromium.launch()
        ctx = await browser.new_context(viewport=SIZE, accept_downloads=True)
        # Save As in a plain browser: no system file dialog, so Rubix asks for
        # a name instead (answered below) and keeps the file in the browser.
        await ctx.add_init_script("delete window.showSaveFilePicker; delete window.showOpenFilePicker;")
        page = await ctx.new_page()
        page.on("dialog", lambda d: asyncio.ensure_future(d.accept(d.default_value or "diagram")))
        await page.goto(base)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        await page.wait_for_timeout(1500)

        top = {"x": 92, "y": 0, "width": 1348, "height": 80}

        # Template picker, on one with more to see than the first
        await page.get_by_text("Small-business web app").first.click()
        await page.wait_for_timeout(500)
        await shoot(page, "template-picker", page.locator("[aria-label='Start a diagram'] .rx-modal__card"))

        # Web tier: Review with reachability findings
        await page.get_by_text("Web tier").first.click()
        await page.get_by_role("button", name="Use this template").click()
        await page.wait_for_timeout(2000)
        await page.locator(".rx-review-badge").click()
        await page.wait_for_timeout(800)
        await shoot(page, "review-panel")
        await page.locator(".rx-review-badge").click()

        # The resource group view, on a template with two groups
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="New from Template…").click()
        await page.get_by_text("Secure HPC landing zone").first.click()
        await page.get_by_role("button", name="Use this template").click()
        await page.wait_for_timeout(1500)
        await page.locator(".rx-grants__btn").click()
        await page.get_by_role("menuitemradio", name="Resource groups").click()
        await page.wait_for_timeout(900)
        await shoot(page, "resource-groups")

        # A web app behind an existing hub with a firewall
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="New from Template…").click()
        await page.get_by_text("Web tier").first.click()
        await page.get_by_role("button", name="Use this template").click()
        await page.wait_for_timeout(1500)
        await behind_hub(page)
        await page.keyboard.press("Escape")
        await page.wait_for_timeout(300)
        await page.locator(".rx-node.is-existing").click()
        await page.locator(".react-flow__controls-fitview").click()
        await page.wait_for_timeout(700)
        await shoot(page, "hub")

        # HPC template: target picker, canvas, inspector, toolbox
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="New from Template…").click()
        await page.get_by_text("HPC cluster (Slurm)").first.click()
        await page.get_by_role("button", name="Use this template").click()
        await page.wait_for_timeout(1500)
        page_unsaved = page.get_by_role("button", name="Don't Save")
        if await page_unsaved.count():
            await page_unsaved.first.click()
            await page.wait_for_timeout(1500)
        await page.get_by_role("button", name="Choose where this deploys").click()
        await page.wait_for_selector("[aria-label='Where this diagram deploys'] select >> nth=1")
        await page.wait_for_timeout(600)
        await shoot(page, "target-picker", clip={"x": 380, "y": 0, "width": 1060, "height": 300}, mouse=False)
        await page.get_by_role("button", name="Save", exact=True).click()
        await page.wait_for_timeout(800)
        await fit(page)
        await shoot(page, "canvas-hpc")

        await page.get_by_text("vm-login", exact=True).first.dblclick()
        await page.wait_for_timeout(900)
        await shoot(page, "inspector-vm")
        await page.keyboard.press("Escape")
        await page.wait_for_timeout(300)

        await page.get_by_role("button", name="Add resource").click()
        await page.wait_for_timeout(800)
        await shoot(page, "toolbox", clip={"x": 0, "y": 0, "width": 720, "height": 900})
        await page.get_by_role("button", name="Add resource").click()

        # Light theme hero for the home page
        await page.get_by_role("button", name="Switch to light mode").click()
        await fit(page)
        await shoot(page, "canvas-hpc-light")
        await page.get_by_role("button", name="Switch to dark mode").click()
        await page.wait_for_timeout(600)

        # Cost breakdown (only when Azure's price list answered)
        cost = page.locator(".rx-cost-btn")
        if await cost.count() and "—" not in await cost.inner_text():
            await cost.click()
            await page.wait_for_timeout(600)
            await shoot(page, "cost-breakdown", page.locator(".rx-costpanel"))
            await page.keyboard.press("Escape")
        else:
            print("  cost-breakdown skipped: Azure's price list isn't reachable")

        # Environment: the menu, then production
        await page.get_by_role("button", name="Development", exact=True).click()
        await page.wait_for_timeout(500)
        await shoot(page, "environment-menu", clip={"x": 92, "y": 0, "width": 700, "height": 270}, mouse=False)
        await page.get_by_role("menuitemradio", name="Production").click()
        await page.wait_for_timeout(600)
        await shoot(page, "environment-production", clip=top)

        # Deploy in demo mode: the dock, then its Versions tab
        await page.get_by_role("button", name="Deploy", exact=True).click()
        await page.wait_for_selector(".rx-dock__progress .ok", timeout=120_000)
        await page.wait_for_timeout(800)
        dock = page.locator(".rx-dock")
        await shoot(page, "deploy-dock", dock)
        await page.get_by_role("tab", name="Versions").click()
        await page.wait_for_timeout(800)
        await shoot(page, "versions-tab", dock)
        await page.get_by_role("button", name="Close dock").click()

        # Save it, make a dev copy, change it, Promote
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="Save As…").click()
        await page.wait_for_timeout(800)
        await page.get_by_role("button", name="File").click()
        await page.get_by_role("menuitem", name="Make Dev Copy…").click()
        await page.wait_for_selector(".rx-devcopy")
        await page.wait_for_timeout(800)
        await page.get_by_text("vm-compute-4", exact=True).first.click()
        await page.keyboard.press("Delete")
        await page.wait_for_timeout(600)
        await page.locator(".rx-devcopy").click()
        await page.wait_for_selector(".rx-promote footer .apply")
        await page.wait_for_timeout(600)
        await shoot(page, "promote-dialog", page.locator(".rx-promote"))
        await page.get_by_role("button", name="Cancel").click()

        # Connections page
        await page.get_by_role("button", name="Connections").first.click()
        await page.wait_for_timeout(1200)
        await shoot(page, "connections-page", clip={"x": 0, "y": 0, "width": 1440, "height": 430})

        await browser.close()


def main() -> None:
    rubixd = ROOT / "bin" / ("rubixd.exe" if os.name == "nt" else "rubixd")
    if not rubixd.exists():
        sys.exit("bin/rubixd is missing: run `make backend` (or `make screenshots`)")
    OUT.mkdir(parents=True, exist_ok=True)
    data = tempfile.mkdtemp(prefix="rubix-shots-")
    env = {**os.environ, "RUBIX_TOKEN": TOKEN, "RUBIX_ORIGINS": f"http://localhost:{WEB_PORT}"}
    api = subprocess.Popen([str(rubixd), "--demo", "--port", str(API_PORT), "--data-dir", data],
                           env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    web_env = {**os.environ, "VITE_RUBIX_URL": f"http://127.0.0.1:{API_PORT}", "VITE_RUBIX_TOKEN": TOKEN}
    web = subprocess.Popen(["npx", "vite", "--port", str(WEB_PORT), "--strictPort"], cwd=ROOT / "frontend",
                           env=web_env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        wait_for(f"http://localhost:{WEB_PORT}/")
        print(f"Writing screenshots to {OUT.relative_to(ROOT)}/")
        asyncio.run(run(f"http://localhost:{WEB_PORT}/"))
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
