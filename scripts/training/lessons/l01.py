"""Lesson 1: meet Rubix (the start screen, the canvas, the side panel and the dock)."""
import re

NUMBER = "01"
SLUG = "meet-rubix"
TITLE = "Meet Rubix"
RECAP = ["Draw on the canvas", "Settings open on the side", "The top bar checks and deploys", "The dock shows it happening"]


async def intro(d):
    await d.opening(TITLE)


async def start(d):
    row = d.page.locator(".rx-start__row", has_text="HPC cluster (Slurm)").first
    await d.until(0.3)
    await d.click(row, s=0.9)
    await d.until(1)


async def use(d):
    await d.click(d.page.locator(".rx-start__use"), s=0.8)
    await d.page.locator(".react-flow__node").first.wait_for()
    await d.fit()
    await d.until(1)


async def canvas(d):
    await d.glide(720, 420)
    await d.until(0.2)
    for dy in (90, 90, -90, -90):
        await d.page.mouse.wheel(0, dy)
        await d.pause(0.35)
    await d.click(d.page.locator(".react-flow__controls-zoomin"), s=0.7)
    await d.pause(0.5)
    await d.click(d.page.locator(".react-flow__controls-fitview"), s=0.3)
    await d.until(1)


async def nesting(d):
    await d.until(0.35)
    await d.ring(d.node("vm-login"))
    await d.until(0.62)
    boxes = d.page.locator(".rx-container")
    await d.ring(boxes.last)
    await d.until(0.82)
    await d.ring(boxes.first)
    await d.until(1)
    await d.ring(None)


async def panel(d):
    await d.click(d.node("vm-login"), s=0.9, double=True)
    await d.until(0.45)
    await d.ring(d.panel)
    await d.until(1)
    await d.ring(None)


async def review(d):
    await d.ring(d.shield)
    await d.until(0.45)
    await d.click(d.shield, s=0.8)
    await d.ring(None)
    await d.until(1)


async def cost(d):
    await d.ring(d.cost)
    await d.until(0.5)
    await d.click(d.cost, s=0.7)
    await d.ring(None)
    await d.until(1)
    await d.page.keyboard.press("Escape")


async def target(d):
    await d.until(0.2)
    await d.demo_target()
    await d.until(1)


async def plan(d):
    await d.click(d.button("Plan"), s=0.7)
    await d.until(0.35)
    await d.ring(d.dock)
    await d.dock.get_by_text("Finished").wait_for(timeout=20_000)
    await d.until(1)
    await d.ring(None)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Rubix is where you draw your cloud, check it, and deploy it. This lesson shows you around, "
              "so you know where everything is.", intro, None),
    ("start", "When you open it, you choose where to start. Click a template, and you see it as a small model. "
              "This one is a computing cluster, with everything it needs around it.", start, None),
    ("use", "Click Use this template, and it opens on the canvas.", use, None),
    ("canvas", "The canvas is where you draw. Scroll to move around, and pinch to zoom. "
               "If you get lost, this button brings everything back into view.", canvas, None),
    ("nesting", "Boxes sit inside other boxes, the way they do in Azure. The machines are in a subnet, "
                "and the subnet is in a network.", nesting, None),
    ("panel", "Double-click a box, and its settings open on the side. This is the login server. "
              "You can see its name, its size, and how people sign in.", panel, None),
    ("review", "The shield at the top shows what Rubix thinks of your design. Click it, and Review opens beside the settings.",
     review, None),
    ("cost", "Next to it is what the design costs each month. Click it, and you see what makes up the total.", cost, "prices"),
    ("target", "Before you deploy, you choose where it goes. In demo mode there's a pretend subscription, "
               "so you can practise without paying for anything.", target, None),
    ("plan", "Now click Plan, and the dock opens at the bottom. It shows each step as it happens, "
             "and everything that would be created. Nothing has been. It's only a plan.", plan, None),
    ("recap", "So, draw on the canvas, change settings on the side, and use the top bar to check and deploy. "
              "To practise, stay in this template, and find out which security group protects the login server.", recap, None),
]
