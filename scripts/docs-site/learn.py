"""Draws the Learn pages from the lessons in docs/learn (a MkDocs hook).

Each lesson is a Markdown file: its `lesson:` front matter says where it belongs, and the
text is the written steps. This adds the rest: the map of lessons on the Learn page, and on
each lesson its player, the path of lessons beside it, and what comes next.

A lesson's film shows only when there is one, so a lesson can be published before it's
filmed. Films (`04-catch-problems.mp4`, and its captions as `.vtt`) are files on the GitHub
release tagged `training`; they're copied into the site when it's built, so they play in the
page. Set RUBIX_TRAINING_DIR to a folder of films to try them before publishing.
"""
from __future__ import annotations

import html
import json
import logging
import os
import pathlib
import re
import shutil
import urllib.error
import urllib.request

from mkdocs.utils.meta import get_data

ROOT = pathlib.Path(__file__).resolve().parents[2]
API = "https://api.github.com/repos/c-demone/rubix/releases/tags/training"
FILM = re.compile(r"^(\d\d)-[a-z0-9-]+\.(mp4|vtt)$")
log = logging.getLogger("mkdocs.hooks.learn")

# Tracks on the map, left to right: name, what it's for, colour (a .rx-dl__node class).
TRACKS = {"design": ("draw it", "network"), "check": ("trust it", "ir"), "run": ("deploy it", "storage")}
PLAY = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5v14l11-7z"/></svg>'
FULL = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5"/></svg>'


class Lesson:
    def __init__(self, src: str, text: str):
        body, meta = get_data(text)
        m = meta["lesson"]
        self.n: int = m["number"]
        self.track: str = m["track"]  # "start" is the first one, above the tracks
        self.about: str = m["about"]
        self.card: str = m.get("card", self.about)
        self.alt: str = m["picture"]
        self.files: list[str] = m.get("files", [])  # practice files, from the repo's root
        self.read: dict[str, str] = m.get("read", {})
        self.title: str = re.search(r"^# (.+)$", body, re.M)[1]
        self.src = src
        self.slug = pathlib.PurePosixPath(src).stem
        if self.track != "start" and self.track not in TRACKS:
            raise ValueError(f"{src}: no track {self.track!r}")

    @property
    def colour(self) -> str:
        return "compute" if self.track == "start" else TRACKS[self.track][1]


def load(docs: pathlib.Path) -> list[Lesson]:
    found = [Lesson(f"learn/{p.name}", p.read_text(encoding="utf-8")) for p in (docs / "learn").glob("*.md") if p.name != "index.md"]
    found.sort(key=lambda x: x.n)
    if [x.n for x in found] != list(range(1, len(found) + 1)):
        raise ValueError(f"lessons aren't numbered 1 to {len(found)}")
    return found


# ── Films ───────────────────────────────────────────────────────────────────

def films() -> dict[str, str]:
    """File name -> where to copy it from: a path or an address."""
    if folder := os.environ.get("RUBIX_TRAINING_DIR"):
        return {p.name: str(p) for p in sorted(pathlib.Path(folder).rglob("*")) if FILM.match(p.name)}
    req = urllib.request.Request(API, headers={"Accept": "application/vnd.github+json", "User-Agent": "rubix-docs"})
    if token := os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN"):
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=20) as res:
            release = json.load(res)
    except urllib.error.HTTPError as e:
        if e.code == 404:  # nothing published yet
            return {}
        raise
    return {a["name"]: a["browser_download_url"] for a in release["assets"] if FILM.match(a["name"]) and a.get("state", "uploaded") == "uploaded"}


def film_for(lesson: Lesson, names) -> tuple[str | None, str | None]:
    mine = sorted(n for n in names if n.startswith(f"{lesson.n:02}-"))
    return next((n for n in mine if n.endswith(".mp4")), None), next((n for n in mine if n.endswith(".vtt")), None)


def copy(src: str, dest: pathlib.Path) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    if not src.startswith("https://"):
        shutil.copyfile(src, dest)
        return
    with urllib.request.urlopen(urllib.request.Request(src, headers={"User-Agent": "rubix-docs"}), timeout=120) as res, dest.open("wb") as f:
        shutil.copyfileobj(res, f)


# ── Pages ───────────────────────────────────────────────────────────────────

def number(x: Lesson) -> str:
    return f'<span class="rx-learn__n">{x.n}</span>'


def stop(x: Lesson) -> str:
    return (f'<a class="rx-dl__node {x.colour} rx-learn__stop" href="{x.slug}/">{number(x)}'
            f"<span><b>{html.escape(x.title)}</b>{html.escape(x.card)}</span></a>")


def map_html(lessons: list[Lesson]) -> str:
    first = lessons[0]
    out = [
        '<div class="rx-dl rx-learn"><div class="rx-dl__group">',
        '<div class="rx-dl__label"><b>lessons</b> then pick a track</div>',
        f'<a class="rx-dl__node compute rx-learn__first" href="{first.slug}/"><img src="../assets/learn/{first.n:02}.webp" alt="{html.escape(first.alt)}" width="1440" height="810">'
        f"<span><small>{first.n} · start here</small><b>{html.escape(first.title)}</b>{html.escape(first.card)}</span></a>",
        '<div class="rx-dl__trunk"></div><div class="rx-dl__platforms">',
    ]
    for name, (about, colour) in TRACKS.items():
        mine = [x for x in lessons if x.track == name]
        out += [f'<div class="rx-dl__col"><div class="rx-dl__group inner {colour}"><div class="rx-dl__label"><b>{name}</b> {about}</div>',
                '<div class="rx-learn__line"></div>'.join(map(stop, mine)), "</div></div>"]
    return "\n".join([*out, "</div></div></div>"])


def player(x: Lesson, video: str | None, captions: str | None) -> str:
    title, picture = html.escape(x.title, quote=True), f"../../assets/learn/{x.n:02}.webp"
    if not video:
        return f'<img src="{picture}" alt="{html.escape(x.alt)}" width="1440" height="810">'
    track = f'<track kind="captions" srclang="en" label="English" src="../films/{captions}">' if captions else ""
    return (f'<video controls playsinline preload="metadata" poster="{picture}" aria-label="Lesson {x.n}: {title}"><source src="../films/{video}" type="video/mp4">{track}</video>'
            f'<button type="button" class="rx-learn__play" aria-label="Play the lesson" hidden>{PLAY}</button>')


def lesson_md(x: Lesson, lessons: list[Lesson], names, markdown: str) -> str:
    video, captions = film_for(x, names)
    title, _, body = markdown.partition(f"# {x.title}\n")
    path = "".join(f'<li><a class="{y.colour}" href="../{y.slug}/"{" aria-current=page" if y is x else ""}>{number(y)}<span>{html.escape(y.title)}</span></a></li>' for y in lessons)
    buttons = f'<button type="button" class="rx-dl__btn" data-rx-full hidden><span>Full screen</span>{FULL}</button>' if video else ""
    files = "".join(f'<a class="rx-dl__btn{" alt" if i or video else ""}" href="../practice/{pathlib.PurePosixPath(f).name}" download><span>'
                    f'{"Practice diagram" if f.endswith(".rbx") else "Finished rule"}</span><small>{pathlib.PurePosixPath(f).suffix}</small></a>' for i, f in enumerate(x.files))
    after = lessons[x.n] if x.n < len(lessons) else None
    aside = [f'<a class="rx-dl__node {after.colour} rx-learn__next" href="../{after.slug}/"><span><small>next · {after.n}</small><b>{html.escape(after.title)}</b></span></a>' if after
             else '<a class="rx-dl__node compute rx-learn__next" href="../"><span><small>that\'s all of them</small><b>Back to the lessons</b></span></a>']
    read = "\n".join(f"- [{k}](../{v})" for k, v in x.read.items())
    return "\n".join([
        f"{title}# {x.title}", "", x.about, "",
        '<div class="rx-dl rx-learn"><div class="rx-dl__group">',
        '<div class="rx-dl__label"><b>lessons</b> pick one on the path</div><div class="rx-learn__b">',
        f'<div class="rx-dl__node {x.colour} rx-learn__player"><div class="rx-learn__screen">{player(x, video, captions)}</div>',
        f'<div class="rx-learn__bar">{buttons}{files}</div></div>' if buttons or files else "</div>",
        f'<ol class="rx-learn__path" aria-label="All lessons">{path}</ol>',
        "</div></div></div>", "",
        '<div class="rx-learn__read" markdown>', '<div class="rx-learn__steps" markdown>', "", body.strip(), "", "</div>",
        '<div class="rx-learn__aside" markdown>', '<div class="rx-dl rx-learn">' + "".join(aside) + "</div>", "", "**Read more**", "", read, "", "</div>", "</div>", ""])


# ── MkDocs ──────────────────────────────────────────────────────────────────

_lessons: list[Lesson] = []
_films: dict[str, str] = {}


def on_pre_build(config, **_):
    global _lessons, _films
    _lessons = load(pathlib.Path(config["docs_dir"]))
    try:
        _films = films()
    except (OSError, ValueError, KeyError) as e:
        _films = {}
        log.warning("learn: the lessons have no films: %s", e)


def on_page_markdown(markdown: str, page, **_):
    if page.file.src_uri == "learn/index.md":
        return markdown.replace("<!-- rubix:lessons -->", map_html(_lessons))
    for x in _lessons:
        if x.src == page.file.src_uri:
            return lesson_md(x, _lessons, _films, markdown)
    return None


def on_post_build(config, **_):
    site = pathlib.Path(config["site_dir"]) / "learn"
    for x in _lessons:
        for f in x.files:
            copy(str(ROOT / f), site / "practice" / pathlib.PurePosixPath(f).name)
        for name in film_for(x, _films):
            if name:
                copy(_films[name], site / "films" / name)
