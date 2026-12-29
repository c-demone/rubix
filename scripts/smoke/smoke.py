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
import re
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
    await picker.locator(".rx-start__row", has=page.get_by_text(name, exact=True)).click()
    await picker.get_by_role("img", name=f"Toy model of {name}").wait_for(timeout=5_000)
    await page.get_by_role("button", name="Use this template").click()
    await page.wait_for_timeout(1500)
    discard = page.get_by_role("button", name="Don't Save")
    if await discard.count():
        await discard.first.click()
        await page.wait_for_timeout(1200)
    await page.locator(".react-flow__node").first.wait_for(timeout=10_000)


async def headers_fit(page) -> None:
    """Every container's header ends inside its box, for the template that's open."""
    over = await page.evaluate("""() => [...document.querySelectorAll('.rx-container')].filter((c) =>
      c.querySelector(':scope>.rx-container__label').getBoundingClientRect().right > c.getBoundingClientRect().right + 0.5)
      .map((c) => c.querySelector('.rx-container__name').textContent)""")
    if over:
        raise AssertionError(f"headers run past their box: {', '.join(over)}")


async def top_bar(page) -> None:
    """The top bar stays on one line, with nothing cut off, down to 1100 px and with a long target."""
    # Long names for the measuring only: later steps find the diagram by its real one.
    names = {".rx-crumbs b": "A diagram with quite a long name", ".rx-target__label": "A production subscription with a very long name (Canada Central)"}
    swap = "([q, t]) => { const e = document.querySelector(q); const was = e.textContent; e.textContent = t; return was }"
    real = {q: await page.evaluate(swap, [q, t]) for q, t in names.items()}
    for w in (1920, 1501, 1440, 1401, 1291, 1280, 1171, 1100):
        await page.set_viewport_size({"width": w, "height": 900})
        await page.wait_for_timeout(150)
        height, over = await page.evaluate("() => { const t = document.querySelector('.rx-top'); return [t.offsetHeight, t.scrollWidth - t.clientWidth] }")
        if height > 60 or over > 1:
            raise AssertionError(f"at {w} px: {height} px high, {over} px too wide")
    await page.set_viewport_size(S.SIZE)
    for q, t in real.items():
        await page.evaluate(swap, [q, t])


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


async def panel_tabs(page) -> None:
    """Inspector, Review and Assistant share one panel: opening one keeps the others."""
    tabs = page.locator(".rx-right [role=tab]")
    front = page.locator(".rx-right [role=tab][aria-selected=true]")

    async def expect(name: str, n: int) -> None:
        got, count = await front.inner_text(), await tabs.count()
        if not got.startswith(name) or count != n or await page.locator(".rx-right").count() != 1:
            raise AssertionError(f"expected {name} in front of {n} tabs, got {got!r} of {count}")

    await page.get_by_label("Message").fill("half a thought")
    if (await page.locator(".rx-review-badge").get_attribute("aria-pressed")) == "false":
        await page.locator(".rx-review-badge").click()
    await expect("Review", 2)
    await page.locator(".react-flow__controls-fitview").click()
    await page.wait_for_timeout(900)
    # The assistant's proposal card may cover part of the canvas, so go straight to the box.
    await page.locator(".react-flow__node").last.dispatch_event("dblclick")
    await expect("Inspector", 3)
    await page.keyboard.press("Escape")  # closes the tab in front only
    await expect("Review", 2)
    await page.get_by_label("Close Review").click()
    await expect("Assistant", 1)
    await page.keyboard.press("Escape")  # never puts the chat away
    await page.locator(".rx-canvas").click(position={"x": 5, "y": 5})
    await page.get_by_label("Close Assistant").click()
    if await tabs.count():
        raise AssertionError("the panel is still there with every tab closed")
    await page.locator("nav[aria-label=Main] [aria-label=Assistant]").click()
    if await page.get_by_label("Message").input_value() != "half a thought":
        raise AssertionError("closing the Assistant lost what was typed")
    if not await page.locator(".rx-msg.user").count():
        raise AssertionError("closing the Assistant cleared the chat")
    await page.get_by_label("Message").fill("")


async def design_doc(page) -> None:
    await page.get_by_role("button", name="File").click()
    await page.get_by_role("menuitem", name="Write Design Doc…").click()
    await page.get_by_role("button", name="Write it").click()
    await page.locator(".rx-docdlg__preview").wait_for(timeout=30_000)
    await page.locator(".rx-docdlg").get_by_role("button", name="Close", exact=True).click()


async def chat_history(page) -> None:
    """A diagram gets its last chat back after a restart, and earlier ones are a click away."""
    await page.get_by_role("button", name="New chat").click()
    await page.get_by_label("Message").fill("Review this again")
    await page.keyboard.press("Enter")
    await page.get_by_text("Review finds").wait_for(timeout=15_000)
    await page.get_by_role("button", name="File").click()
    await page.get_by_role("menuitem", name=re.compile(r"^Save(?! as)", re.I)).click()
    await page.locator("[aria-label='unsaved changes']").wait_for(state="detached", timeout=5_000)
    name = await page.locator(".rx-crumbs b").inner_text()
    await page.wait_for_timeout(500)
    await page.reload()
    await page.locator("[aria-label='Start a diagram']").get_by_text(name).first.click()
    await page.locator(".rx-msg.user", has_text="Review this again").wait_for(timeout=10_000)
    await page.get_by_role("button", name="Earlier chats").click()
    await page.locator(".rx-chats__list .open", has_text="Review the open diagram").or_(
        page.locator(".rx-chats__list .open", has_text="Build a small web app")).first.click()
    await page.locator(".rx-msg.user", has_text="Review this again").wait_for(state="detached", timeout=5_000)


async def costs_page(page) -> None:
    """The open diagram's own costs: nothing deployed, so no billed figures. A resource leads back to its box."""
    await open_template(page, "Web tier")
    await page.locator("nav[aria-label=Main] [aria-label=Costs]").click()
    await page.get_by_text("Not deployed yet").wait_for(timeout=10_000)
    await page.locator(".rx-costtable button").first.click()
    await page.locator(".react-flow__node.selected").wait_for(timeout=5_000)


async def keyboard(page) -> None:
    """Without the mouse: a box shows a ring and Enter opens it; Enter still presses buttons; dialogs
    keep Tab inside, close on Esc and give the keyboard back."""
    await page.locator(".react-flow__node").first.focus()
    for _ in range(10):  # past the badges inside a box, to the next box
        await page.keyboard.press("Tab")
        if await page.evaluate("() => document.activeElement.matches('.react-flow__node')"):
            break
    ring = await page.evaluate("""() => { const n = document.activeElement.querySelector(':scope>.rx-node,:scope>.rx-container');
      return n ? getComputedStyle(n).outlineStyle : 'not on a box' }""")
    if ring != "solid":
        raise AssertionError(f"no ring round the box with the keyboard: {ring}")
    await page.keyboard.press("Enter")
    await page.locator(".rx-insp").wait_for(timeout=5_000)
    settings = page.locator("nav[aria-label=Main] [aria-label=Settings]")
    await settings.focus()
    await page.keyboard.press("Enter")
    await page.locator(".rx-settings").wait_for(timeout=5_000)
    for _ in range(30):
        await page.keyboard.press("Tab")
        if not await page.evaluate("() => !!document.activeElement.closest('[aria-modal]')"):
            raise AssertionError("Tab left the Settings dialog")
    await page.keyboard.press("Escape")
    await page.locator(".rx-settings").wait_for(state="detached", timeout=5_000)
    if await page.evaluate("() => document.activeElement.getAttribute('aria-label')") != "Settings":
        raise AssertionError("closing Settings didn't give the keyboard back")


async def stays_in_view(page) -> None:
    """The side panel never covers the box being edited, and opening it doesn't zoom."""
    await page.keyboard.press("Escape")
    await open_template(page, "Web tier")
    canvas = page.locator(".rx-canvas")
    for close in await page.locator(".rx-right__tab [aria-label^=Close]").all():
        await close.click()
    c = await canvas.bounding_box()
    box = page.locator(".react-flow__node:has(> .rx-node)").first
    b = await box.bounding_box()
    # Drag the canvas until the box sits at its right edge.
    await page.mouse.move(c["x"] + 12, c["y"] + c["height"] / 2)
    await page.mouse.down()
    await page.mouse.move(c["x"] + 12 + (c["x"] + c["width"] - 20) - (b["x"] + b["width"]), c["y"] + c["height"] / 2, steps=8)
    await page.mouse.up()
    wide = (await box.bounding_box())["width"]
    await box.dblclick()
    await page.locator(".rx-insp").wait_for(timeout=5_000)
    await page.wait_for_timeout(700)
    c, b = await canvas.bounding_box(), await box.bounding_box()
    if b["x"] + b["width"] > c["x"] + c["width"]:
        raise AssertionError("the inspector hides the box it's for")
    if abs(b["width"] - wide) > 1:
        raise AssertionError("opening the inspector changed the zoom")


async def resource_groups(page) -> None:
    """The view opens from the menu, dragging a box to another group changes only its group, and Undo takes it back."""
    await open_template(page, "Secure HPC landing zone")
    unsaved = page.get_by_role("button", name="Don't Save")
    if await unsaved.count():
        await unsaved.first.click()
    vm = page.locator(".rx-node", has_text="vm-hpc-login")
    assert not await vm.locator(".rx-rg").count(), "a VM in its network's group has a badge"
    await page.locator(".rx-node", has_text="sthpcdata").locator(".rx-rg").click()  # its badge opens the view
    hub = page.locator(".rx-container", has_text="rg-hpc-hub")
    await hub.wait_for(timeout=5_000)
    await page.wait_for_timeout(500)
    a, b = await vm.bounding_box(), await hub.bounding_box()
    await page.mouse.move(a["x"] + 20, a["y"] + a["height"] / 2)
    await page.mouse.down()
    await page.mouse.move(b["x"] + b["width"] / 3, b["y"] + b["height"] / 2, steps=8)
    await page.mouse.up()
    await page.wait_for_timeout(300)
    await page.locator(".rx-grants__btn").click()
    await page.get_by_role("menuitemradio", name="Network").click()
    await vm.locator(".rx-rg", has_text="rg-hpc-hub").wait_for(timeout=5_000)
    await page.locator("[aria-label^='Undo']").click()
    await vm.locator(".rx-rg").wait_for(state="detached", timeout=5_000)


async def behind_hub(page) -> None:
    """A new hub lands in view with its firewall drawn, one button routes to it, and the request lists firewall rules."""
    await open_template(page, "Web tier")
    unsaved = page.get_by_role("button", name="Don't Save")
    if await unsaved.count():
        await unsaved.first.click()
    await S.behind_hub(page)
    hub, canvas = await page.locator(".rx-node.is-existing").bounding_box(), await page.locator(".react-flow").bounding_box()
    assert canvas["y"] <= hub["y"] and hub["y"] + hub["height"] <= canvas["y"] + canvas["height"], "the new hub is out of view"
    assert await page.locator(".rx-node__fw", has_text="10.0.1.4").count(), "the hub's firewall isn't drawn"
    await page.get_by_role("button", name="Copy request for the hub's owner").click()
    await page.locator(".rx-hubside pre", has_text="azure.archive.ubuntu.com").wait_for(state="attached", timeout=5_000)


async def deploy_anyway(page) -> None:
    """Remote Desktop open to the internet stops Plan with a question. The way back opens Review; going on runs. """
    unsaved = page.get_by_role("button", name="Don't Save")
    await page.get_by_role("button", name="File").click()
    async with page.expect_file_chooser() as chooser:
        await page.get_by_role("menuitem", name="Open…").click()
        await page.wait_for_timeout(500)
        if await unsaved.count():
            await unsaved.first.click()
    await (await chooser.value).set_files(ROOT / "examples" / "training" / "lesson-04-exercise.rbx")
    await page.locator(".rx-crumbs b", has_text="lesson-04-exercise").wait_for(timeout=5_000)
    await page.locator(".rx-review-badge.err").wait_for(timeout=10_000)
    plan, ask = page.locator(".rx-btn.plan"), page.get_by_role("alertdialog")
    await plan.click()
    await ask.get_by_text("accepts Remote Desktop (port 3389) from the internet").wait_for(timeout=5_000)
    if os.environ.get("SMOKE_SHOTS"):
        await page.wait_for_timeout(500)
        await page.screenshot(path=Path(os.environ["SMOKE_SHOTS"]) / "deploy-anyway.png")
    await ask.get_by_role("button", name="Show me the fix").click()
    await page.locator(".rx-review").wait_for(timeout=5_000)
    await plan.click()
    await ask.get_by_role("button", name="Plan anyway").click()
    await page.get_by_text("Choose the subscription this diagram deploys to.").wait_for(timeout=5_000)
    await page.keyboard.press("Escape")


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
        ctx = await browser.new_context(viewport=S.SIZE, permissions=["clipboard-read", "clipboard-write"])
        # No system file dialog: Rubix asks for a name instead, and keeps the file in the browser.
        await ctx.add_init_script("delete window.showSaveFilePicker; delete window.showOpenFilePicker;")
        page = await ctx.new_page()
        page.on("dialog", lambda d: asyncio.ensure_future(d.accept(d.default_value or "smoke")))
        watch(page)
        await page.goto(base)
        await page.wait_for_selector("[aria-label='Start a diagram']")
        for t in TEMPLATES:
            await step(f"open template: {t}", open_template(page, t))
            await step("  headers fit their boxes", headers_fit(page))
        await step("Top bar on one line", top_bar(page))
        await step("Review panel", page.locator(".rx-review-badge").click())
        await step("Assistant: Review the open diagram", assistant(page))
        await step("Assistant: build from a statement", assistant_build(page))
        await step("Side panel tabs", panel_tabs(page))
        await step("Design doc", design_doc(page))
        await step("Chat history", chat_history(page))
        await step("Costs page", costs_page(page))
        await step("Keyboard only", keyboard(page))
        await step("The box being edited stays in view", stays_in_view(page))
        await step("Resource groups", resource_groups(page))
        await step("Joining a hub", behind_hub(page))
        await step("Plan anyway", deploy_anyway(page))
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
