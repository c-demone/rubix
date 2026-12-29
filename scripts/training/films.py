#!/usr/bin/env python3
"""Prints which films to make, as JSON, for the "Film the lessons" workflow.

    python3 scripts/training/films.py all        # ["01", …, "demo"]
    python3 scripts/training/films.py "2 05"     # ["02", "05"]
"""
import json
import re
import sys
from pathlib import Path

LESSONS = sorted(p.stem[1:] for p in (Path(__file__).resolve().parent / "lessons").glob("l[0-9][0-9].py"))


def pick(what: str) -> list[str]:
    films = [*LESSONS, "demo"]
    words = [w.zfill(2) if w.isdigit() else w for w in re.split(r"[\s,]+", what.strip().lower()) if w]
    if words == ["all"]:
        return films
    if not words or (unknown := [w for w in words if w not in films]):
        raise ValueError(f"no film called {', '.join(unknown)}" if words else "say which films")
    return [f for f in films if f in words]


if __name__ == "__main__":
    try:
        print(json.dumps(pick(" ".join(sys.argv[1:]))))
    except ValueError as e:
        sys.exit(f"{e}. Use all, demo, or numbers from {LESSONS[0]} to {LESSONS[-1]}.")
