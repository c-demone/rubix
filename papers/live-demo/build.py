#!/usr/bin/env python3
"""Typesets the live demo's run sheet: papers/live-demo/dist/rubix-live-demo-run-sheet.pdf (pip install typst)."""
from pathlib import Path

import typst

HERE = Path(__file__).resolve().parent
out = HERE / "dist" / "rubix-live-demo-run-sheet.pdf"
out.parent.mkdir(exist_ok=True)
typst.compile(HERE / "run-sheet.typ", output=out, root=HERE.parents[1], font_paths=[HERE.parent / "handbook" / "fonts"])
print(out)
