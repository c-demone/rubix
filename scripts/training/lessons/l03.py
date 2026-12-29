"""Lesson 3: who can reach what (Check connectivity, and a rule that changes the answer)."""

NUMBER = "03"
SLUG = "who-can-reach-what"
TITLE = "Who can reach what"
START = "Web tier"
RECAP = ["Ask, don't guess", "The answer names the rule", "It's checked again as you draw"]


async def intro(d):
    await d.opening(TITLE)


async def open_it(d):
    await d.glide(720, 420, 0.4)
    await d.page.mouse.wheel(-190, 0)  # makes room for the dialog, on the left
    await d.until(0.55)
    await d.glide_to(d.node("vm-web-1"))
    await d.node("vm-web-1").click(button="right")
    await d.until(0.8)
    await d.click(d.page.get_by_role("menuitem", name="Check connectivity…"), s=0.5)
    await d.until(1)


async def ask(d, source, to, port, answer):
    for label, value in (("From", source), ("To", to)):
        field = d.page.get_by_label(label, exact=True)
        await d.point(field, s=0.45)
        await field.select_option(label=value)
        await d.pause(0.2)
    await d.type(d.page.get_by_label("Port", exact=True), port)
    await d.click(d.button("Check"), s=0.4)
    await d.page.get_by_text(answer).first.wait_for(timeout=5_000)


async def web(d):
    await ask(d, "The internet", "lb-web", "80", "Gets through")
    await d.until(1)


async def blocked(d):
    await ask(d, "The internet", "vm-web-1", "22", "lb-web only forwards tcp/80")
    await d.until(1)


async def inside(d):
    await ask(d, "vm-web-1", "vm-web-2", "22", "AllowVnetInBound")
    await d.until(1)


async def deny(d):
    await d.until(0.12)
    await d.click(d.page.get_by_text("nsg-app").first, s=0.7)
    await d.click(d.button("+ Add rule").first, s=0.6)
    rule = d.page.locator(".rx-rules").first.locator(".rx-rules__rule").last
    await d.type(rule.get_by_label("Rule name"), "no-ssh")
    await rule.locator("select").first.select_option(label="Deny")
    await d.type(rule.get_by_label("Ports"), "22")
    await d.type(rule.get_by_label("From"), "0.0.0.0/0")
    await d.page.keyboard.press("Tab")
    await d.page.get_by_text("rule no-ssh").first.wait_for(timeout=5_000)


async def red(d):
    line = d.page.get_by_text("rule no-ssh").first
    await d.point(line, s=0.7)
    await d.until(1)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Can the internet reach your server? It's a simple question, but in Azure the answer is spread over several places. "
              "In this lesson, you just ask.", intro, None),
    ("open", "Here's a small web app, with a load balancer in front of two servers. "
             "Right-click a server, and choose Check connectivity.", open_it, None),
    ("web", "First, can the internet reach the load balancer on port 80? Yes. "
            "Rubix draws the path, and names the rule that lets it through.", web, None),
    ("blocked", "Now, can someone on the internet sign in to a server? That's port 22. No. "
                "The load balancer only passes on port 80.", blocked, None),
    ("inside", "What about from one server to the other? That works, and nobody wrote a rule for it. "
               "Inside a network, Azure lets everything talk to everything, unless you say no.", inside, None),
    ("deny", "So let's say no. Open the security group on the subnet, and add a rule. "
             "Deny port 22, from anywhere.", deny, None),
    ("red", "The path turns red. You didn't have to ask again. Rubix checks it after every change.", red, None),
    ("recap", "So, ask who can reach what, and read which rule decided it. To practise, let one server back in. "
              "Here's a hint. Azure starts with the lowest number, and stops at the first rule that matches.", recap, None),
]
