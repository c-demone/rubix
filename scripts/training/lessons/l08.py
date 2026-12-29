"""Lesson 8: your team's own rules (write one, test it, add it, see it work)."""
import subprocess
import tempfile
from pathlib import Path

NUMBER = "08"
SLUG = "your-own-rules"
TITLE = "Your team's own rules"
START = "examples/training/lesson-08-exercise.rbx"
RULE = "examples/training/ssh-from-office.yaml"
NAME = "ssh-from-office.yaml"
RECAP = ["A rule is a small text file", "Test it, then add it", "Start with a warning"]


async def intro(d):
    await d.opening(TITLE)


async def green(d):
    await d.until(0.7)
    await d.point(d.shield, s=0.8)
    await d.ring(d.shield)
    await d.until(1)
    await d.ring(None)


async def part(d, start, end, seconds):
    """Types the rule file from the line that starts one way up to the line that starts another."""
    rows = (d.root / RULE).read_text().splitlines(keepends=True)
    at = lambda s: next(i for i, r in enumerate(rows) if r.strip().startswith(s)) if s else len(rows)  # noqa: E731
    await d.write("".join(rows[at(start):at(end)]), seconds)


async def new_file(d):
    await d.until(0.25)
    await d.editor(f"rubix-rules / {NAME}", tall=450)
    await d.until(1)


async def labels(d):
    await part(d, "name:", "when:", d.length * 0.8)
    await d.until(1)


async def when(d):
    await part(d, "when:", "message:", d.length * 0.4)
    await d.until(0.5)
    await d.ring(await d.lines(11, 13))
    await d.until(1)
    await d.ring(None)


async def message(d):
    await part(d, "message:", None, d.length * 0.8)
    await d.until(1)


async def function(d):
    await d.ring(await d.words('cidr_within(r.cidr, "10.0.0.0/8")'))
    await d.until(1)
    await d.ring(None)


async def test(d):
    said = subprocess.run([d.root / "bin/rubixd", "rules", "check", RULE, START], cwd=d.root, capture_output=True, text=True).stdout
    assert "1 rule loads" in said and "nsg-partner" in said and said.count("\n") == 2, said
    await d.close_windows()
    await d.terminal("Terminal: rubix-rules", tall=180)
    await d.until(0.45)
    await d.run(f"rubixd rules check {NAME} three-servers.rbx", said.replace(START, "three-servers.rbx"), 2.2)
    await d.until(1)


async def result(d):
    row = d.page.locator(".tw.term pre div").nth(2)
    await d.ring(row)
    await d.until(1)
    await d.ring(None)
    await d.close_windows()


async def add(d):
    await d.until(0.12)
    await d.click(d.page.locator("nav[aria-label=Main] [aria-label=Settings]"), s=0.7)
    await d.click(d.page.get_by_role("tab", name="Rule packs"), s=0.6)
    await d.until(0.42)
    button = d.button("Add pack…")
    await d.point(button, s=0.5)
    await d.pick(button, d.root / RULE, ["three-servers.rbx", "standards.pdf"], look=2.6)
    await d.page.locator(".rx-settings").get_by_text("Our rules 1.0").wait_for(timeout=5_000)
    await d.until(1)


async def mistake(d):
    bad = Path(tempfile.mkdtemp()) / NAME
    bad.write_text((d.root / RULE).read_text().replace("cidr_within", "cidr_witin"))
    await d.until(0.1)
    button = d.button("Add pack…")
    await d.point(button, s=0.4)
    await d.pick(button, bad, ["three-servers.rbx", "standards.pdf"], name="ssh-with-a-typo.yaml")
    said = d.page.locator(".rx-settings .rx-warn")
    await said.wait_for(timeout=5_000)
    await d.ring(said)
    await d.until(1)
    await d.ring(None)


async def copy(d):
    await d.point(d.page.locator(".rx-settings").get_by_text("Our rules 1.0"), s=0.6)
    await d.until(1)
    await d.page.keyboard.press("Escape")


async def red(d):
    await d.click(d.shield, s=0.7)
    card = d.review_card("nsg-partner lets people")
    await card.wait_for(timeout=5_000)
    await d.until(0.3)
    await d.ring(card)
    await d.until(1)
    await d.ring(None)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Every company has standards of its own, and Rubix can't know them all. "
              "In this lesson, you write one down as a rule, test it, and add it.", intro, None),
    ("green", "Here's the standard. People may only sign in to servers from the company network. "
              "And here are three servers. The shield is green, because as far as Rubix knows, all is well.", green, None),
    ("file", "A rule is a small text file. Open any text editor, and save a new file with a name that ends in dot yaml. "
             "Keep it wherever you like. A folder your team shares is a good place.", new_file, None),
    ("labels", "First, the labels. A name, how serious it is, and which boxes to look at. Here, that's network security groups.",
     labels, None),
    ("when", "Then the rule itself, after the word when. It describes the problem. Is there a way in, on port 22, "
             "from an address that isn't inside the company's range? If so, you get a finding.", when, None),
    ("message", "Last, what to tell people, and what to do about it.", message, None),
    ("function", "This part is a function. It works out whether one range of addresses is inside another. "
                 "Rubix comes with about twenty of them, and the docs list them all. In the next lesson, you add your own.",
     function, None),
    ("test", "Before you share a rule, test it. Rubix comes with a command for that, called rubixd. "
             "Give it your rule, and a diagram to check.", test, None),
    ("result", "The rule loads, and it finds the one server it should. It leaves the other two alone.", result, None),
    ("add", "Now add it to the app. Open Settings, then Rule packs, and click Add pack. Your computer asks for a file, "
            "so go to your folder, and pick your rule. Other kinds of file are greyed out.", add, None),
    ("mistake", "Rubix reads the file before it takes it. This one has a typo. Rubix says where, and doesn't add it.", mistake, None),
    ("copy", "When a rule is fine, Rubix keeps its own copy. So if you change your file later, add it again.", copy, None),
    ("red", "Close Settings, and the shield is red. One server lets a supplier sign in from outside. "
            "No built-in rule could know that's not allowed here. Yours does.", red, None),
    ("recap", "So, write a rule once, test it, and every design is checked from then on. When a rule is new, make it a warning, "
              "so people can get used to it.", recap, None),
]
