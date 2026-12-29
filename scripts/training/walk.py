#!/usr/bin/env python3
"""Does every written lesson in the real app, and takes its picture.

    python3 scripts/training/walk.py          # every one
    python3 scripts/training/walk.py 3 7      # some of them

The lessons are in docs/learn. If the app changes and a step no longer works, this
fails at that step: fix the lesson with it. Pictures go to docs/assets/learn (used
where a lesson has no film, and as the film's first frame).
Needs what `make screenshots` needs. Runs in demo mode, and creates nothing.
"""
import asyncio
import io
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

from PIL import Image

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE.parent / "demo-videos"), str(HERE.parent / "smoke")]
import record as R  # noqa: E402
from smoke import open_template  # noqa: E402
from playwright.async_api import async_playwright, expect  # noqa: E402

OUT = R.ROOT / "docs" / "assets" / "learn"
VIEW = {"width": 1440, "height": 810}


class App:
    def __init__(self, page):
        self.page = page
        self.shield = page.locator(".rx-review-badge")
        self.dock = page.locator(".rx-dock")
        self.panel = page.locator(".rx-right")

    def box(self, name):
        return self.page.locator(".rx-node", has_text=name).first

    def button(self, name):
        return self.page.get_by_role("button", name=name, exact=True)

    async def shield_is(self, state):
        await expect(self.shield).to_have_class(re.compile(rf"\b{state}\b"), timeout=5_000)

    async def add(self, name):
        if not await self.page.locator(".rx-toolbox").count():
            await self.page.keyboard.press("Control+k")
        await self.page.locator(".rx-toolbox").get_by_role("button", name=re.compile(f"^{name}")).first.click()
        await self.page.wait_for_timeout(500)

    async def demo_target(self):
        await self.page.get_by_text("Choose where this deploys").click()
        await self.button("Save").click()
        await expect(self.page.locator(".rx-target__label")).to_have_text("Demo subscription")

    async def deploy(self, times=1):
        await self.page.locator(".rx-btn.apply").first.click()
        await self.dock.get_by_text("Finished").wait_for(state="detached", timeout=10_000) if times > 1 else None
        await self.dock.get_by_text("Finished").wait_for(timeout=90_000)

    async def add_rule(self, name, port, source, action="Allow", priority=None):
        await self.button("+ Add rule").first.click()
        rule = self.page.locator(".rx-rules").first.locator(".rx-rules__rule").last
        await rule.get_by_label("Rule name").fill(name)
        await rule.get_by_label("Ports").fill(port)
        await rule.get_by_label("From").fill(source)
        await rule.locator("select").first.select_option(label=action)
        if priority:
            await rule.get_by_label("Priority").fill(priority)
        await self.page.keyboard.press("Tab")

    async def fit(self):
        await self.page.locator(".react-flow__controls-fitview").click()

    async def open_file(self, path):
        async with self.page.expect_file_chooser() as chooser:
            await self.button("Open…").click()
        await (await chooser.value).set_files(R.ROOT / path)
        await self.page.locator(".react-flow__node").first.wait_for(timeout=10_000)


async def meet_rubix(a):
    await open_template(a.page, "HPC cluster (Slurm)")
    await a.shield.click()
    await expect(a.panel).to_contain_text("Review")
    await a.page.locator(".rx-cost-btn").click()
    await a.page.locator(".rx-costpanel").wait_for()
    await a.page.keyboard.press("Escape")
    await a.demo_target()
    await a.button("Plan").click()
    await a.dock.get_by_text("Finished").wait_for(timeout=20_000)
    await a.dock.get_by_label(re.compile("Close|Dismiss")).or_(a.dock.get_by_role("button", name="✕")).first.click()
    await a.box("vm-login").dblclick()
    await expect(a.panel).to_contain_text("vm-login")
    await a.fit()


async def first_network(a):
    await a.button("Blank diagram").click()
    for what in ("Virtual network", "Subnet", "Virtual machine", "Storage account"):
        await a.add(what)
    await a.page.keyboard.press("Control+k")
    await a.fit()
    await a.page.wait_for_timeout(800)
    vm, st = await a.box("vm-1").bounding_box(), await a.box("st1").bounding_box()
    await a.page.mouse.move(vm["x"] + vm["width"] - 1, vm["y"] + vm["height"] / 2)
    await a.page.wait_for_timeout(200)
    await a.page.mouse.down()
    await a.page.mouse.move(st["x"] + st["width"] / 2, st["y"] + st["height"] / 2, steps=15)
    await a.page.mouse.up()
    await expect(a.page.locator(".react-flow__edge")).to_have_count(1)
    await a.shield_is("warn")
    await a.box("vm-1").dblclick()
    await a.panel.get_by_label(re.compile("^Name")).first.fill("vm-web")
    await a.page.keyboard.press("Tab")
    await a.box("vm-web").wait_for()
    # Your turn: a security group for the subnet.
    await a.page.locator(".rx-container__name", has_text="snet-1").dblclick()
    await a.panel.locator("select", has=a.page.locator("option", has_text="New network security group")).select_option(label="New network security group")
    await a.shield.click()
    await expect(a.panel).not_to_contain_text("snet-1 has no NSG")
    await a.panel.locator("li, article, .rx-finding").filter(has_text="no managed identity").get_by_role("button", name="Fix", exact=True).first.click()
    await expect(a.panel).not_to_contain_text("no managed identity")
    await expect(a.page.locator(".rx-container", has_text="nsg-1").first).to_be_visible()


async def who_can_reach_what(a):
    p = a.page
    await open_template(p, "Web tier")
    await a.box("vm-web-1").click(button="right")
    await p.get_by_role("menuitem", name="Check connectivity…").click()

    async def ask(source, to, port, answer):
        await p.get_by_label("From", exact=True).select_option(label=source)
        await p.get_by_label("To", exact=True).select_option(label=to)
        await p.get_by_label("Port", exact=True).fill(port)
        await a.button("Check").click()
        await p.get_by_text(answer).first.wait_for(timeout=5_000)

    await ask("The internet", "lb-web", "80", "Gets through")
    await a.fit()
    await p.wait_for_timeout(900)
    await picture(a, 3)
    await ask("The internet", "vm-web-1", "22", "lb-web only forwards tcp/80")
    await ask("vm-web-1", "vm-web-2", "22", "AllowVnetInBound")
    await p.get_by_text("nsg-app").first.click()
    await a.add_rule("no-ssh", "22", "0.0.0.0/0", "Deny")
    await p.get_by_text("rule no-ssh").first.wait_for(timeout=5_000)
    # Your turn, as the answer has it.
    await p.locator(".rx-rules").first.locator(".rx-rules__rule").last.get_by_label("Priority").fill("200")
    await a.add_rule("ssh-inside", "22", "10.30.0.0/16", priority="190")
    await p.get_by_text("rule ssh-inside").first.wait_for(timeout=5_000)


async def catch_problems(a):
    p = a.page
    await a.open_file("examples/training/lesson-04-exercise.rbx")  # Your turn, first: three fixes, then green
    await a.shield_is("error|err")
    await a.shield.click()
    for _ in range(3):
        await a.panel.get_by_role("button", name="Fix", exact=True).first.click()
        await p.wait_for_timeout(700)
    await a.shield_is("ok")
    await open_template(p, "Web tier")
    await a.shield_is("ok")
    await a.box("vm-web-1").dblclick()
    await p.get_by_text("Public IP address", exact=True).click()
    await a.shield_is("warn")
    await p.get_by_text("nsg-app").first.click()
    await a.add_rule("ssh", "22", "0.0.0.0/0")
    await a.shield_is("error|err")
    await a.shield.click()
    await a.fit()
    await p.wait_for_timeout(900)
    await picture(a, 4)
    for text in ("accepts SSH", "public IP address"):
        await a.panel.locator(".rx-finding, li, article").filter(has_text=text).get_by_role("button", name="Fix", exact=True).first.click()
        await p.wait_for_timeout(700)
    await a.shield_is("ok")
    await p.locator(".rx-cost-btn").click()
    await p.locator(".rx-costpanel").get_by_role("button", name="Set budget").wait_for()


async def plan_deploy_destroy(a):
    await open_template(a.page, "Web tier")
    await a.demo_target()
    await a.button("Plan").click()
    await a.dock.get_by_text("23 to create").first.wait_for(timeout=20_000)
    await a.fit()
    await a.page.wait_for_timeout(900)
    await picture(a, 5)
    await a.dock.get_by_text("Plan diff").click()
    await a.deploy(2)
    await a.button("Destroy").click()
    await a.page.get_by_text("To confirm, type the diagram's name").wait_for(timeout=20_000)


async def ask_the_assistant(a):
    p = a.page
    await a.button("Blank diagram").click()
    await p.locator("nav[aria-label=Main] [aria-label=Assistant]").click()
    await p.get_by_label("Message").fill("Build a small web app for my shop behind a load balancer.")
    await p.keyboard.press("Enter")
    await p.get_by_text("sent it back").first.wait_for(timeout=30_000)
    await p.get_by_text("checks are clean").wait_for(timeout=30_000)
    await p.wait_for_timeout(800)
    await picture(a, 6)
    await a.button("Accept").click()
    await a.box("vm-shop-web-1").click(button="right")
    await p.get_by_role("menuitem", name="Check connectivity…").wait_for()


async def look_after_production(a):
    p = a.page
    await open_template(p, "Web tier")
    await a.demo_target()
    await p.locator(".rx-env__chip").click()
    await p.locator("[role=menu]").get_by_text("Production", exact=True).click()
    await expect(a.button("Destroy")).to_be_disabled()
    await a.shield.click()
    await expect(a.panel).to_contain_text("keeps its state only on this computer")
    await p.get_by_label("Close Review").click()
    await a.deploy()
    await a.add("Storage account")
    await p.keyboard.press("Control+k")
    await a.deploy(2)
    await a.dock.get_by_text("Versions", exact=True).click()
    await a.dock.get_by_role("button", name="Roll back to this").first.wait_for(timeout=10_000)
    await p.get_by_label("Close Inspector").click()
    await a.fit()
    await p.wait_for_timeout(900)
    await picture(a, 7)
    await a.dock.get_by_role("button", name="Roll back to this").first.click()
    await p.wait_for_timeout(800)
    ok = p.locator("[aria-modal]").get_by_role("button", name=re.compile("Roll back"))
    if await ok.count():
        await ok.first.click()
    await expect(p.locator(".rx-node", has_text=re.compile(r"^st\d|st1"))).to_have_count(0, timeout=5_000)


async def add_pack(a, path):
    async with a.page.expect_file_chooser() as chooser:
        await a.button("Add pack…").click()
    await (await chooser.value).set_files(path)


def rubixd(rule, diagram):
    return subprocess.run([R.ROOT / "bin" / "rubixd", "rules", "check", rule, diagram], cwd=R.ROOT, capture_output=True, text=True).stdout


async def your_own_rules(a):
    p, rule, diagram = a.page, "examples/training/ssh-from-office.yaml", "examples/training/lesson-08-exercise.rbx"
    on_the_page = re.search(r"```yaml.*?\n(.*?)```", (R.ROOT / "docs/learn/your-own-rules.md").read_text(), re.S)[1]
    assert "--8<--" in on_the_page and rule in on_the_page
    assert rubixd(rule, diagram).splitlines()[1:] == [f"{diagram}: error our.ssh-from-office: nsg-partner lets people sign in from outside the company"]
    await a.open_file(diagram)
    await a.shield_is("ok")
    await p.locator("nav[aria-label=Main] [aria-label=Settings]").click()
    await p.get_by_role("tab", name="Rule packs").click()
    await add_pack(a, R.ROOT / rule)
    await p.locator(".rx-settings").get_by_text("Our rules 1.0").wait_for(timeout=5_000)
    typo = Path(tempfile.mkdtemp()) / "typo.yaml"
    typo.write_text((R.ROOT / rule).read_text().replace("cidr_within", "cidr_witin"))
    await add_pack(a, typo)
    await p.locator(".rx-settings").get_by_text("did you mean 'cidr_within'").wait_for(timeout=5_000)
    await p.keyboard.press("Escape")
    await a.shield_is("error|err")
    await a.shield.click()
    await expect(a.panel).to_contain_text("nsg-partner lets people sign in", timeout=5_000)
    await a.fit()


async def your_own_function(a):
    """The Go side has its own tests (backend/rules/cidr_test.go); this is the rule that uses the function."""
    p, rule = a.page, "examples/first-rule/5-cidr-within.yaml"
    assert rubixd(rule, "examples/first-rule/test-cases.rbx").count(": error ") == 6
    await a.open_file("examples/training/lesson-08-exercise.rbx")
    await p.locator("nav[aria-label=Main] [aria-label=Settings]").click()
    await p.get_by_role("tab", name="Rule packs").click()
    await p.locator(".rx-pack").first.wait_for()  # the list has loaded
    old = a.button("Remove")  # the rule from lesson 8
    if await old.count():
        await old.click()
        await old.wait_for(state="hidden", timeout=5_000)
    await add_pack(a, R.ROOT / rule)
    await p.locator(".rx-settings").get_by_text("My first pack").wait_for(timeout=5_000)
    await p.keyboard.press("Escape")
    await a.shield.click()
    await expect(a.panel).to_contain_text("nsg-partner accepts SSH", timeout=5_000)
    await a.fit()


LESSONS = [meet_rubix, first_network, who_can_reach_what, catch_problems, plan_deploy_destroy, ask_the_assistant, look_after_production, your_own_rules, your_own_function]
OWN_PICTURE = {3, 4, 5, 6, 7}  # taken part-way, where the lesson is at its most telling


async def picture(a, n):
    await a.page.mouse.move(VIEW["width"] / 2, VIEW["height"] - 4)
    await a.page.wait_for_timeout(500)
    OUT.mkdir(parents=True, exist_ok=True)
    path = OUT / f"{n:02}.webp"
    Image.open(io.BytesIO(await a.page.screenshot())).convert("RGB").save(path, quality=86, method=6)


async def walk(only) -> bool:
    ok = True
    async with async_playwright() as p:
        browser = await p.chromium.launch(executable_path=os.environ.get("TRAINING_CHROME") or None)
        for n, lesson in enumerate(LESSONS, 1):
            if only and n not in only:
                continue
            ctx = await browser.new_context(viewport=VIEW, device_scale_factor=4 / 3)
            await ctx.add_init_script("delete window.showSaveFilePicker; delete window.showOpenFilePicker;")
            page = await ctx.new_page()
            await page.goto(R.BASE)
            await page.wait_for_selector("[aria-label='Start a diagram']")
            await page.wait_for_timeout(900)
            app = App(page)
            try:
                await lesson(app)
                await page.wait_for_timeout(700)
                if n not in OWN_PICTURE:
                    await picture(app, n)
                print(f"  ok      {n}. {lesson.__name__}")
            except Exception as e:  # say which lesson, and go on to the next
                ok = False
                import traceback
                at = [f for f in traceback.extract_tb(e.__traceback__) if f.filename == __file__][-1]
                print(f"  FAILED  {n}. {lesson.__name__}, line {at.lineno}: {at.line}\n          {str(e).splitlines()[0]}")
                await page.screenshot(path=f"/tmp/lesson-{n}.png")
            await ctx.close()
        await browser.close()
    return ok


def main() -> None:
    good = []
    R.serve(lambda: good.append(asyncio.run(walk({int(x) for x in sys.argv[1:]}))))
    sys.exit(0 if good and good[0] else 1)


if __name__ == "__main__":
    main()
