"""Build Pipal Root artwork. See BRAND.md for the offline build and font provenance."""

import argparse
import hashlib
import json
import re
import subprocess
import xml.etree.ElementTree as ET
from functools import cache
from pathlib import Path
from xml.sax.saxutils import escape

# Mark master. Each open curve goes from the right lip down around the root
# and back to the left lip. All icons, knockouts and compositions use these
# two cuts. Coordinates extend above the tile to keep the entry open.
DISPLAY = """M48.3 12.6
C47.8 22.3 49 29 54.2 32.8 C59.8 36.8 66.6 35.8 72.4 38.1
C77.5 40 80.5 44.6 83.4 48.2 C78.7 45.9 75.9 42.9 71.3 42
Q66.2 40.9 67.5 43.7 C68.7 47.2 71.4 51.6 71.1 57.4
C69.3 52.9 65.8 50.1 63.4 46.1 C61.1 42.1 58.4 40.8 55.9 40.3
Q54.1 39.9 54.8 42.3 C57 48.8 55.1 54.9 58.9 58.9
C63 63.3 70.2 65.3 72.5 73 C68.6 68.5 62 66.9 57.6 63.8
Q55.7 62.5 54.4 65.5 C51.3 72.8 44.6 78 43.4 84.8
C42.3 77.7 46.4 71.2 48.6 64.6 C50.9 58 49.6 53.4 47 48.5
Q45.9 46.5 44 48.4 C40.6 51.7 39.3 56.4 35.4 60.6
C30.7 65.8 30.3 72.5 27.7 76.3 C28.2 69.3 27.7 65.7 29.8 60.6
Q30.7 58.5 28.2 59.2 C24.2 60.5 20.4 61.3 16.7 65
C19.3 58.6 24.8 56.5 29.6 53.3 C34.6 49.7 34.5 45.2 39.3 39.7
C42.1 36.3 41.4 34.6 38.9 30.3 C35.3 23.7 34.7 19.6 34.2 12.7"""
SMALL = """M50 -4 C49 9.7 51.3 20.1 59.7 25.2 C68 30.4 77.8 26.6 85.5 33.2
C89.3 35.7 91.1 40.6 92.8 45 C84.9 43.3 76.8 40.6 69.8 39.8
Q64 38.7 65 44.7 C67.5 55.4 61.9 65.8 55.8 73.9
C51.9 82.3 46.9 87.1 43 92 C40.1 83.4 44.3 74.2 48.8 64.3
C51.7 57.7 51.2 52.3 47.9 48.1 Q45.8 45.4 43.3 49
C36.5 62.6 22.9 65.9 10.6 72.7 C13.3 60.5 25 53.1 31.5 45.2
C38.9 34.9 41 29.9 36.5 21.3 C33.4 14.8 31.5 6.5 30.1 -4"""

DISPLAY_PLACEMENT = (-10, -17.8, 1.22)
RADIUS = 21
PALETTE = {
    "leaf-900": "#24392b",
    "leaf-700": "#375641",
    "leaf-500": "#5f7f64",
    "leaf-300": "#87a989",
    "leaf-100": "#e3ede3",
    "paper": "#faf7f0",
    "ink": "#1e2320",
    "ink-soft": "#4b544d",
    "earth": "#1b2a20",
    "earth-raised": "#233529",
    "earth-ink": "#ece7db",
    "earth-ink-soft": "#b9c2b4",
    "earth-accent": "#a6ccab",
    "wood-on-earth": "#a6c5a5",
    "leaf-on-earth": "#789b7d",
}

# Only fixed compositions are outlined. The default build uses their frozen
# paths. These recipes and verified local font files can recreate the paths.
FONTS = {
    "fraunces": (
        "opsz",
        "wght=550,opsz=26.4",
        "7234ed860a9cc83045413c4faee63c960a8f2d1917adcf728119307d56e0d783",
    ),
    "inter": (
        "standard",
        "wght=450,opsz=16",
        "2c295d99e26dcf357d4d01bcf270fd6924b600c9a13dd8c363ef114f4c6976fa",
    ),
    "jetbrains-mono": (
        "wght",
        "wght=450",
        "18be452724bfdc236c074ca94a249a7f41a86752c7d04ab258ce9ed5651f6a7e",
    ),
}
LINES = {
    "name": ("Pipal Root", "fraunces", -0.022),
    "tagline": ("Your machine. Always on.", "inter", 0),
    "social-first": ("An open-source tool for your", "inter", 0),
    "social-second": ("personal Ubuntu development server.", "inter", 0),
    "command": ("$ pipal-root doctor", "jetbrains-mono", 0),
}
SVG = "{http://www.w3.org/2000/svg}"
XLINK = "{http://www.w3.org/1999/xlink}href"


def num(n, digits=4):
    return f"{n:.{digits}f}".rstrip("0").rstrip(".") or "0"


def group(body, x, y, scale):
    return f'<g transform="translate({num(x)} {num(y)}) scale({num(scale)})">{body}</g>'


def rectangle(x, y, w, h, color, radius=0):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{radius}" fill="{PALETTE[color]}"/>'


def filled(d, color):
    return f'<path fill="{PALETTE[color]}" d="{d}"/>'


def contour(d):
    tokens = iter(re.findall(r"[MCQL]|-?\d+(?:\.\d+)?", d))
    if next(tokens) != "M":
        raise ValueError("The root must begin with an absolute moveto.")
    at = float(next(tokens)), float(next(tokens))
    segments = []
    for command in tokens:
        points = tuple(
            (float(next(tokens)), float(next(tokens)))
            for _ in range({"L": 1, "Q": 2, "C": 3}[command])
        )
        segments.append((at, *points))
        at = points[-1]
    return segments


def split(curve, t):
    """De Casteljau subdivision with no change to the underlying curve."""

    def mix(a, b):
        return a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t

    left, right = [], []
    while curve:
        left.append(curve[0])
        right.append(curve[-1])
        curve = tuple(map(mix, curve, curve[1:]))
    return tuple(left), tuple(reversed(right))


def at_rim(curve):
    lo, hi = 0.0, 1.0
    for _ in range(48):
        mid = (lo + hi) / 2
        if split(curve, mid)[0][-1][1] >= 0:
            hi = mid
        else:
            lo = mid
    return split(curve, hi)[1]


def point(p):
    return " ".join(num(n, 5) for n in p)


@cache
def cut_at_rim(small):
    segments = contour(SMALL if small else DISPLAY)
    if not small:
        dx, dy, scale = DISPLAY_PLACEMENT
        segments = [tuple((scale * x + dx, scale * y + dy) for x, y in seg) for seg in segments]
    segments[0] = at_rim(segments[0])
    segments[-1] = tuple(reversed(at_rim(tuple(reversed(segments[-1])))))
    return (
        "M"
        + point(segments[0][0])
        + "".join(
            {2: "L", 3: "Q", 4: "C"}[len(seg)] + " ".join(map(point, seg[1:])) for seg in segments
        )
    )


def core(color, *, small=False, tile=None):
    """Single mark placement, either a transparent knockout or a full tile."""
    if tile is not None:
        if small:
            channel = filled(cut_at_rim(True) + "Z", color)
        else:
            # Preserve the selected app drawing's original curve transform.
            channel = group(filled(" ".join(DISPLAY.split()) + "Z", color), *DISPLAY_PLACEMENT)
            channel = (
                '<svg width="100" height="100" viewBox="0 0 100 100" overflow="hidden">'
                + channel
                + "</svg>"
            )
        return rectangle(0, 0, 100, 100, tile, RADIUS) + channel
    r = RADIUS
    far = 100 - r
    perimeter = (
        f"H{r}A{r} {r} 0 0 0 0 {r}V{far}A{r} {r} 0 0 0 {r} 100"
        f"H{far}A{r} {r} 0 0 0 100 {far}V{r}A{r} {r} 0 0 0 {far} 0Z"
    )
    return group(filled(cut_at_rim(small) + perimeter, color), 5, 5, 0.9)


def recipe_id():
    recipe = json.dumps([FONTS, LINES], sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(recipe.encode()).hexdigest()


def outline(font_dir):
    """Rebuild the fixed words from pinned, unmodified Fontsource inputs."""
    runs = {}
    for key, (text, family, tracking) in LINES.items():
        axes, settings, digest = FONTS[family]
        font = font_dir / family / "files" / f"{family}-latin-{axes}-normal.woff2"
        if hashlib.sha256(font.read_bytes()).hexdigest() != digest:
            raise ValueError(f"Unexpected SHA-256 for {font.name}. See BRAND.md.")
        args = [
            "hb-view",
            "--face-loader=ft",
            "--font-funcs=ft",
            "--draw",
            "--logical",
            "--font-size=1000",
            f"--variations={settings}",
            "--margin=0",
            "--background=none",
            "-O",
            "svg",
            str(font),
            text,
        ]
        doc = ET.fromstring(subprocess.check_output(args))
        definitions = {}
        for g in doc.iter(SVG + "g"):
            glyph = g.find(SVG + "path")
            if g.get("id") and glyph is not None:
                definitions[g.get("id")] = re.sub(
                    r"-?\d+\.\d+",
                    lambda m: f"{float(m[0]):.1f}".removesuffix(".0"),
                    glyph.attrib["d"],
                )
        uses = list(doc.iter(SVG + "use"))
        baseline = float(uses[0].attrib["y"])
        glyphs = []
        for i, use in enumerate(uses):
            d = definitions.get(use.attrib[XLINK][1:])
            if d:
                glyphs.append(
                    [
                        float(use.attrib["x"]) + i * tracking * 1000,
                        float(use.attrib["y"]) - baseline,
                        d,
                    ]
                )
        runs[key] = {
            "text": text,
            "advance": float(doc.attrib["width"]),
            "tracking_em": (len(uses) - 1) * tracking,
            "glyphs": glyphs,
        }
    return {"recipe": recipe_id(), "runs": runs}


def line(runs, key, x, y, size, color, center=False):
    run = runs[key]
    scale = size / 1000
    if center:
        width = run["advance"] * scale + run["tracking_em"] * size
        x -= width / 2
    paths = "".join(
        f'<path transform="translate({num(dx)} {num(dy)})" d="{d}"/>' for dx, dy, d in run["glyphs"]
    )
    return group(f'<g fill="{PALETTE[color]}">{paths}</g>', x, y, scale)


def lockup(runs, dark, stacked=False):
    sign = core("wood-on-earth" if dark else "leaf-700")
    ink, sub = ("earth-ink", "earth-ink-soft") if dark else ("ink", "ink-soft")
    if stacked:
        return (
            group(sign, 62, 25, 1.16)
            + line(runs, "name", 120, 187, 37.5, ink, True)
            + line(runs, "tagline", 120, 211, 12.1, sub, True)
        )
    return (
        group(sign, 2, 4, 0.97)
        + line(runs, "name", 110, 61, 60, ink)
        + line(runs, "tagline", 113.2, 95, 18.5, sub)
    )


def social_card(runs):
    return (
        rectangle(0, 0, 1200, 630, "paper")
        + rectangle(704, 0, 496, 630, "earth")
        + group(core("earth-accent"), 748, 111, 4.08)
        + line(runs, "name", 57, 276, 119, "ink")
        + line(runs, "tagline", 62.5, 355, 37, "ink-soft")
        + line(runs, "social-first", 66, 508, 26, "ink-soft")
        + line(runs, "social-second", 66, 546, 26, "ink-soft")
    )


def terminal_banner(runs):
    return (
        rectangle(0, 0, 960, 240, "earth")
        + rectangle(580, 0, 380, 240, "earth-raised")
        + group(lockup(runs, True), 41, 54, 1.23)
        + line(runs, "command", 626, 128, 23, "earth-accent")
    )


def artwork(runs):
    """File stem, art dimensions, raster width, accessible title and artwork."""
    title = runs["name"]["text"] + ". " + runs["tagline"]["text"]
    for dark in (False, True):
        theme = "dark" if dark else "light"
        ink = "earth-accent" if dark else "leaf-700"
        tile = "earth-raised" if dark else "leaf-100"
        for small in (False, True):
            suffix = "-small" if small else ""
            width = 24 if small else 512
            mark_name = ("mark" if dark else "mark-light") + suffix
            yield mark_name, 100, 100, width, "Pipal Root mark", core(ink, small=small)
            yield (
                f"icon-{theme}{suffix}",
                100,
                100,
                width,
                "Pipal Root icon",
                core(ink, small=small, tile=tile),
            )
        yield f"lockup-{theme}", 405, 107, 810, title, lockup(runs, dark)
        yield f"lockup-{theme}-stacked", 240, 240, 480, title, lockup(runs, dark, True)
    yield "favicon", 100, 100, 32, "Pipal Root", core("leaf-700", small=True, tile="leaf-100")
    yield (
        "social-card",
        1200,
        630,
        1200,
        title + " " + runs["social-first"]["text"] + " " + runs["social-second"]["text"],
        social_card(runs),
    )
    yield (
        "terminal-banner",
        960,
        240,
        960,
        title + " Example command: " + runs["command"]["text"].removeprefix("$ ") + ".",
        terminal_banner(runs),
    )


def generate(args):
    source = Path(__file__).resolve().parent
    lettering = (
        outline(args.fonts) if args.fonts else json.loads((source / "lettering.json").read_bytes())
    )
    if lettering["recipe"] != recipe_id():
        raise ValueError("Lettering recipe changed. Regenerate with --fonts.")
    result = {
        "lettering.json": (json.dumps(lettering, ensure_ascii=False, indent=2) + "\n").encode()
    }
    css = (
        ":root {\n"
        + "".join(f"  --pipal-root-{key}: {value};\n" for key, value in PALETTE.items())
        + "}\n"
    )
    result["palette.css"] = css.encode()
    for name, w, h, png_w, title, body in artwork(lettering["runs"]):
        xml = (
            f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" '
            f'viewBox="0 0 {w} {h}" role="img" aria-labelledby="title">\n'
            f'<title id="title">{escape(title)}</title>\n{body}\n</svg>\n'
        ).encode()
        result[f"svg/{name}.svg"] = xml
        if not args.svg_only:
            result[f"png/{name}.png"] = subprocess.check_output(
                [args.renderer, "--width", str(png_w)], input=xml
            )
    mismatches = []
    for relative, data in result.items():
        target = args.out / relative
        if target.is_file() and target.read_bytes() == data:
            continue
        if args.check:
            mismatches.append(relative)
        else:
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(data)
    if mismatches:
        raise ValueError("Missing or different outputs: " + ", ".join(mismatches))


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument(
        "--out",
        type=Path,
        default=Path(__file__).resolve().parent,
        help="generated output directory (default: beside this script)",
    )
    cli.add_argument("--svg-only", action="store_true", help="omit PNG rendering")
    cli.add_argument("--renderer", default="rsvg-convert", help="path to the librsvg PNG renderer")
    cli.add_argument(
        "--fonts",
        type=Path,
        metavar="DIR",
        help="regenerate lettering from a local @fontsource-variable directory",
    )
    cli.add_argument(
        "--check", action="store_true", help="compare generated files with --out without writing"
    )
    try:
        generate(cli.parse_args())
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        cli.exit(1, f"Brand build failed: {exc}\n")


if __name__ == "__main__":
    main()
