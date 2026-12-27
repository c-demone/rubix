"""Lesson 4: catch problems early (Review, fixes and the cost)."""

NUMBER = "04"
SLUG = "catch-problems"
TITLE = "Catch problems early"
TEMPLATE = "Web tier"
RECAP = ["Watch the shield", "Read what it tells you", "Fix it while it's a drawing"]


async def intro(d):
    await d.title(f"Lesson {int(NUMBER)}", TITLE)
    await d.until(0.62)
    await d.title(None)


async def green(d):
    await d.until(0.12)
    for box, at in (("lb-web", 0.32), ("vm-web-1", 0.42), ("stwebassets", 0.55)):
        await d.point(d.box(box), s=0.6)
        await d.until(at)
    await d.until(0.6)
    await d.point(d.shield, s=0.9)
    await d.ring(d.shield)
    await d.until(1)
    await d.ring(None)


async def public_ip(d):
    await d.until(0.35)
    await d.click(d.box("vm-web-1"), s=0.9, double=True)
    await d.until(0.7)
    tick = d.page.get_by_text("Public IP address", exact=True)
    await d.point(tick, s=0.9)
    await d.until(0.82)
    await d.click(tick, s=0.1)


async def yellow(d):
    await d.until(0.3)
    await d.point(d.shield, s=0.8)
    await d.ring(d.shield)
    await d.until(0.62)
    await d.ring(d.page.locator(".react-flow__node").filter(has=d.box("vm-web-1")).last)
    await d.point(d.box("vm-web-1"), s=0.8)
    await d.until(1)
    await d.ring(None)


async def ssh_rule(d):
    await d.until(0.2)
    await d.click(d.page.get_by_text("nsg-app").first, s=0.8)
    await d.until(0.42)
    await d.click(d.page.get_by_role("button", name="+ Add rule").first, s=0.8)
    rule = d.page.locator(".rx-rules__rule").last
    await d.type(rule.get_by_label("Rule name"), "ssh")
    await d.type(rule.get_by_label("Ports"), "22")
    await d.type(rule.get_by_label("From"), "0.0.0.0/0")
    await d.page.keyboard.press("Tab")


async def red(d):
    await d.point(d.shield, s=0.7)
    await d.ring(d.shield)
    await d.until(0.5)
    await d.ring(d.page.locator(".rx-top").get_by_role("button", name="Deploy", exact=True))
    await d.until(1)
    await d.ring(None)


async def read_it(d):
    await d.click(d.shield, s=0.3)
    finding = d.finding("accepts SSH")
    await d.until(0.2)
    await d.point(finding, s=0.8, dx=0.3, dy=0.12)
    await d.ring(finding)
    await d.until(0.55)
    for y, at in ((0.45, 0.68), (0.52, 0.76), (0.62, 0.86), (0.7, 1)):
        await d.point(finding, s=0.5, dx=0.35, dy=y)
        await d.until(at)
    await d.ring(None)


async def fix_ssh(d):
    await d.click(d.finding("accepts SSH").get_by_role("button", name="Fix", exact=True), s=0.8)
    await d.until(0.62)
    undo = d.page.locator(".rx-top").get_by_role("button", name="Undo")
    await d.point(undo, s=0.8)
    await d.ring(undo)
    await d.until(1)
    await d.ring(None)


async def fix_ip(d):
    await d.click(d.finding("public IP address").get_by_role("button", name="Fix", exact=True), s=0.7)
    await d.until(0.6)
    await d.point(d.shield, s=0.7)
    await d.ring(d.shield)
    await d.until(1)
    await d.ring(None)


async def info(d):
    first = d.page.locator(".rx-review").get_by_text("Reachable from the internet").first
    await d.point(first, s=0.8)
    await d.until(1)


async def price(d):
    await d.click(d.box("vm-web-1"), s=0.8, double=True)
    await d.ring(d.cost)
    await d.until(0.45)
    await d.ring(None)
    size = d.page.locator(".rx-size__current")
    await d.click(size, s=0.6)
    search = d.page.locator(".rx-size__pop input")
    await d.type(search, "Standard_D4s_v5", move=False)
    await d.until(0.72)
    await d.page.keyboard.press("Enter")
    await d.point(d.cost, s=0.7)
    await d.ring(d.cost)
    await d.until(1)
    await d.ring(None)


async def budget(d):
    await d.click(d.cost, s=0.4)
    panel = d.page.locator(".rx-costpanel")
    await d.until(0.3)
    await d.click(panel.get_by_role("button", name="Set budget"), s=0.7)
    amount = panel.get_by_label("Monthly budget")
    await d.type(amount, "150", move=False)
    await d.click(panel.get_by_role("button", name="Save", exact=True), s=0.7)
    await d.until(0.65)
    await d.ring(d.cost)
    await d.until(0.85)
    await d.ring(d.shield)
    await d.until(1)
    await d.ring(None)
    await d.page.keyboard.press("Escape")


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


# (id, what is said, what happens, needs)
BEATS = [
    ("intro", "Most cloud problems start small. Someone opens up a server for a minute, and forgets to close it again. "
              "In this lesson, Rubix catches one like that, before anything reaches Azure.", intro, None),
    ("green", "Here's a small web app, from a template. A load balancer, two web servers, and some storage. "
              "See the shield at the top? It's green. There's nothing to fix.", green, None),
    ("public-ip", "Now say one of the servers is misbehaving, and you want to sign in from home. "
                  "So you double-click it, and give it a public IP address.", public_ip, None),
    ("yellow", "Rubix checks the diagram after every change. The shield turns yellow, and the server gets a mark. "
               "Yellow is a warning. It's worth a look, but it won't stop you.", yellow, None),
    ("ssh-rule", "You still can't get in, because the network security group only allows web traffic. "
                 "So you add a rule: port 22, from anywhere.", ssh_rule, None),
    ("red", "Now it's red. Red is an error, and Rubix won't plan or deploy until it's fixed.", red, None),
    ("read-it", "Click the shield to see why. Each finding says what's wrong, and what to do about it. "
                "This one also shows the way in. From the internet, to the public IP, to the server, "
                "and the rule that let it through.", read_it, None),
    ("fix-ssh", "Click Fix, and Rubix changes that rule, so only your own network can use it. "
                "It's an ordinary edit, so you can always undo it.", fix_ssh, None),
    ("fix-ip", "The public IP has a fix too. And we're back to green.", fix_ip, None),
    ("info", "The blue ones are only for information. These say people can reach your website through the load balancer, "
             "which is just what you want.", info, None),
    ("price", "The other thing to watch is the cost. It's an estimate, from Azure's public prices, and it changes as you draw. "
              "Pick a bigger server, and you see the difference straight away.", price, "prices"),
    ("budget", "Click it for the details, and set a monthly budget. "
               "If your design goes over, Rubix tells you, here and in Review.", budget, "prices"),
    ("recap", "So, watch the shield, read what it tells you, and fix it while it's still a drawing. "
              "To practise, open the exercise for this lesson. It has three problems. See if you can get it back to green.",
     recap, None),
]
