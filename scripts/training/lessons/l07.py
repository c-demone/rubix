"""Lesson 7: look after production (protection, versions, and going back)."""
import re

NUMBER = "07"
SLUG = "look-after-production"
TITLE = "Look after production"
START = "Web tier"
RECAP = ["Mark it as production", "Every deploy is a version", "You can always go back"]


async def intro(d):
    await d.opening(TITLE)


async def prepare(d):
    """Before the film: a subscription is chosen."""
    await d.demo_target()


async def mark(d):
    await d.until(0.3)
    await d.click(d.page.locator(".rx-env__chip"), s=0.8)
    await d.until(0.6)
    await d.click(d.page.locator("[role=menu]").get_by_text("Production", exact=True), s=0.6)
    await d.until(1)


async def off(d):
    await d.ring(d.button("Destroy"))
    await d.until(1)
    await d.ring(None)


async def state(d):
    await d.click(d.shield, s=0.7)
    card = d.review_card("keeps its state only on this computer")
    await d.until(0.35)
    await d.ring(card)
    await d.until(1)
    await d.ring(None)
    await d.page.get_by_label("Close Review").click()


async def first(d):
    await d.click(d.page.locator(".rx-btn.apply").first, s=0.7)
    await d.until(1)
    await d.deployed()


async def change(d):
    await d.page.keyboard.press("Control+k")
    await d.add("Storage account")
    await d.page.locator("[aria-label='Close toolbox']").click()
    await d.until(0.62)
    await d.click(d.page.locator(".rx-btn.apply").first, s=0.7)
    await d.until(1)
    await d.pause(1)
    await d.deployed()


async def versions(d):
    await d.click(d.dock.get_by_text("Versions", exact=True), s=0.7)
    await d.dock.get_by_role("button", name="Roll back to this").first.wait_for(timeout=10_000)
    close = d.page.get_by_label("Close Inspector")
    if await close.count():
        await close.click()
    await d.fit()
    await d.until(1)


async def back(d):
    await d.until(0.12)
    await d.click(d.dock.get_by_role("button", name="Roll back to this").first, s=0.7)
    await d.pause(0.8)
    ok = d.page.locator("[aria-modal]").get_by_role("button", name=re.compile("Roll back"))
    if await ok.count():
        await d.click(ok.first, s=0.5)
    await d.until(1)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Once people depend on something, you want to be more careful with it. "
              "In this lesson, you mark a design as production, and learn how to go back when a change goes wrong.", intro, None),
    ("mark", "Here's our web app. Beside its name, it says Development. Click that, and choose Production.", mark, None),
    ("off", "The label turns red, so you always know where you are. And Destroy is switched off.", off, None),
    ("state", "Review has something new to say, too. Rubix keeps a record of what it created, "
              "and right now that's only on this computer. For a real system, keep it in Azure.", state, None),
    ("first", "Now deploy it. That's version one.", first, None),
    ("change", "Later, someone adds another storage account, and deploys again. That's version two.", change, None),
    ("versions", "They're both here, under Versions. Each one remembers the design it was made from.", versions, None),
    ("back", "Say the change was a mistake. Click Roll back, on version one. The drawing goes back to how it was. "
             "Then you deploy, to make it real.", back, None),
    ("recap", "So, mark it as production, and remember that every deploy is a version you can return to. "
              "And on a real system, if a change would delete something, Rubix stops, and asks you to agree to it first.", recap, None),
]
