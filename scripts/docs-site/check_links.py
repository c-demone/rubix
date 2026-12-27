#!/usr/bin/env python3
"""Checks that every download link on the built site answers.

    mkdocs build --strict && python3 scripts/docs-site/check_links.py site

Fails if the Download page has no installer links, or if any release file it or the All
versions page links to can't be fetched.
"""
import concurrent.futures
import pathlib
import re
import sys
import time
import urllib.error
import urllib.request

FILE = re.compile(r'href="?(https://github\.com/c-demone/rubix/releases/download/[^"\s>]+)')
NEEDED = (".dmg", ".exe", ".AppImage", ".deb", "SHA256SUMS.txt")


def links(page: pathlib.Path) -> set[str]:
    return set(FILE.findall(page.read_text(encoding="utf-8")))


def problem(url: str) -> str | None:
    err = ""
    for wait in (0, 2, 5):  # GitHub's file host is briefly unavailable now and then
        time.sleep(wait)
        try:
            with urllib.request.urlopen(urllib.request.Request(url, method="HEAD"), timeout=20):
                return None
        except (urllib.error.URLError, TimeoutError) as e:
            err = str(e)
            if isinstance(e, urllib.error.HTTPError) and e.code == 404:
                break
    return f"{url}: {err}"


def main(site: str) -> int:
    root = pathlib.Path(site)
    current = links(root / "download" / "index.html")
    problems = [f"the Download page has no {end} link" for end in NEEDED if not any(u.endswith(end) for u in current)]
    every = sorted(current | links(root / "versions" / "index.html"))
    with concurrent.futures.ThreadPoolExecutor(8) as pool:
        problems += [p for p in pool.map(problem, every) if p]
    for p in problems:
        print(f"::error::{p}")
    print(f"{len(every)} download links checked, {len(problems)} problems")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1] if len(sys.argv) > 1 else "site"))
