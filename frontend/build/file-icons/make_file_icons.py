"""
Draws the .rbx document icons from the app icon (build/icon.png).

    python3 build/file-icons/make_file_icons.py      # from frontend/

Writes, in build/file-icons/:
  rbx-light.png, rbx-light-small.png   option A (in use): light page, "RBX" label
  rbx-dark.png,  rbx-dark-small.png    option B (kept for later): dark page, ".rbx"
and the files the installers use, made from option A:
  build/rbx.icns   macOS document icon
  build/rbx.ico    Windows document icon
The -small variants drop the label and enlarge the hexagon: at 16-32 px a label
is unreadable, so those sizes use them.

Needs Pillow and the Inter font (falls back to DejaVu Sans).
"""
import os
from pathlib import Path
from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont

HERE = Path(__file__).resolve().parent
BUILD = HERE.parent
S = 1024

def font(weight: str) -> str:
    for p in (f"/usr/share/fonts/opentype/inter/Inter-{weight}.otf", f"/Library/Fonts/Inter-{weight}.otf",
              os.path.expanduser(f"~/Library/Fonts/Inter-{weight}.otf"), "C:/Windows/Fonts/Inter-" + weight + ".ttf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"):
        if os.path.exists(p):
            return p
    raise SystemExit("Install the Inter font (or DejaVu Sans) to draw the labels.")

BOLD, SEMI = font("Bold"), font("SemiBold")

# The hexagon from the app icon.
src = Image.open(BUILD / "icon.png").convert("RGBA").resize((1024, 1024), Image.LANCZOS)
hexpts = [(512, 236), (752, 374), (752, 650), (512, 789), (272, 650), (272, 374)]
m = Image.new("L", src.size, 0)
ImageDraw.Draw(m).polygon(hexpts, fill=255)
logo = Image.new("RGBA", src.size, (0, 0, 0, 0))
logo.paste(src, (0, 0), m)
logo = logo.crop((272, 236, 753, 790))  # 481 x 554


def page(fill, border, fold_fill, grad=None):
    """A document page with a folded top-right corner, on a transparent canvas."""
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    x0, y0, x1, y1, r, f = 190, 70, 834, 954, 48, 190
    sh = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle((x0 + 6, y0 + 18, x1 + 6, y1 + 22), r, fill=(0, 0, 0, 90))
    im.alpha_composite(sh.filter(ImageFilter.GaussianBlur(18)))
    mask = Image.new("L", (S, S), 0)
    md = ImageDraw.Draw(mask)
    md.rounded_rectangle((x0, y0, x1, y1), r, fill=255)
    md.polygon([(x1 - f, y0 - 2), (x1 + 2, y0 - 2), (x1 + 2, y0 + f)], fill=0)
    layer = Image.new("RGBA", (S, S), fill)
    if grad:
        top, bot = grad
        g = Image.new("RGBA", (1, S))
        for y in range(S):
            t = y / S
            g.putpixel((0, y), tuple(int(top[i] * (1 - t) + bot[i] * t) for i in range(3)) + (255,))
        layer = g.resize((S, S))
    im.paste(layer, (0, 0), mask)
    ol = Image.new("L", (S, S), 0)
    od = ImageDraw.Draw(ol)
    od.rounded_rectangle((x0, y0, x1, y1), r, outline=255, width=6)
    od.polygon([(x1 - f, y0 - 4), (x1 + 4, y0 - 4), (x1 + 4, y0 + f)], fill=0)
    im.paste(Image.new("RGBA", (S, S), border), (0, 0), ol)
    d = ImageDraw.Draw(im)
    d.line([(x1 - f, y0), (x1, y0 + f)], fill=border, width=6)
    d.polygon([(x1 - f, y0), (x1 - f, y0 + f - r // 2), (x1 - f + r // 2, y0 + f), (x1, y0 + f)], fill=fold_fill)
    d.line([(x1 - f, y0), (x1 - f, y0 + f - r // 2)], fill=border, width=6)
    d.line([(x1 - f + r // 2, y0 + f), (x1, y0 + f)], fill=border, width=6)
    d.arc((x1 - f, y0 + f - r, x1 - f + r, y0 + f), 90, 180, fill=border, width=6)
    return im


def put_logo(im, size, cy):
    h = int(size * 554 / 481)
    im.alpha_composite(logo.resize((size, h), Image.LANCZOS), (512 - size // 2, cy - h // 2))


def label(im, text, cy, fg, bg=None, size=120, f=BOLD):
    d = ImageDraw.Draw(im)
    fnt = ImageFont.truetype(f, size)
    l, t, r, b = d.textbbox((0, 0), text, font=fnt)
    w, h = r - l, b - t
    if bg:
        d.rounded_rectangle((512 - w // 2 - 44, cy - h // 2 - 26, 512 + w // 2 + 44, cy + h // 2 + 26), 34, fill=bg)
    d.text((512 - w // 2 - l, cy - h // 2 - t), text, font=fnt, fill=fg)


LIGHT = dict(fill=(247, 248, 250, 255), border=(196, 201, 210, 255), fold_fill=(226, 230, 236, 255))
DARK = dict(fill=(20, 27, 38, 255), border=(52, 64, 82, 255), fold_fill=(40, 50, 66, 255), grad=((27, 35, 50), (12, 16, 24)))

light = page(**LIGHT); put_logo(light, 380, 430); label(light, "RBX", 790, (255, 255, 255, 255), (22, 32, 46, 255), 118)
light_small = page(**LIGHT); put_logo(light_small, 520, 520)
dark = page(**DARK); put_logo(dark, 400, 440); label(dark, ".rbx", 790, (226, 232, 240, 255), None, 132, SEMI)
dark_small = page(**DARK); put_logo(dark_small, 520, 520)

for name, im in (("rbx-light", light), ("rbx-light-small", light_small), ("rbx-dark", dark), ("rbx-dark-small", dark_small)):
    im.save(HERE / f"{name}.png")

def sized(px: int) -> Image.Image:
    """Option A at one size: the plain small variant up to 32 px, the labelled one above."""
    return (light_small if px <= 32 else light).resize((px, px), Image.LANCZOS)

# Windows: one .ico with every size Explorer asks for.
ico_sizes = [16, 24, 32, 48, 64, 128, 256]
sized(256).save(BUILD / "rbx.ico", sizes=[(s, s) for s in ico_sizes], append_images=[sized(s) for s in ico_sizes[:-1]])
# macOS: .icns from 16 to 1024 px.
icns_sizes = [16, 32, 64, 128, 256, 512, 1024]
sized(1024).save(BUILD / "rbx.icns", append_images=[sized(s) for s in icns_sizes[:-1]])
print("wrote", ", ".join(p.name for p in sorted(HERE.glob("rbx-*.png"))), "+ build/rbx.ico, build/rbx.icns")
