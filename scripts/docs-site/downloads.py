"""Fills the Download and All versions pages from GitHub Releases (a MkDocs hook).

docs/download.md and docs/versions.md hold a marked block each; its contents (a plain
link, for anyone reading the Markdown on GitHub) are replaced here with the real
installers, sizes and dates. Nothing in the docs names a version, so the links are
right for whichever release is newest when the site is built: release.yml rebuilds the
site after each release, and docs.yml does it daily in case a release was edited.

Releases come from the GitHub API (GH_TOKEN or GITHUB_TOKEN, if set, avoids its rate
limit), or from a file named in RUBIX_RELEASES_JSON. If they can't be read, the plain
link stays and MkDocs warns, which `mkdocs build --strict` (CI) turns into a failure, so
a page without downloads is never published over a good one.
"""
from __future__ import annotations

import datetime
import html
import json
import logging
import os
import re
import urllib.request

REPO = "c-demone/rubix"
API = f"https://api.github.com/repos/{REPO}/releases?per_page=100"
WEB = f"https://github.com/{REPO}"
log = logging.getLogger("mkdocs.hooks.downloads")

# What each release must hold before the page offers it: kind -> end of the file name.
INSTALLERS = {
    "mac": "-mac-arm64.dmg",
    "win": "-win-x64.exe",
    "appimage": "-linux-x86_64.AppImage",
    "deb": "-linux-amd64.deb",
}
CHECKSUMS = "SHA256SUMS.txt"
RUBIXD = {"macOS": "-mac-arm64.tar.gz", "Windows": "-win-x86_64.zip", "Linux": "-linux-x86_64.tar.gz"}
NBSP = "\u00a0"  # keeps a date on one line


class Release:
    def __init__(self, raw: dict):
        self.tag: str = raw["tag_name"]
        self.prerelease: bool = raw["prerelease"]
        self.date = datetime.date.fromisoformat((raw["published_at"] or raw["created_at"])[:10])
        self.url: str = raw["html_url"]
        self.files = {a["name"]: a for a in raw["assets"] if a.get("state", "uploaded") == "uploaded"}

    def find(self, end: str) -> dict | None:
        return next((a for n, a in sorted(self.files.items()) if n.endswith(end)), None)

    @property
    def complete(self) -> bool:
        return CHECKSUMS in self.files and all(self.find(e) for e in INSTALLERS.values())

    @property
    def day(self) -> str:
        return f"{self.date.day} {self.date:%b %Y}"


def version_key(tag: str) -> tuple:
    """Semver order: 0.10.0 after 0.9.0, and a pre-release before its release."""
    core, _, pre = tag.lstrip("v").partition("-")
    nums = tuple(int(n) for n in re.findall(r"\d+", core))
    parts = tuple((0, int(p), "") if p.isdigit() else (1, 0, p) for p in pre.split(".")) if pre else ()
    return nums, not pre, parts


def parse(raw: list[dict]) -> list[Release]:
    """Published releases of Rubix, newest version first. (`training` holds the Learn pages' films.)"""
    return sorted((Release(r) for r in raw if not r["draft"] and re.match(r"v\d", r["tag_name"])), key=lambda r: version_key(r.tag), reverse=True)


def latest(releases: list[Release]) -> Release | None:
    """The newest full release with every installer. Pre-releases are never the default."""
    for r in releases:
        if r.prerelease:
            continue
        if r.complete:
            return r
        log.info("downloads: %s is missing files, so the page offers an older release", r.tag)
    return None


def fetch() -> list[dict]:
    if path := os.environ.get("RUBIX_RELEASES_JSON"):
        with open(path, encoding="utf-8") as f:
            return json.load(f)
    req = urllib.request.Request(API, headers={"Accept": "application/vnd.github+json", "User-Agent": "rubix-docs"})
    if token := os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN"):
        req.add_header("Authorization", f"Bearer {token}")
    with urllib.request.urlopen(req, timeout=20) as res:
        return json.load(res)


def size(asset: dict) -> str:
    return f"{max(1, round(asset['size'] / 1024 / 1024))} MB"


# ── The Download page: the release drawn as a Rubix diagram ─────────────────

GLYPHS = {
    "pc": '<rect x="3" y="4.5" width="18" height="12" rx="2"/><path d="M9 20h6M12 16.5V20"/>',
    "code": '<path d="M8.5 7.5 4 12l4.5 4.5M15.5 7.5 20 12l-4.5 4.5"/>',
    "book": '<path d="M12 6.5C10 5 7 4.8 4 5.2v13c3-.4 6-.2 8 1.3 2-1.5 5-1.7 8-1.3v-13c-3-.4-6-.2-8 1.3zM12 6.5v13"/>',
    "server": '<rect x="4" y="4.5" width="16" height="6" rx="1.6"/><rect x="4" y="13.5" width="16" height="6" rx="1.6"/><path d="M7.5 7.5h.01M7.5 16.5h.01"/>',
    "shield": '<path d="M12 3.5 5 6v5.5c0 4.3 2.9 7.4 7 9 4.1-1.6 7-4.7 7-9V6zM9 11.8l2.2 2.2L15 10"/>',
    "note": '<path d="M6 3.5h8.5L18.5 8v12.5H6zM9 11.5h6M9 15.5h6"/>',
    "history": '<path d="M4.5 12a7.5 7.5 0 1 0 2.4-5.5L4.5 8.7M4.5 4.5v4.2h4.2M12 8v4.3l2.8 1.7"/>',
}


def glyph(name: str) -> str:
    return f'<span class="rx-dl__icon"><svg viewBox="0 0 24 24" aria-hidden="true">{GLYPHS[name]}</svg></span>'


def button(asset: dict, label: str, main: bool = True) -> str:
    return (f'<a class="rx-dl__btn{"" if main else " alt"}" href="{html.escape(asset["browser_download_url"])}">'
            f"<span>{label}</span><small>{size(asset)}</small></a>")


def platform(key: str, name: str, chip: str, buttons: str) -> str:
    return (f'<div class="rx-dl__col"><article class="rx-dl__node compute" data-platform="{key}">'
            f'<div class="rx-dl__head"><div><h3>{name}</h3><code>{chip}</code></div>{glyph("pc")}</div>'
            f'<div class="rx-dl__btns">{buttons}</div></article></div>')


def small(href: str, name: str, sub: str, icon: str, kind: str) -> str:
    return (f'<a class="rx-dl__node {kind} small" href="{html.escape(href)}"><span><b>{name}</b>{sub}</span>{glyph(icon)}</a>')


def rubixd(r: Release) -> str:
    """The backend on its own: a card with a download for each system."""
    found = [(name, r.find(f"rubixd-{r.tag}{end}")) for name, end in RUBIXD.items()]
    links = f"{NBSP}· ".join(f'<a href="{html.escape(a["browser_download_url"])}">{name}</a>' for name, a in found if a)
    if not links:
        return ""
    return f'<div class="rx-dl__node network small"><span><b>rubixd</b>{links}</span>{glyph("server")}</div>'


def booklets(r: Release) -> list[str]:
    """A card for each PDF guide, once a release has them."""
    return [small(href, n.capitalize(), f"PDF, {size(r.find(href.rsplit('/', 1)[1]))}", "book", "data") for n, href in guides(r)]


def guides(r: Release) -> list[tuple[str, str]]:
    """The PDF booklets a release has: (name, link)."""
    v = r.tag[1:]
    found = ((n, r.find(f)) for n, f in (("user guide", f"user-guide-{v}.pdf"), ("developer guide", f"developer-guide-{v}.pdf")))
    return [(n, a["browser_download_url"]) for n, a in found if a]


def guides_html(releases: list[Release]) -> str | None:
    """The Learn page's line about the booklets, from the newest release that has them."""
    for r in releases:
        if found := guides(r):
            links = " and the ".join(f'<a href="{html.escape(href)}">{n}</a>' for n, href in found)
            return f'<p class="rx-dl__pdfs">Prefer to read? Get the {links} as PDF booklets ({r.tag}).</p>'
    return None


def download_html(r: Release) -> str:
    f = {k: r.find(e) for k, e in INSTALLERS.items()}
    out = [
        '<div class="rx-dl">',
        '<p class="rx-dl__first" data-rx-detect hidden><a class="md-button md-button--primary" href="#platforms">Download</a></p>',
        f'<p class="rx-dl__meta">{r.tag} · {r.day}</p>',
        '<div class="rx-dl__group" id="platforms">',
        f'<div class="rx-dl__label"><b>rubix</b> {r.tag}</div>',
        f'<div class="rx-dl__src">{small(f"{WEB}/tree/{r.tag}", "Source code", "GitHub, AGPL-3.0", "code", "ir")}</div>',
        '<div class="rx-dl__trunk"><span>built in CI</span></div>',
        '<div class="rx-dl__platforms">',
        platform("mac", "macOS", "Apple silicon", button(f["mac"], "Download .dmg")),
        platform("win", "Windows", "64-bit, x64", button(f["win"], "Download .exe")),
        platform("linux", "Linux", "64-bit, x64", button(f["appimage"], "AppImage") + button(f["deb"], ".deb", False)),
        "</div>",
        '<div class="rx-dl__group inner"><div class="rx-dl__label"><b>also</b> in this release</div><div class="rx-dl__also">',
        *booklets(r),
        small("../", "Documentation", "On this site", "book", "data"),
        small(r.files[CHECKSUMS]["browser_download_url"], "Checksums", "SHA-256, every file", "shield", "ir"),
        rubixd(r),
        small(r.url, "Release notes", "What changed", "note", "storage"),
        small("../versions/", "Older versions", "Every release", "history", "compute"),
        "</div></div></div>",
        "</div>",
    ]
    return "\n".join(x for x in out if x)


# ── The All versions page ───────────────────────────────────────────────────

def versions_md(releases: list[Release]) -> str:
    newest = latest(releases)
    rows = ["| Version | Date | macOS | Windows | Linux | Guides (PDF) | |", "|---|---|---|---|---|---|---|"]
    for r in releases:
        def link(kind: str, label: str) -> str:
            a = r.find(INSTALLERS[kind])
            return f"[{label}]({a['browser_download_url']})" if a else ""
        linux = " · ".join(x for x in (link("appimage", "AppImage"), link("deb", ".deb")) if x)
        tag = f"**{r.tag}**" + (" (latest)" if r is newest else " (pre-release)" if r.prerelease else "")
        pdfs = " · ".join(f"[{n.split()[0].capitalize()}]({href})" for n, href in guides(r))
        rows.append(f"| {tag} | {r.day.replace(" ", NBSP)} | {link('mac', '.dmg')} | {link('win', '.exe')} | {linux} | {pdfs} | [Notes and checksums]({r.url}) |")
    return "\n".join(rows)


# ── MkDocs ──────────────────────────────────────────────────────────────────

PAGES = {"download.md": "download", "versions.md": "versions", "learn/index.md": "guides"}
_cache: list[Release] | None = None


def fill(markdown: str, name: str, content: str) -> str:
    pattern = rf"<!-- rubix:{name} -->.*?<!-- /rubix:{name} -->"
    new, n = re.subn(pattern, lambda _: content, markdown, flags=re.S)
    if n != 1:
        raise ValueError(f"expected one rubix:{name} block, found {n}")
    return new


def on_pre_build(config, **_):
    global _cache
    _cache = None  # `mkdocs serve` rebuilds in one process


def on_page_markdown(markdown: str, page, config, files, **_):
    global _cache
    name = PAGES.get(page.file.src_uri)
    if not name:
        return None
    try:
        if _cache is None:
            _cache = parse(fetch())
        newest = latest(_cache)
        if not newest:
            raise ValueError("no release has every installer")
    except (OSError, ValueError, KeyError) as e:
        log.warning("downloads: %s keeps its plain link: %s", page.file.src_uri, e)
        return None
    content = {"download": lambda: download_html(newest), "versions": lambda: versions_md(_cache), "guides": lambda: guides_html(_cache)}[name]()
    return fill(markdown, name, content) if content else None
