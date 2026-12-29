"""Lesson 2: draw your first network (add, nest, connect, name, and close the gaps Review finds)."""
import re

NUMBER = "02"
SLUG = "first-network"
TITLE = "Draw your first network"
RECAP = ["Add boxes from the toolbox", "Drag from one to another to connect them", "Let Review find what's missing"]


async def intro(d):
    await d.opening(TITLE)


async def blank(d):
    await d.click(d.button("Blank diagram"), s=0.8)
    await d.until(1)


async def network(d):
    await d.until(0.3)
    await d.page.keyboard.press("Control+k")
    await d.until(0.5)
    await d.add("Virtual network")
    await d.until(1)


async def nest(d):
    await d.until(0.08)
    await d.add("Subnet")
    await d.until(0.4)
    await d.add("Virtual machine")
    await d.until(1)


async def storage(d):
    await d.add("Storage account")
    await d.until(0.7)
    await d.click(d.page.locator("[aria-label='Close toolbox']"), s=0.5)
    await d.fit()
    await d.until(1)


async def connect(d):
    a, b = await d.node("vm-1").bounding_box(), await d.node("st1").bounding_box()
    x0, y0 = a["x"] + a["width"] - 1, a["y"] + a["height"] / 2
    x1, y1 = b["x"] + b["width"] / 2, b["y"] + b["height"] / 2
    await d.until(0.25)
    await d.glide(x0, y0, 0.8)
    await d.until(0.45)
    await d.page.mouse.down()
    await d.page.evaluate("([x, y]) => window.__demoMove(x, y, 1100)", [x1, y1])
    for i in range(1, 23):
        await d.page.mouse.move(x0 + (x1 - x0) * i / 22, y0 + (y1 - y0) * i / 22)
        await d.pause(0.05)
    await d.page.mouse.up()
    d.x, d.y = x1, y1
    await d.page.locator(".react-flow__edge").first.wait_for(state="attached")
    await d.until(1)


async def name(d):
    await d.click(d.node("vm-1"), s=0.8, double=True)
    await d.type(d.panel.get_by_label(re.compile("^Name")).first, "vm-web")
    await d.page.keyboard.press("Tab")
    await d.node("vm-web").wait_for()
    await d.until(1)


async def yellow(d):
    await d.ring(d.shield)
    await d.until(0.8)
    await d.click(d.shield, s=0.7)
    await d.ring(None)
    await d.until(1)


async def identity(d):
    card = d.review_card("no managed identity")
    await d.point(card, s=0.7)
    await d.ring(card)
    await d.until(0.58)
    await d.ring(None)
    await d.click(card.get_by_role("button", name="Fix", exact=True).first, s=0.6)
    await d.until(1)


async def group(d):
    await d.until(0.25)
    await d.click(d.page.locator(".rx-container__name", has_text="snet-1"), s=0.8, double=True)
    menu = d.panel.locator("select", has=d.page.locator("option", has_text="New network security group"))
    await menu.scroll_into_view_if_needed()
    await d.until(0.5)
    await d.point(menu, s=0.7)
    await menu.select_option(label="New network security group")
    await d.until(1)


async def better(d):
    await d.click(d.page.locator(".rx-right [role=tab]", has_text="Review").first, s=0.6)
    await d.until(1)


async def recap(d):
    await d.recap(TITLE, RECAP)
    await d.until(1)


BEATS = [
    ("intro", "Every design starts with an empty page. In this lesson, you draw a network with a server in it, "
              "and connect the server to some storage.", intro, None),
    ("blank", "Start with a blank diagram.", blank, None),
    ("network", "Open the toolbox with Control K, or Command K on a Mac, and click Virtual network. "
                "It already has a range of addresses, so you don't need to think of one.", network, None),
    ("nest", "Next, a subnet. Then a virtual machine. Each one goes inside the box that's selected, "
             "so they land where they belong.", nest, None),
    ("storage", "And a storage account. Storage isn't part of a network, so it goes beside it.", storage, None),
    ("connect", "Now connect them. Point at the edge of the server, and drag across to the storage. "
                "That tells Rubix the server reads from it.", connect, None),
    ("name", "Double-click the server, and give it a better name.", name, None),
    ("yellow", "The shield is yellow. A first drawing usually leaves something out, and Rubix has noticed. Click it to see what.",
     yellow, None),
    ("identity", "The server has no identity of its own, so Azure can't tell who's reading the storage. "
                 "Click Fix, and it gets one. There's no password to look after.", identity, None),
    ("group", "And nothing controls the traffic in this subnet. Open its settings, and give it a network security group. "
              "That's the list of who can come in, and who can't.", group, None),
    ("better", "Back in Review, both of those are gone. The one that's left is about how the server reaches the internet. "
               "A NAT gateway would take care of that.", better, None),
    ("recap", "So, add boxes, drag to connect them, and let Review find what's missing. "
              "To practise, add a second server, and connect it to the same storage.", recap, None),
]
