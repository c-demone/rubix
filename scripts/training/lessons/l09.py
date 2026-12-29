"""Lesson 9: a function of your own (how cidr_within was made, from the Go to a rule that uses it).

The code on screen is Rubix's own, read from the source, and the commands are run while filming.
"""
import re
import subprocess
import tempfile
from pathlib import Path

NUMBER = "09"
SLUG = "your-own-function"
TITLE = "A function of your own"
START = "examples/training/lesson-08-exercise.rbx"
RECAP = ["Write it in Go, and test it", "Tell Rubix its name", "Use it in any rule"]


def between(text, start, end):
    """From the line that holds one text up to the line that holds another, that one included."""
    rows = text.splitlines()
    a = next(i for i, r in enumerate(rows) if start in r)
    b = next(i for i, r in enumerate(rows) if i >= a and (r == end or (end.strip() != "}" and end in r)))
    return "\n".join(rows[a:b + 1])


def source(d, name):
    return (d.root / "backend/rules" / name).read_text().replace("\t", "    ")


def go(d, *args):
    done = subprocess.run(["go", *args], cwd=d.root / "backend", capture_output=True, text=True)
    assert done.returncode == 0, done.stdout + done.stderr
    return done.stdout


async def prepare(d):
    d.tmp = Path(tempfile.mkdtemp())
    d.tested = re.sub(r"\s+", "  ", go(d, "test", "./rules", "-run", "TestWithin", "-count=1")).strip()
    go(d, "build", "-o", str(d.tmp / "rubixd"), "./cmd/rubixd")
    d.checked = subprocess.run([d.tmp / "rubixd", "rules", "check", "5-cidr-within.yaml", "test-cases.rbx"],
                               cwd=d.root / "examples/first-rule", capture_output=True, text=True).stdout
    assert d.checked.count("error") == 6, d.checked


async def intro(d):
    await d.opening(TITLE)


async def why(d):
    await d.editor("a first try.yaml", 'when: >-\n  has(resource.properties.ingress) &&\n  resource.properties.ingress.exists(r,\n'
                   '    r.to_port == 22 && !r.cidr.startsWith("10."))\n\n# 10.20.0.0/16   starts with 10, and it is ours\n'
                   "# 10.0.0.0/7     starts with 10, and lets in every address that starts with 11 too", size=15)
    await d.until(0.3)
    await d.ring(await d.lines(4, 4))
    await d.until(0.6)
    await d.ring(await d.lines(7, 7))
    await d.until(1)
    await d.ring(None)


async def where(d):
    await d.close_windows()
    await d.terminal(tall=170)
    await d.until(0.55)
    await d.run("git clone https://github.com/c-demone/rubix", "", 1.8)
    await d.run("cd rubix/backend", "", 0.7)
    await d.until(1)


async def write_it(d):
    await d.close_windows()
    await d.editor("backend / rules / cidr.go", between(source(d, "cidr.go"), "func within(", "}"), lang="go", size=15)
    await d.until(0.55)
    n = d.text.count("\n") + 1
    await d.ring(await d.lines(n - 1, n - 1))
    await d.until(1)
    await d.ring(None)


async def test_it(d):
    rows = between(source(d, "cidr_test.go"), '{"10.20.0.0/16"', '{"0.0.0.0/0"').splitlines()
    await d.editor("backend / rules / cidr_test.go", "\n".join(re.sub(r"^ {8}", "", r) for r in rows), lang="go", size=15)
    await d.until(1)


async def run_it(d):
    await d.terminal(tall=140)
    await d.run("go test ./rules -run TestWithin", d.tested, 1.4)
    await d.until(1)


async def tell(d):
    await d.close_windows()
    await d.editor("backend / rules / cidr.go", between(source(d, "cidr.go"), "func cidrWithin()", "}"), lang="go", size=15)
    for part, (a, b) in ((0.28, (2, 2)), (0.5, (4, 4)), (0.72, (5, 5))):
        await d.until(part)
        await d.ring(await d.lines(a, b))
    await d.until(1)
    await d.ring(None)


async def listed(d):
    env = source(d, "env.go")
    text = between(env, "func newEnv(", "cidrWithin(),") + "\n        // the other functions\n    )\n}"
    await d.editor("backend / rules / env.go", text, lang="go", size=15)
    await d.until(0.3)
    row = next(i for i, r in enumerate(d.text.splitlines(), 1) if "cidrWithin()," in r)
    await d.ring(await d.lines(row, row))
    await d.until(1)
    await d.ring(None)


async def use(d):
    await d.close_windows()
    await d.terminal(tall=330)
    await d.run("go build -o ~/rubixd ./cmd/rubixd", "", 1.3)
    await d.run("cd ../examples/first-rule", "", 0.6)
    await d.run("~/rubixd rules check 5-cidr-within.yaml test-cases.rbx", d.checked, 1.8)
    await d.until(1)


async def app(d):
    await d.terminal(tall=140)
    await d.until(0.2)
    await d.run("cd ../.. && make app", "", 0.9)
    await d.until(1)


async def share(d):
    await d.until(1)
    await d.close_windows()


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Most rules only need the functions Rubix comes with. This lesson is for when they don't. "
              "It takes a little Go, and the source code of Rubix.", intro, None),
    ("why", "Here's how one of them came about. This rule checks that an address starts with ten. But an address range isn't text. "
            "This one starts with ten, and lets in twice as many addresses as it should. The rule would miss it.", why, None),
    ("where", "So we need a function. A rule file can't bring one along, and that keeps rule files safe to share. "
              "Functions live in Rubix itself. Get the source code, and go to the folder called backend.", where, None),
    ("write", "Start with an ordinary function in Go. Two ranges go in, and yes or no comes out. "
              "One range is inside another when it's at least as small, and starts inside it.", write_it, None),
    ("cases", "Then write its test, in a file next to it. A range that's inside, one that's too wide, one that's somewhere else.",
     test_it, None),
    ("run", "And run it. It's much easier to get right here than inside a rule.", run_it, None),
    ("tell", "Now introduce it to Rubix. This is the name that rules will use, here is what goes in, and this is what comes out.",
     tell, None),
    ("list", "And add it to the list of functions, in the file called env. That's all the code there is.", listed, None),
    ("use", "Build rubixd from your copy, and check a rule that uses the function. "
            "There are eleven security groups in this diagram, and it finds the six that are wrong.", use, None),
    ("app", "On a Mac, make app opens Rubix with your function in it.", app, None),
    ("share", "Would it help other people too? Add it to the table in the docs, and open a pull request. "
              "Then every rule can use it, from the next release.", share, None),
    ("recap", "So, write it in Go, tell Rubix its name, and use it in any rule. "
              "The page called Your first rule goes through all of it slowly, with the mistakes left in.", recap, None),
]
