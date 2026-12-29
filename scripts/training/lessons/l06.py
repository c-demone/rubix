"""Lesson 6: ask the Assistant (the demo assistant: no key, no cost)."""

NUMBER = "06"
SLUG = "ask-the-assistant"
TITLE = "Ask the Assistant"
START = "blank"
RECAP = ["Say what you need", "Rubix checks the draft", "You accept it, or you don't"]


async def intro(d):
    await d.opening(TITLE)


async def open_it(d):
    spark = d.page.locator("nav[aria-label=Main] [aria-label=Assistant]")
    await d.until(0.35)
    await d.click(spark, s=0.8)
    await d.until(1)


async def ask(d):
    await d.click(d.page.get_by_label("Message"), s=0.5)
    await d.page.keyboard.type("Build a small web app for my shop behind a load balancer.", delay=45)
    await d.until(0.9)
    await d.page.keyboard.press("Enter")


async def sent_back(d):
    first = d.page.get_by_text("sent it back").first
    await first.wait_for(timeout=30_000)
    await d.page.get_by_text("checks are clean").wait_for(timeout=30_000)
    await d.point(first, s=0.7)
    await d.until(1)


async def proposal(d):
    await d.ring(d.page.locator(".rx-proposal"))
    await d.until(1)
    await d.ring(None)


async def accept(d):
    await d.click(d.button("Accept"), s=0.7)
    await d.page.get_by_label("Close Assistant").click()
    await d.fit()
    await d.until(1)


async def check(d):
    await d.glide_to(d.node("vm-shop-web-1"))
    await d.node("vm-shop-web-1").click(button="right")
    await d.until(0.35)
    await d.click(d.page.get_by_role("menuitem", name="Check connectivity…"), s=0.5)
    for label, value in (("From", "The internet"), ("To", "vm-shop-web-1")):
        await d.page.get_by_label(label, exact=True).select_option(label=value)
    await d.type(d.page.get_by_label("Port", exact=True), "22")
    await d.click(d.button("Check"), s=0.4)
    await d.until(1)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Sometimes it's quicker to say what you want. In this lesson, the Assistant draws a design for you, "
              "and you decide if it's any good.", intro, None),
    ("open", "We start with an empty diagram. The sparkle on the left opens the Assistant.", open_it, None),
    ("ask", "Tell it what you need, in your own words. A small web app for a shop, behind a load balancer.", ask, None),
    ("sent-back", "Before you see anything, Rubix checks the draft. This one had four mistakes, "
                  "so Rubix sent it back, and the Assistant fixed them.", sent_back, None),
    ("proposal", "What you get is a proposal. The card lists what it would add, and what Review thinks of it. "
                 "Nothing on your diagram has changed.", proposal, None),
    ("accept", "If you like it, click Accept. It's one change, so one undo takes it all away again.", accept, None),
    ("check", "Still, treat it like a colleague's work, and check it. Can the internet sign in to a server? "
              "No. That's what we wanted.", check, None),
    ("recap", "So, say what you need, let Rubix check it, and make up your own mind. This was the demo assistant, "
              "which has a few designs ready. Connect your own model in Settings, and you can ask for anything.", recap, None),
]
