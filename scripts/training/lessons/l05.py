"""Lesson 5: plan, deploy, destroy (in demo mode)."""

NUMBER = "05"
SLUG = "plan-deploy-destroy"
TITLE = "Plan, deploy, destroy"
START = "Web tier"
RECAP = ["Read the plan first", "Deploy, and watch it happen", "Destroy asks for the name"]


async def intro(d):
    await d.opening(TITLE)


async def target(d):
    await d.until(0.3)
    await d.demo_target()
    await d.until(1)


async def plan(d):
    await d.click(d.button("Plan"), s=0.7)
    await d.dock.get_by_text("23 to create").first.wait_for(timeout=20_000)
    await d.until(1)


async def read_it(d):
    total = d.dock.get_by_text("23 to create").first
    await d.point(total, s=0.7)
    await d.ring(total)
    await d.until(1)
    await d.ring(None)


async def diff(d):
    await d.click(d.dock.get_by_text("Plan diff"), s=0.7)
    await d.until(1)


async def deploy(d):
    await d.until(0.1)
    await d.click(d.page.locator(".rx-btn.apply").first, s=0.8)
    await d.until(1)


async def lights(d):
    await d.fit()
    await d.until(1)
    await d.deployed()


async def done(d):
    await d.fit()
    await d.until(1)


async def destroy(d):
    await d.click(d.button("Destroy"), s=0.8)
    box = d.page.get_by_text("To confirm, type the diagram's name")
    await box.wait_for(timeout=20_000)
    await d.until(0.62)
    await d.point(box, s=0.7)
    await d.until(1)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "A drawing is only useful if it becomes the real thing. In this lesson, you plan a small web app, "
              "deploy it, and clean up after yourself.", intro, None),
    ("target", "First, choose where it goes. We're in demo mode, so this is a pretend subscription. "
               "Everything you see works the same way with a real one.", target, None),
    ("plan", "Click Plan. Rubix checks the design, checks that you're signed in, and works out what has to change.", plan, None),
    ("read-it", "This is the line to read. Twenty-three things to create. Nothing to change, and nothing to destroy. "
                "If a plan says destroy, and you didn't expect it, stop there.", read_it, None),
    ("diff", "The details are in the next tab, one line for each thing. A plan never changes anything, "
             "so run it as often as you like.", diff, None),
    ("deploy", "Happy with it? Click Deploy.", deploy, None),
    ("lights", "Each box lights up as it's created. In demo mode it takes about half a minute. In Azure, it's usually a few minutes.",
     lights, None),
    ("done", "And that's it. Your web app is running, just the way you drew it.", done, None),
    ("destroy", "When you don't need it any more, click Destroy. Rubix lists everything that would go, with your data at the top. "
                "And nothing happens until you type the diagram's name.", destroy, None),
    ("recap", "So, read the plan, deploy it, and clean up when you're done. When you want to try it for real, "
              "start with the network starter template. Nothing in it is charged by the hour.", recap, None),
]
