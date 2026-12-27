# SPDX-License-Identifier: AGPL-3.0-only
"""Draw the test plan's mark and diagrams as SVG: python3 figures/make.py

The mark uses the same geometry as the app (frontend/src/components/brand/markGeometry.ts).
The diagrams use the Rubix light theme: Azure blue for what moves, ink and slate for
structure, pale blue-grey tiles, Inter and Space Grotesk type.
"""
from pathlib import Path

HERE = Path(__file__).resolve().parent

INK, TEXT, SLATE = "#111827", "#2a3548", "#56657a"
TILE, TILE2, BORDER, RULE = "#eef3f9", "#e4e8f0", "#d0d8e4", "#c3ccd9"
AZURE, AZURE_TEXT, AZURE_PALE = "#0078d4", "#0067b8", "#e1effb"
OK, OK_PALE = "#0a8f4e", "#e3f4ea"
WARN, WARN_PALE = "#9a6b00", "#fdf3d6"
VIOLET, VIOLET_PALE = "#5b35d5", "#ece7fb"
DANGER, DANGER_PALE = "#c23b3e", "#fbe6e6"

# ── the mark (viewBox 0 0 200 200), copied from markGeometry.ts ────────────────
RING = ["#f89834", "#f8b833", "#fdcc2f", "#d3cc38", "#a7cf47", "#72c247", "#48b44f", "#1fae55", "#20b369", "#18b391",
        "#13b1b1", "#1eb0cf", "#55bfdc", "#79d0f3", "#abddf7", "#7bb7d1", "#317699", "#134f7a", "#1a4265", "#0b2947",
        "#322044", "#4d1d4f", "#601445", "#7c2559", "#a1306d", "#c62f50", "#d5313c", "#ea322b", "#ee4a35", "#ef762e"]
TRIS = [[[100.0, 8.0], [126.56, 23.33], [100.0, 38.67]], [[126.56, 23.33], [100.0, 38.67], [126.56, 54.0]],
        [[126.56, 23.33], [153.12, 38.67], [126.56, 54.0]], [[153.12, 38.67], [126.56, 54.0], [153.12, 69.33]],
        [[153.12, 38.67], [179.67, 54.0], [153.12, 69.33]], [[179.67, 54.0], [179.67, 84.67], [153.12, 69.33]],
        [[179.67, 84.67], [153.12, 69.33], [153.12, 100.0]], [[179.67, 84.67], [179.67, 115.33], [153.12, 100.0]],
        [[179.67, 115.33], [153.12, 100.0], [153.12, 130.67]], [[179.67, 115.33], [179.67, 146.0], [153.12, 130.67]],
        [[179.67, 146.0], [153.12, 161.33], [153.12, 130.67]], [[153.12, 161.33], [153.12, 130.67], [126.56, 146.0]],
        [[153.12, 161.33], [126.56, 176.67], [126.56, 146.0]], [[126.56, 176.67], [126.56, 146.0], [100.0, 161.33]],
        [[126.56, 176.67], [100.0, 192.0], [100.0, 161.33]], [[100.0, 192.0], [73.44, 176.67], [100.0, 161.33]],
        [[73.44, 176.67], [100.0, 161.33], [73.44, 146.0]], [[73.44, 176.67], [46.88, 161.33], [73.44, 146.0]],
        [[46.88, 161.33], [73.44, 146.0], [46.88, 130.67]], [[46.88, 161.33], [20.33, 146.0], [46.88, 130.67]],
        [[20.33, 146.0], [20.33, 115.33], [46.88, 130.67]], [[20.33, 115.33], [46.88, 130.67], [46.88, 100.0]],
        [[20.33, 115.33], [20.33, 84.67], [46.88, 100.0]], [[20.33, 84.67], [46.88, 100.0], [46.88, 69.33]],
        [[20.33, 84.67], [20.33, 54.0], [46.88, 69.33]], [[20.33, 54.0], [46.88, 38.67], [46.88, 69.33]],
        [[46.88, 38.67], [46.88, 69.33], [73.44, 54.0]], [[46.88, 38.67], [73.44, 23.33], [73.44, 54.0]],
        [[73.44, 23.33], [73.44, 54.0], [100.0, 38.67]], [[73.44, 23.33], [100.0, 8.0], [100.0, 38.67]]]
WELL = [[100.0, 38.67], [153.12, 69.33], [153.12, 130.67], [100.0, 161.33], [46.88, 130.67], [46.88, 69.33]]
CUBE = [("Y", [[56.98, 75.16], [56.98, 124.84], [100.0, 149.68], [100.0, 133.12], [71.32, 116.56], [71.32, 83.44]]),
        ("X", [[143.02, 75.16], [143.02, 124.84], [100.0, 149.68], [100.0, 133.12], [128.68, 116.56], [128.68, 83.44]]),
        ("Z", [[100.0, 50.32], [143.02, 75.16], [128.68, 83.44], [100.0, 66.88], [71.32, 83.44], [56.98, 75.16]]),
        ("Z", [[100.0, 100.0], [128.68, 116.56], [100.0, 133.12], [71.32, 116.56]]),
        ("X", [[100.0, 66.88], [71.32, 83.44], [71.32, 116.56], [100.0, 100.0]]),
        ("Y", [[100.0, 66.88], [128.68, 83.44], [128.68, 116.56], [100.0, 100.0]]),
        ("Z", [[100.0, 79.13], [118.07, 89.57], [100.0, 100.0], [81.93, 89.57]]),
        ("X", [[118.07, 89.57], [100.0, 100.0], [100.0, 120.87], [118.07, 110.43]]),
        ("Y", [[81.93, 89.57], [100.0, 100.0], [100.0, 120.87], [81.93, 110.43]])]
TONE = {"X": "#999999", "Y": "#000000", "Z": "#343434"}


def d(p):
    return "M" + " ".join(f"{x} {y}" for x, y in p) + "Z"


def mark_svg():
    ring = "".join(f'<path d="{d(t)}" fill="{RING[i]}" stroke="{RING[i]}" stroke-width=".4" stroke-linejoin="round"/>'
                   for i, t in enumerate(TRIS))
    cube = "".join(f'<path d="{d(p)}" fill="{TONE[a]}" stroke="{TONE[a]}" stroke-width=".3" stroke-linejoin="round"/>'
                   for a, p in CUBE)
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" width="200" height="200">'
            f'{ring}<path d="{d(WELL)}" fill="#000"/>{cube}</svg>')


# ── a tiny drawing kit ────────────────────────────────────────────────────────
def esc(s):
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def text(x, y, s, size=11, weight=500, fill=INK, anchor="start", family="Inter"):
    return (f'<text x="{x}" y="{y}" font-family="{family}" font-size="{size}" font-weight="{weight}" '
            f'fill="{fill}" text-anchor="{anchor}">{esc(s)}</text>')


def rect(x, y, w, h, fill="#fff", stroke=RULE, sw=1.25, r=12):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>'


def icon(name, x, y, size=18):
    """Inline an icon from figures/icons, scaled to `size`."""
    s = (HERE / "icons" / f"{name}.svg").read_text()
    inner = s[s.index(">") + 1: s.rindex("</svg>")]
    return f'<g transform="translate({x} {y}) scale({size / 24})">{inner}</g>'


def tile(name, x, y, size=34, fill=TILE):
    return rect(x, y, size, size, fill, fill, 0, 9) + icon(name, x + size * 0.2, y + size * 0.2, size * 0.6)


def arrow(x1, y1, x2, y2, color=SLATE, sw=1.5):
    return (f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{color}" stroke-width="{sw}" '
            f'stroke-linecap="round" marker-end="url(#arrow-{color[1:]})"/>')


def svg(w, h, body, title):
    markers = "".join(
        f'<marker id="arrow-{c[1:]}" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" '
        f'orient="auto-start-reverse"><path d="M1 1L9 5L1 9" fill="none" stroke="{c}" stroke-width="1.6" '
        f'stroke-linecap="round" stroke-linejoin="round"/></marker>' for c in (SLATE, AZURE))
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}" role="img">'
            f'<title>{esc(title)}</title><defs>{markers}</defs>{body}</svg>')


W = 720


def fig_loop():
    """The loop every test follows."""
    b = []
    boxes = [("Question", "what must be true", "search"), ("Setup", "a file, a mode, a target", "terminal"),
             ("Run", "the steps, in order", "flask"), ("Compare", "with what Azure says", "eye"),
             ("Record", "ticks, times, cents", "ledger"), ("Decide", "pass, or an issue", "compass")]
    bw, gap = 108, 12
    for i, (t, s, ic) in enumerate(boxes):
        x = i * (bw + gap)
        accent = t in ("Compare", "Decide")
        b.append(rect(x, 20, bw, 112, "#fff", AZURE if accent else RULE, 2 if accent else 1.25))
        b.append(tile(ic, x + bw / 2 - 17, 34))
        b.append(text(x + bw / 2, 92, t, 13, 700, INK, "middle", "Space Grotesk"))
        words = s.split(" ")
        half = (len(words) + 1) // 2
        b.append(text(x + bw / 2, 110, " ".join(words[:half]), 10, 500, SLATE, "middle"))
        b.append(text(x + bw / 2, 123, " ".join(words[half:]), 10, 500, SLATE, "middle"))
        b.append(f'<circle cx="{x + 14}" cy="20" r="10" fill="{AZURE}"/>' + text(x + 14, 24, str(i + 1), 10, 800, "#fff", "middle"))
        if i < len(boxes) - 1:
            b.append(arrow(x + bw + 1, 76, x + bw + gap - 1, 76))
    b.append(f'<path d="M{W - 54} 134 V158 H54 V138" fill="none" stroke="{AZURE}" stroke-width="1.3" '
             f'stroke-dasharray="4 3" marker-end="url(#arrow-{AZURE[1:]})"/>')
    b.append(rect(W / 2 - 170, 150, 340, 18, AZURE_PALE, AZURE_PALE, 0, 9))
    b.append(text(W / 2, 163, "an issue becomes a v0.9.x patch, then the test runs again", 10, 700, AZURE_TEXT, "middle"))
    return svg(W, 176, "".join(b), "Every test follows the same loop, from question to decision")


def fig_tiers():
    cols = [
        ("In CI", "every push, free", "terminal", OK, OK_PALE,
         ["Go and frontend tests", "Golden files, validate", "tftest with a mock provider", "tflint and Checkov",
          "Smoke test in Chrome"]),
        ("At your desk", "demo mode, free", "layers", AZURE, AZURE_PALE,
         ["Canvas, Review, rules", "Identity, private networks", "Operate: targets, versions", "Assistant and agents",
          "Install and update"]),
        ("Read-only", "your subscription, free", "eye", VIOLET, VIOLET_PALE,
         ["Plan every template", "Two subscriptions", "Wrong target refused", "Production locks plan",
          "Live sizes and quota"]),
        ("Live", "short sessions, cents", "cloud", WARN, WARN_PALE,
         ["real-test 01 to 09", "Shared state, deployer role", "Web app, images, scale set",
          "Landing zone, 90 minutes", "CycleCloud, one evening"]),
    ]
    b = []
    cw, gap = 171, 12
    for i, (t, s, ic, fg, pale, items) in enumerate(cols):
        x = i * (cw + gap)
        b.append(rect(x, 0, cw, 230, "#fff", RULE))
        b.append(rect(x, 0, cw, 62, pale, pale, 0, 12))
        b.append(f'<rect x="{x}" y="50" width="{cw}" height="12" fill="{pale}"/>')
        b.append(tile(ic, x + 12, 14, 34, "#fff"))
        b.append(text(x + 56, 30, t, 14, 700, INK, "start", "Space Grotesk"))
        b.append(text(x + 56, 46, s, 10, 600, fg))
        for j, it in enumerate(items):
            y = 86 + j * 28
            b.append(f'<rect x="{x + 14}" y="{y - 8}" width="5" height="5" rx="2.5" fill="{fg}"/>')
            b.append(text(x + 26, y - 2, it, 10.5, 500, TEXT))
        if i < len(cols) - 1:
            b.append(arrow(x + cw + 1, 31, x + cw + gap - 1, 31))
    b.append(text(0, 252, "Each tier starts only when the one before it passes. Money is spent only in the last one, "
                          "on the final v0.9 build.", 10.5, 500, SLATE))
    return svg(W, 260, "".join(b), "Four tiers, from free and automatic to short paid sessions")


def fig_sessions():
    """The live sessions, as a ladder of cost."""
    rows = [("0", "Free live loop", "R7 · network only, Deploy and Destroy", 0.0, "free"),
            ("A", "Core loop", "R11 · real-test 01 to 08, an afternoon", 0.6, "≈ CA$0.60"),
            ("B", "Terminal", "R12 · real-test 09, one hour", 0.6, "≈ CA$0.60"),
            ("C", "State and roles", "R13 · state storage, deployer role", 0.5, "≈ CA$0.50"),
            ("D", "Web app and images", "R14 · about two hours", 0.8, "≈ CA$0.80"),
            ("E", "HPC landing zone", "R15 · firewall, 90 minutes", 6.6, "≈ CA$6.60"),
            ("F", "CycleCloud", "R16 · server and a small cluster", 2.75, "≈ CA$2.75")]
    b = []
    left, barx, maxw = 0, 330, 300
    for i, (k, t, s, v, lab) in enumerate(rows):
        y = 10 + i * 36
        expensive = k in ("E", "F")
        fg = DANGER if expensive else (OK if v == 0 else WARN)
        b.append(f'<circle cx="{left + 14}" cy="{y + 14}" r="12" fill="{AZURE if not expensive else DANGER}"/>')
        b.append(text(left + 14, y + 18, k, 11, 800, "#fff", "middle"))
        b.append(text(left + 34, y + 12, t, 12, 700, INK, "start", "Space Grotesk"))
        b.append(text(left + 34, y + 26, s, 9.5, 500, SLATE))
        b.append(rect(barx, y + 6, maxw, 16, TILE, TILE, 0, 8))
        w = max(6, maxw * v / 6.8)
        b.append(rect(barx, y + 6, w, 16, fg, fg, 0, 8))
        b.append(text(barx + maxw + 8, y + 18, lab, 10.5, 700, fg))
    b.append(text(0, 270, "Bars to scale. Sessions E and F are the only ones above a dollar an hour; "
                          "run each alone, with a timer.", 10.5, 500, SLATE))
    return svg(W, 280, "".join(b), "The live sessions, cheapest first")


def main():
    (HERE / "mark.svg").write_text(mark_svg())
    for name, fn in (("loop", fig_loop), ("tiers", fig_tiers), ("sessions", fig_sessions)):
        (HERE / f"{name}.svg").write_text(fn())
    print("figures written")


if __name__ == "__main__":
    main()
