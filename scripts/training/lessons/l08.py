"""Lesson 8: your team's own rules (a finished rule, added and read)."""
NUMBER = "08"
SLUG = "your-own-rules"
TITLE = "Your team's own rules"
START = "examples/training/lesson-08-exercise.rbx"
RULE = "examples/first-rule/5-cidr-within.yaml"
RECAP = ["A rule is a small text file", "Add it once, and it's always checked", "Start with a warning"]


async def intro(d):
    await d.opening(TITLE)


async def green(d):
    await d.until(0.7)
    await d.point(d.shield, s=0.8)
    await d.ring(d.shield)
    await d.until(1)
    await d.ring(None)


async def add(d):
    await d.until(0.25)
    await d.click(d.page.locator("nav[aria-label=Main] [aria-label=Settings]"), s=0.7)
    await d.click(d.page.get_by_role("tab", name="Rule packs"), s=0.6)
    button = d.button("Add pack…")
    await d.until(0.7)
    await d.point(button, s=0.5)
    async with d.page.expect_file_chooser() as chooser:
        await button.click()
    await (await chooser.value).set_files(d.root / RULE)
    await d.page.locator(".rx-settings").get_by_text("My first pack").wait_for(timeout=5_000)
    await d.until(1)
    await d.pause(0.6)
    await d.page.keyboard.press("Escape")


async def red(d):
    await d.click(d.shield, s=0.7)
    card = d.review_card("nsg-partner accepts SSH")
    await card.wait_for(timeout=5_000)
    await d.until(0.3)
    await d.ring(card)
    await d.until(1)
    await d.ring(None)


async def look(d):
    text = (d.root / RULE).read_text()
    await d.window("5-cidr-within.yaml", text)
    await d.until(1)


async def when(d):
    await d.ring(d.page.locator("#demo-window .when"))
    await d.until(1)
    await d.ring(None)
    await d.window(None)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Every company has standards of its own, and Rubix can't know them all. "
              "In this lesson, you teach it one.", intro, None),
    ("green", "Here's the standard. People may only sign in to servers from the company network. "
              "And here are three servers. The shield is green, because as far as Rubix knows, all is well.", green, None),
    ("add", "Someone on your team has written the rule down, in a file. Open Settings, then Rule packs. "
            "Click Add pack, and choose the file.", add, None),
    ("red", "Now the shield is red. One of these servers lets a supplier sign in from outside. "
            "No built-in rule could know that's not allowed here. Yours does.", red, None),
    ("look", "And this is the file. Most of it is labels. A title, how serious it is, and some advice for whoever breaks it.",
     look, None),
    ("when", "The rule itself is this part, after the word when. It describes the problem. If it's true, you get a finding.",
     when, None),
    ("recap", "So, write a rule once, and every design is checked from then on. When a rule is new, make it a warning, "
              "so people can get used to it. To write one from nothing, follow the page called Your first rule.", recap, None),
]
