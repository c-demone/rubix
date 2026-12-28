#!/usr/bin/env python3
"""Draws the docs' diagrams as SVG, in a light and a dark version.

    python3 scripts/docs-diagrams/make.py      # writes docs/assets/diagrams/*.svg

Pages show both with MkDocs Material's #only-light / #only-dark, so each
diagram matches the reader's colour scheme. Every diagram is plain Python
below: boxes, groups, stores and arrows on a grid, in Rubix's colours. Edit
it, run it, commit the SVGs.
"""
from __future__ import annotations

import html
import os
import sys

OUT = os.path.join(os.path.dirname(__file__), "..", "..", "docs", "assets", "diagrams")

# Category colours, as in the app.
KIND = {
    "app": "#0078d4",     # Rubix itself
    "go": "#00bcd4",      # rubixd / Go
    "engine": "#7c4dff",  # OpenTofu / Terraform
    "azure": "#2f8fe6",   # Azure services
    "store": "#0a9f6a",   # data at rest
    "you": "#e69500",     # people and their actions
    "warn": "#e5484d",    # protection, stops
    "rules": "#b05cf0",   # rules and packs
    "muted": "#7c8a9c",
}

THEMES = {
    "light": dict(bg="none", card="#ffffff", card2="#f4f7fb", line="#c9d3df", text="#111827", sub="#56657a",
                  arrow="#6b7a8f", group="#f6f8fb", groupline="#d7dee8", label_bg="#ffffff", shadow="rgba(16,24,40,.08)"),
    "dark": dict(bg="none", card="#141c2a", card2="#0f1621", line="#2a3648", text="#e8f0f8", sub="#93a3b8",
                 arrow="#8796a8", group="#0d141f", groupline="#24303f", label_bg="#0a111e", shadow="rgba(0,0,0,.35)"),
}

FONT = "Inter, -apple-system, 'Segoe UI', system-ui, sans-serif"
MONO = "'JetBrains Mono', ui-monospace, Menlo, Consolas, monospace"


def esc(s: str) -> str:
    return html.escape(s, quote=True)


class D:
    """One diagram: shapes are added in order and drawn for each theme."""

    def __init__(self, name: str, w: int, h: int, title: str):
        self.name, self.w, self.h, self.title = name, w, h, title
        self.items: list = []
        self.boxes: dict[str, tuple] = {}

    # ---- shapes -----------------------------------------------------------
    def group(self, x, y, w, h, label, kind="muted"):
        self.items.append(("group", x, y, w, h, label, kind))

    def box(self, id, x, y, w, h, title, sub="", kind="app", mono_sub=False):
        self.boxes[id] = (x, y, w, h)
        self.items.append(("box", x, y, w, h, title, sub, kind, mono_sub))

    def store(self, id, x, y, w, h, title, sub="", kind="store"):
        self.boxes[id] = (x, y, w, h)
        self.items.append(("store", x, y, w, h, title, sub, kind))

    def diamond(self, id, x, y, w, h, title, kind="warn"):
        self.boxes[id] = (x, y, w, h)
        self.items.append(("diamond", x, y, w, h, title, kind))

    def note(self, x, y, text, anchor="start", size=13):
        self.items.append(("note", x, y, text, anchor, size))

    def code(self, x, y, w, lines, kind="rules"):
        self.items.append(("code", x, y, w, lines, kind))

    def arrow(self, a, b, label="", side=("r", "l"), dashed=False, both=False, via=None, lpos=0.5, kind=None):
        """An arrow from box a to box b. side picks the edges ('l','r','t','b');
        via is a list of extra (x, y) corners for an orthogonal route."""
        self.items.append(("arrow", a, b, label, side, dashed, both, via or [], lpos, kind))

    # sequence diagrams
    def lifelines(self, actors, y0, y1, x0=40, gap=None):
        gap = gap or (self.w - 2 * x0) / max(1, len(actors) - 1)
        self.lanes = {}
        for i, (id, title, kind) in enumerate(actors):
            x = x0 + i * gap
            self.lanes[id] = x
            self.items.append(("lane", x, y0, y1, title, kind))

    def msg(self, a, b, y, label, dashed=False, n=None):
        self.items.append(("msg", self.lanes[a], self.lanes[b], y, label, dashed, n))

    def span(self, a, b, y0, y1, label):
        """A shaded band behind messages that happen together."""
        self.items.append(("span", self.lanes[a] - 30, self.lanes[b] + 30, y0, y1, label))

    # ---- drawing ----------------------------------------------------------
    def anchor(self, id, side):
        x, y, w, h = self.boxes[id]
        return {"l": (x, y + h / 2), "r": (x + w, y + h / 2), "t": (x + w / 2, y), "b": (x + w / 2, y + h),
                "tl": (x + w / 4, y), "tr": (x + 3 * w / 4, y), "bl": (x + w / 4, y + h), "br": (x + 3 * w / 4, y + h)}[side]

    def render(self, theme: str) -> str:
        t = THEMES[theme]
        o = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w} {self.h}" width="{self.w}" '
             f'role="img" aria-label="{esc(self.title)}" font-family="{esc(FONT)}">',
             f"<title>{esc(self.title)}</title>",
             "<defs>",
             f'<marker id="ah" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
             f'<path d="M0,1 L9,5 L0,9 z" fill="{t["arrow"]}"/></marker>',
             f'<filter id="sh" x="-10%" y="-10%" width="120%" height="140%"><feDropShadow dx="0" dy="2" stdDeviation="3" flood-color="{t["shadow"]}"/></filter>',
             "</defs>"]
        for it in self.items:
            o.append(getattr(self, "_" + it[0])(t, *it[1:]))
        o.append("</svg>")
        return "\n".join(s for s in o if s)

    def _group(self, t, x, y, w, h, label, kind):
        c = KIND[kind]
        return (f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="16" fill="{t["group"]}" stroke="{t["groupline"]}" stroke-dasharray="5 4"/>'
                f'<text x="{x + 16}" y="{y + 22}" font-size="12.5" font-weight="700" letter-spacing=".06em" fill="{c}">{esc(label.upper())}</text>')

    def _text(self, t, cx, cy, title, sub, mono_sub=False, size=15.5):
        if sub:
            f2 = MONO if mono_sub else FONT
            return (f'<text x="{cx}" y="{cy - 4}" text-anchor="middle" font-size="{size}" font-weight="600" fill="{t["text"]}">{esc(title)}</text>'
                    f'<text x="{cx}" y="{cy + 15}" text-anchor="middle" font-size="{12 if mono_sub else 13}" font-family="{esc(f2)}" fill="{t["sub"]}">{esc(sub)}</text>')
        return f'<text x="{cx}" y="{cy + 5.5}" text-anchor="middle" font-size="{size}" font-weight="600" fill="{t["text"]}">{esc(title)}</text>'

    def _box(self, t, x, y, w, h, title, sub, kind, mono_sub):
        c = KIND[kind]
        return (f'<g filter="url(#sh)"><rect x="{x}" y="{y}" width="{w}" height="{h}" rx="12" fill="{t["card"]}" stroke="{t["line"]}"/></g>'
                f'<rect x="{x}" y="{y + 10}" width="4" height="{h - 20}" rx="2" fill="{c}"/>'
                + self._text(t, x + w / 2 + 2, y + h / 2, title, sub, mono_sub))

    def _store(self, t, x, y, w, h, title, sub, kind):
        c, e = KIND[kind], 9
        return (f'<g filter="url(#sh)"><path d="M{x},{y + e} a{w / 2},{e} 0 0 1 {w},0 v{h - 2 * e} a{w / 2},{e} 0 0 1 {-w},0 z" '
                f'fill="{t["card"]}" stroke="{t["line"]}"/></g>'
                f'<path d="M{x},{y + e} a{w / 2},{e} 0 0 0 {w},0" fill="none" stroke="{c}" stroke-width="2"/>'
                + self._text(t, x + w / 2, y + h / 2 + 5, title, sub))

    def _diamond(self, t, x, y, w, h, title, kind):
        c = KIND[kind]
        cx, cy = x + w / 2, y + h / 2
        return (f'<g filter="url(#sh)"><path d="M{cx},{y} L{x + w},{cy} L{cx},{y + h} L{x},{cy} z" fill="{t["card"]}" stroke="{c}" stroke-width="1.5"/></g>'
                + self._text(t, cx, cy, title, "", size=14))

    def _note(self, t, x, y, text, anchor, size):
        return f'<text x="{x}" y="{y}" text-anchor="{anchor}" font-size="{size}" fill="{t["sub"]}">{esc(text)}</text>'

    def _code(self, t, x, y, w, lines, kind):
        c = KIND[kind]
        lh = 19
        h = 20 + lh * len(lines)
        out = [f'<g filter="url(#sh)"><rect x="{x}" y="{y}" width="{w}" height="{h}" rx="10" fill="{t["card2"]}" stroke="{t["line"]}"/></g>',
               f'<rect x="{x}" y="{y}" width="{w}" height="3" rx="1.5" fill="{c}"/>']
        for i, ln in enumerate(lines):
            key, _, rest = ln.partition(":")
            if rest and not ln.startswith(" " * 6):
                out.append(f'<text x="{x + 14}" y="{y + 22 + i * lh}" font-size="12.5" font-family="{esc(MONO)}" xml:space="preserve">'
                           f'<tspan fill="{c}">{esc(key)}:</tspan><tspan fill="{t["text"]}">{esc(rest)}</tspan></text>')
            else:
                out.append(f'<text x="{x + 14}" y="{y + 22 + i * lh}" font-size="11.5" font-family="{esc(MONO)}" fill="{t["text"]}" xml:space="preserve">{esc(ln)}</text>')
        return "".join(out)

    def _label(self, t, x, y, label, kind=None):
        if not label:
            return ""
        lines = label.split("\n")
        w = max(len(s) for s in lines) * 7.0 + 16
        h = 17 * len(lines) + 6
        fill = KIND[kind] if kind else t["sub"]
        out = [f'<rect x="{x - w / 2}" y="{y - h / 2}" width="{w}" height="{h}" rx="6" fill="{t["label_bg"]}" opacity=".94"/>']
        for i, s in enumerate(lines):
            out.append(f'<text x="{x}" y="{y - h / 2 + 16 + i * 17}" text-anchor="middle" font-size="12" fill="{fill}">{esc(s)}</text>')
        return "".join(out)

    def _arrow(self, t, a, b, label, side, dashed, both, via, lpos, kind):
        p0, p1 = self.anchor(a, side[0]), self.anchor(b, side[1])
        pts = [p0, *via, p1]
        d = "M" + " L".join(f"{x:.1f},{y:.1f}" for x, y in pts)
        dash = ' stroke-dasharray="5 4"' if dashed else ""
        start = ' marker-start="url(#ah)"' if both else ""
        col = KIND[kind] if kind else t["arrow"]
        out = f'<path d="{d}" fill="none" stroke="{col}" stroke-width="1.5"{dash}{start} marker-end="url(#ah)"/>'
        # Label on the longest segment, at lpos along it.
        segs = list(zip(pts, pts[1:]))
        (sx, sy), (ex, ey) = max(segs, key=lambda s: abs(s[1][0] - s[0][0]) + abs(s[1][1] - s[0][1]))
        return out + self._label(t, sx + (ex - sx) * lpos, sy + (ey - sy) * lpos, label, kind)

    def _lane(self, t, x, y0, y1, title, kind):
        c = KIND[kind]
        w = max(120, len(title) * 8.8 + 30)
        return (f'<line x1="{x}" y1="{y0 + 36}" x2="{x}" y2="{y1}" stroke="{t["line"]}" stroke-dasharray="4 4"/>'
                f'<g filter="url(#sh)"><rect x="{x - w / 2}" y="{y0}" width="{w}" height="36" rx="10" fill="{t["card"]}" stroke="{t["line"]}"/></g>'
                f'<rect x="{x - w / 2 + 10}" y="{y0 + 33}" width="{w - 20}" height="3" rx="1.5" fill="{c}"/>'
                f'<text x="{x}" y="{y0 + 22}" text-anchor="middle" font-size="14.5" font-weight="600" fill="{t["text"]}">{esc(title)}</text>')

    def _msg(self, t, xa, xb, y, label, dashed, n):
        dash = ' stroke-dasharray="5 4"' if dashed else ""
        out = []
        if xa == xb:  # to itself: a small loop
            out.append(f'<path d="M{xa},{y - 6} h34 v12 h-30" fill="none" stroke="{t["arrow"]}" stroke-width="1.5" marker-end="url(#ah)"/>')
            out.append(f'<text x="{xa + 42}" y="{y + 4}" font-size="13" fill="{t["text"]}">{esc(label)}</text>')
        else:
            out.append(f'<line x1="{xa}" y1="{y}" x2="{xb}" y2="{y}" stroke="{t["arrow"]}" stroke-width="1.5"{dash} marker-end="url(#ah)"/>')
            out.append(f'<text x="{(xa + xb) / 2}" y="{y - 6}" text-anchor="middle" font-size="13" fill="{t["text"]}">{esc(label)}</text>')
        if n is not None:
            out.append(f'<circle cx="{xa}" cy="{y}" r="8" fill="{KIND["app"]}"/>'
                       f'<text x="{xa}" y="{y + 3.5}" text-anchor="middle" font-size="9.5" font-weight="700" fill="#fff">{n}</text>')
        return "".join(out)

    def _span(self, t, x0, x1, y0, y1, label):
        return (f'<rect x="{x0}" y="{y0}" width="{x1 - x0}" height="{y1 - y0}" rx="10" fill="{t["group"]}" stroke="{t["groupline"]}" stroke-dasharray="5 4"/>'
                f'<text x="{x0 + 10}" y="{y0 + 15}" font-size="11.5" font-weight="700" letter-spacing=".05em" fill="{t["sub"]}">{esc(label.upper())}</text>')

    def write(self):
        os.makedirs(OUT, exist_ok=True)
        for theme in THEMES:
            with open(os.path.join(OUT, f"{self.name}-{theme}.svg"), "w") as f:
                f.write(self.render(theme) + "\n")


# ============================================================================
# The diagrams
# ============================================================================

def architecture():
    d = D("architecture", 960, 590, "Rubix architecture: the Electron app, rubixd and what they talk to")
    d.group(20, 20, 750, 120, "Electron app · frontend/", "app")
    d.box("ui", 40, 55, 164, 64, "Editor", "React · src/", "app")
    d.box("pre", 270, 55, 200, 64, "Preload bridge", "electron/preload.ts", "app", True)
    d.box("main", 530, 55, 220, 64, "Main process", "electron/main.ts", "app", True)
    d.store("files", 800, 48, 140, 78, ".rbx files", "your diagrams")
    d.arrow("ui", "pre", both=True)
    d.arrow("pre", "main", both=True)
    d.arrow("main", "files")
    d.group(20, 205, 920, 130, "rubixd · backend/", "go")
    w, y = 164, 248
    for i, (id, title, sub) in enumerate([("api", "HTTP API", "api/"), ("core", "Design", "IR · rules · compiler"),
                                          ("deploy", "Deploy runner", "deploy/"), ("state", "State backend", "state/"),
                                          ("auth", "Connections", "auth/")]):
        d.box(id, 40 + i * 180, y, w, 64, title, sub, "go", sub.endswith("/"))
    d.arrow("api", "core")
    d.arrow("core", "deploy")
    d.arrow("deploy", "state")
    d.arrow("ui", "api", "REST + events\n127.0.0.1, token", side=("b", "t"), lpos=.32)
    d.arrow("main", "api", "starts rubixd with a one-time token", side=("b", "tr"), via=[(640, 178), (163, 178)])
    d.box("eng", 400, 420, 164, 64, "OpenTofu", "or Terraform", "engine")
    d.store("kc", 580, 412, 164, 80, "OS keychain", "secrets · state keys")
    d.box("azure", 760, 420, 164, 64, "Azure", "Entra ID · ARM", "azure")
    d.arrow("deploy", "eng", "runs", side=("b", "t"))
    d.arrow("state", "kc", "keys", side=("b", "t"))
    d.arrow("auth", "azure", "sign-in", side=("b", "t"), dashed=True)
    d.arrow("auth", "kc", side=("bl", "tr"))
    d.arrow("eng", "azure", "create · change · delete", side=("b", "b"), via=[(482, 560), (842, 560)])
    d.note(40, 440, "rubixd also fetches Azure's")
    d.note(40, 456, "retail prices (cached a week)")
    d.note(40, 472, "and live options for the inspector.")
    d.write()


def edit_loop():
    d = D("edit-loop", 940, 500, "What happens while you edit: validate, review and cost in parallel")
    d.lifelines([("you", "You", "you"), ("ui", "Editor", "app"), ("api", "rubixd", "go"), ("p", "Price list (cached)", "azure")], 20, 480, x0=100)
    d.msg("you", "ui", 90, "add a VM, change an NSG rule", n=1)
    d.msg("ui", "ui", 125, "new IR, pushed on the undo stack", n=2)
    d.span("ui", "p", 150, 420, "in parallel")
    d.msg("ui", "api", 185, "POST /validate", n=3)
    d.msg("api", "ui", 215, "issues on resources and fields", dashed=True)
    d.msg("ui", "api", 260, "POST /review", n=4)
    d.msg("api", "api", 290, "graph → network model → rules")
    d.msg("api", "ui", 320, "findings, counts, Fixes", dashed=True)
    d.msg("ui", "api", 360, "POST /cost", n=5)
    d.msg("api", "p", 380, "prices per resource (cache first)")
    d.msg("api", "ui", 405, "estimate per resource and total", dashed=True)
    d.msg("you", "ui", 450, "click Fix: one undoable edit", n=6)
    d.write()


def compile_pipeline():
    d = D("compile", 980, 250, "How a diagram becomes OpenTofu configuration")
    y = 40
    d.box("ir", 20, y, 110, 64, "IR", ".rbx diagram", "app")
    d.box("v", 170, y, 150, 64, "Validate", "ir.Validate", "go", True)
    d.box("g", 360, y, 160, 64, "Resource graph", "order, loops", "go")
    d.box("n", 560, y, 170, 64, "Network checks", "netmodel.Problems", "go", True)
    d.box("e", 770, y, 190, 64, "Emitters", "compiler/azure, in order", "go")
    for a, b in (("ir", "v"), ("v", "g"), ("g", "n"), ("n", "e")):
        d.arrow(a, b)
    d.box("tf", 560, 160, 190, 56, "main.tf · providers.tf", "variables.tf", "engine")
    d.box("idx", 775, 160, 180, 56, "Address index", "engine address → box", "app")
    d.arrow("e", "tf", side=("b", "t"), via=[(865, 135), (655, 135)])
    d.arrow("e", "idx", side=("b", "t"))
    d.write()


def deploy_run():
    d = D("deploy-run", 1160, 520, "A Deploy run: from the dock to Azure")
    d.lifelines([("ui", "Deploy dock", "app"), ("api", "rubixd", "go"), ("a", "Connection", "go"),
                 ("s", "State backend", "store"), ("t", "OpenTofu", "engine"), ("z", "Azure", "azure")], 20, 500, x0=90)
    d.msg("ui", "api", 85, "POST /runs", n=1)
    d.msg("api", "api", 115, "check engine, validate", n=2)
    d.msg("api", "a", 150, "open a session", n=3)
    d.msg("a", "z", 175, "sign in (secrets from the keychain)")
    d.msg("a", "api", 200, "identity (checked)", dashed=True)
    d.msg("api", "s", 240, "serve state on 127.0.0.1", n=4)
    d.msg("api", "t", 280, "init · plan · apply (or destroy)", n=5)
    d.msg("t", "s", 315, "lock, read state")
    d.msg("t", "z", 350, "create · change · delete")
    d.msg("t", "s", 385, "write state → encrypted, unlock")
    d.msg("t", "api", 420, "JSON progress", dashed=True)
    d.msg("api", "ui", 460, "steps, status, redacted logs", dashed=True, n=6)
    d.write()


def production():
    d = D("production-change", 760, 700, "How a change reaches a production diagram")
    d.box("dev", 40, 20, 300, 58, "Dev copy (optional)", "rehearse in a dev subscription", "app")
    d.box("prod", 230, 120, 300, 58, "Production diagram", "edit any time, never locked", "app")
    d.arrow("dev", "prod", "Promote", side=("b", "l"), via=[(190, 149)])
    d.box("plan", 230, 220, 300, 58, "Plan", "lists deletes and replaces", "engine")
    d.arrow("prod", "plan", side=("b", "t"))
    d.diamond("q", 280, 315, 200, 84, "Deletes or replaces?")
    d.arrow("plan", "q", side=("b", "t"))
    d.box("normal", 560, 328, 180, 58, "Normal deploy", "locks stay on", "store")
    d.arrow("q", "normal", "no")
    d.box("cw", 230, 440, 300, 58, "Change window", "review list, release data, type name", "warn")
    d.arrow("q", "cw", "yes", side=("b", "t"))
    d.box("run", 230, 530, 300, 58, "Unlock, apply, relock", "one run; relock even on failure", "warn")
    d.arrow("cw", "run", side=("b", "t"))
    d.box("log", 40, 625, 300, 58, "Logged and backed up", "who, what, when, state", "store")
    d.box("ver", 420, 625, 300, 58, "Kept as a deployed version", "for rollback", "store")
    d.arrow("run", "log", side=("b", "t"), via=[(380, 606), (190, 606)])
    d.arrow("run", "ver", side=("b", "t"), via=[(380, 606), (570, 606)])
    d.box("fix", 580, 530, 170, 58, "Retry or Roll back", "from the dock", "you")
    d.arrow("run", "fix", "fails", dashed=True)
    d.write()


def terminal():
    d = D("terminal", 1160, 170, "Terminal through Bastion")
    d.box("ed", 20, 50, 180, 64, "Rubix editor", "Terminal tab", "app")
    d.box("d", 360, 50, 160, 64, "rubixd", "Go SSH client", "go")
    d.box("b", 720, 50, 170, 64, "Azure Bastion", "tunnel", "azure")
    d.box("vm", 1000, 50, 140, 64, "Your VM", "no public IP", "azure")
    d.arrow("ed", "d", "keys and output", both=True)
    d.arrow("d", "b", "az network bastion tunnel\n127.0.0.1 only")
    d.arrow("b", "vm", "SSH, port 22")
    d.write()


def rule_packs():
    d = D("rule-packs", 980, 420, "Where Review's rules come from")
    d.box("bi", 20, 40, 250, 64, "Built-in pack", "backend/rules/builtin.yaml", "rules", True)
    d.box("inst", 20, 140, 250, 64, "Institution packs", "machine-wide folder · always on", "rules")
    d.box("user", 20, 240, 250, 64, "Your packs", "Add pack… · .yaml or .zip", "you")
    d.box("check", 350, 190, 200, 64, "Checked first", "format · CEL · unique ids", "warn")
    d.arrow("user", "check", side=("r", "l"), via=[(310, 272), (310, 222)])
    d.store("dir", 350, 300, 200, 74, "packs/ folder", "in the data folder", "store")
    d.arrow("check", "dir", "kept", side=("b", "t"))
    d.box("eng", 640, 140, 160, 64, "Rule engine", "cel-go, compiled once", "go")
    d.arrow("bi", "eng", side=("r", "l"), via=[(600, 72), (600, 172)])
    d.arrow("inst", "eng")
    d.arrow("dir", "eng", "the ones that are on", side=("r", "b"), via=[(720, 337)], lpos=.4)
    d.box("rev", 830, 140, 130, 64, "Review", "findings, Fixes", "app")
    d.arrow("eng", "rev")
    d.note(20, 345, "A pack that stops loading is skipped and")
    d.note(20, 361, "shown in Settings › Rule packs with the reason.")
    d.note(20, 395, "Rule ids are unique across every pack.")
    d.note(760, 260, "Each rule runs once per resource")
    d.note(760, 276, "of the types in applies_to.")
    d.write()


def rule_anatomy():
    d = D("rule-anatomy", 1000, 290, "How one rule becomes a finding")
    d.code(20, 20, 470, [
        "- id: contoso.ssh-from-internet",
        "  title: SSH reachable from the internet",
        "  severity: error",
        "  pillar: security",
        "  applies_to: [compute.virtual_machine]",
        "  when: reachable(\"internet\", resource, 22)",
        "  message: \"{name} accepts SSH from the internet\"",
        "  hint: Allow SSH only from 10.0.0.0/8.",
    ])
    d.box("res", 540, 20, 220, 58, "Each VM in the diagram", "applies_to", "app")
    d.box("cel", 540, 110, 220, 58, "when is true?", "CEL, read-only", "rules")
    d.box("nm", 800, 110, 180, 58, "Network model", "reachable()", "go")
    d.box("f", 540, 200, 220, 58, "Finding", "login-01 accepts SSH…", "warn")
    d.box("ui", 800, 200, 180, 58, "Review panel", "errors block Deploy", "app")
    d.arrow("res", "cel", side=("b", "t"))
    d.arrow("cel", "nm", both=True)
    d.arrow("cel", "f", "yes", side=("b", "t"))
    d.arrow("f", "ui")
    d.note(20, 222, "Severity error blocks Plan and Deploy;")
    d.note(20, 240, "warning and info don't. Findings show the")
    d.note(20, 258, "pack's name as their source.")
    d.write()


def state():
    d = D("state", 980, 360, "Where state lives and how it's protected")
    d.box("t", 20, 60, 190, 64, "OpenTofu", "http backend", "engine")
    d.box("s", 300, 60, 230, 64, "rubixd state backend", "127.0.0.1 · one-time token", "go")
    d.arrow("t", "s", "state JSON\n(in memory)", both=True)
    d.box("seal", 300, 158, 230, 64, "Seal", "AES-256-GCM, fresh data key", "warn")
    d.arrow("s", "seal", side=("b", "t"))
    d.store("local", 620, 30, 160, 80, "This computer", "state/*.rbxstate", "store")
    d.store("blob", 620, 150, 160, 80, "Azure Storage", "blob per diagram", "store")
    d.arrow("seal", "local", "local", side=("r", "l"), via=[(575, 190), (575, 70)], lpos=.5)
    d.arrow("seal", "blob", "shared", side=("r", "l"))
    d.box("kc", 820, 30, 140, 80, "OS keychain", "wraps the data key", "app")
    d.box("kv", 820, 150, 140, 80, "Key Vault key", "RSA-OAEP-256", "azure")
    d.arrow("local", "kc", dashed=True)
    d.arrow("blob", "kv", dashed=True)
    d.box("lock", 620, 280, 160, 58, "Lock", "60 s lease, renewed", "you")
    d.arrow("blob", "lock", side=("b", "t"))
    d.note(20, 280, "Reading shared state needs two roles: Storage Blob Data")
    d.note(20, 296, "Contributor on the container and Key Vault Crypto User on")
    d.note(20, 312, "the key. Someone with blob access alone sees ciphertext.")
    d.write()


def secure_hpc():
    d = D("secure-hpc", 980, 430, "Secure HPC landing zone")
    d.box("you", 20, 60, 150, 60, "You", "Rubix terminal", "you")
    d.box("net", 20, 300, 150, 60, "Internet", "allowed domains only", "muted")
    d.group(210, 30, 300, 380, "Hub  ·  rg-hpc-hub  ·  10.100.0.0/22", "azure")
    d.box("bas", 240, 70, 240, 62, "Azure Bastion", "Standard · native client", "azure")
    d.box("afw", 240, 180, 240, 62, "Azure Firewall", "allow-list · threat intel: Deny", "warn")
    d.store("law", 240, 300, 240, 72, "Log Analytics", "every resource's logs", "store")
    d.group(570, 30, 390, 380, "Spoke  ·  rg-hpc-spoke  ·  10.101.0.0/16", "app")
    d.box("login", 600, 70, 160, 62, "Login + Slurm", "snet-login", "app")
    d.box("vmss", 780, 70, 160, 62, "Compute pool", "scale set", "app")
    d.box("rt", 600, 180, 340, 56, "Route 0.0.0.0/0 → firewall", "both subnets", "go")
    d.store("st", 600, 300, 160, 72, "Storage", "private endpoint", "store")
    d.store("kv", 780, 300, 160, 72, "Key Vault", "private endpoint", "store")
    d.arrow("you", "bas", "SSH")
    d.arrow("bas", "login", "22 · peered", side=("r", "l"))
    d.arrow("rt", "afw", "egress", side=("l", "r"))
    d.arrow("afw", "net", "443", side=("l", "r"), via=[(200, 211), (200, 330)])
    d.arrow("login", "rt", side=("b", "t"), dashed=True)
    d.arrow("vmss", "rt", side=("b", "t"), dashed=True)
    d.write()


def small_business():
    d = D("small-business", 980, 400, "Small-business web app")
    d.box("cust", 20, 150, 150, 60, "Customers", "HTTPS 443", "you")
    d.group(210, 30, 750, 350, "rg-shop  ·  vnet-shop  ·  10.40.0.0/16", "app")
    d.box("lb", 240, 150, 160, 60, "Load balancer", "public · 443 only", "azure")
    d.box("w1", 450, 80, 170, 60, "Web server 1", "zone 1 · no public IP", "app")
    d.box("w2", 450, 220, 170, 60, "Web server 2", "zone 2 · no public IP", "app")
    d.box("nat", 450, 315, 170, 50, "NAT gateway", "fixed outbound IP", "go")
    d.store("kv", 680, 60, 130, 72, "Key Vault", "private", "store")
    d.store("st", 680, 170, 130, 72, "Storage", "private · ZRS", "store")
    d.store("law", 830, 60, 110, 72, "Logs", "Log Analytics", "store")
    d.box("bud", 830, 170, 110, 72, "Budget", "$200 / month", "warn")
    d.arrow("cust", "lb")
    d.arrow("lb", "w1", side=("r", "l"))
    d.arrow("lb", "w2", side=("r", "l"))
    d.arrow("w1", "kv", "identity", side=("r", "l"), dashed=True)
    d.arrow("w2", "st", "identity", side=("r", "l"), dashed=True)
    d.arrow("w2", "nat", side=("b", "t"))
    d.write()


def cyclecloud():
    d = D("cyclecloud", 980, 430, "Azure CycleCloud environment")
    d.box("you", 20, 70, 150, 60, "You", "browser · SSH", "you")
    d.group(210, 30, 750, 380, "rg-cyclecloud  ·  vnet-cyclecloud  ·  10.50.0.0/16", "app")
    d.box("bas", 240, 70, 160, 60, "Azure Bastion", "tunnel 443 · SSH", "azure")
    d.box("cc", 470, 70, 200, 60, "CycleCloud server", "no public IP", "app")
    d.box("id", 750, 70, 190, 60, "id-cyclecloud", "Orchestrator role", "warn")
    d.box("nodes", 470, 200, 200, 60, "Cluster nodes", "created by CycleCloud", "go")
    d.store("lock", 750, 190, 190, 76, "Locker storage", "private endpoint", "store")
    d.box("nat", 470, 320, 200, 56, "NAT gateway", "fixed outbound IP", "go")
    d.box("law", 240, 320, 170, 56, "Log Analytics", "", "muted")
    d.arrow("you", "bas")
    d.arrow("bas", "cc", "443 / 22")
    d.arrow("cc", "id", "runs as", dashed=True)
    d.arrow("cc", "nodes", "creates", side=("b", "t"))
    d.arrow("nodes", "lock", "locker", side=("r", "l"))
    d.arrow("nodes", "nat", side=("b", "t"))
    d.write()


def guardrails():
    d = D("guardrails", 980, 300, "Where company rules are checked")
    d.group(20, 30, 610, 200, "In Rubix: while it's still a drawing", "rules")
    d.box("draw", 45, 95, 150, 64, "Draw", "the architect", "you")
    d.box("rev", 240, 95, 170, 64, "Review", "your rules, every edit", "rules")
    d.box("dep", 455, 95, 150, 64, "Plan · Deploy", "stopped on an error", "warn")
    d.arrow("draw", "rev")
    d.arrow("rev", "dep")
    d.group(680, 30, 280, 200, "In Azure: whatever tool is used", "azure")
    d.box("pol", 725, 95, 190, 64, "Azure Policy", "refuses what breaks it", "azure")
    d.arrow("dep", "pol")
    d.note(45, 200, "Early, with a reason and a way to fix it")
    d.note(705, 200, "Always, for the portal and scripts too")
    d.note(20, 270, "Write the important rules in both: Rubix explains them, Azure enforces them.")
    d.write()


def clouds():
    d = D("clouds", 980, 330, "One design, a compiler for each cloud")
    d.box("draw", 20, 125, 170, 72, "Your diagram", "boxes and connections", "you")
    d.box("ir", 250, 125, 190, 72, "Rubix's own model", "what you want, not code", "app")
    d.box("chk", 250, 235, 190, 64, "Rules · network · cost", "read the same model", "rules")
    d.arrow("draw", "ir")
    d.arrow("ir", "chk", side=("b", "t"), both=True)
    d.box("az", 540, 30, 190, 64, "Azure compiler", "today", "azure")
    d.box("aws", 540, 129, 190, 64, "AWS compiler", "next", "muted")
    d.box("gcp", 540, 228, 190, 64, "Google Cloud compiler", "later", "muted")
    d.arrow("ir", "az", side=("r", "l"), via=[(490, 161), (490, 62)])
    d.arrow("ir", "aws", dashed=True)
    d.arrow("ir", "gcp", side=("r", "l"), via=[(490, 161), (490, 260)], dashed=True)
    d.box("tf", 810, 125, 150, 72, "OpenTofu", "deploys it", "engine")
    d.arrow("az", "tf", side=("r", "l"), via=[(770, 62), (770, 161)])
    d.arrow("aws", "tf", dashed=True)
    d.arrow("gcp", "tf", side=("r", "l"), via=[(770, 260), (770, 161)], dashed=True)
    d.write()


DIAGRAMS = [guardrails, clouds, architecture, edit_loop, compile_pipeline, deploy_run, production, terminal, rule_packs, rule_anatomy, state, secure_hpc, small_business, cyclecloud]

if __name__ == "__main__":
    for f in DIAGRAMS:
        f()
    print(f"wrote {2 * len(DIAGRAMS)} SVGs to {os.path.normpath(OUT)}", file=sys.stderr)
