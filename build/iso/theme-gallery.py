#!/usr/bin/env python3
"""Build a single-file HTML gallery of the theme tour screenshots.

Usage: theme-gallery.py [screenshot dir] [output html]
Defaults: out/test/themes/ and out/test/themes/gallery.html next to this script.

Each theme gets its accent swatches (from artwork/palette/palette.json) and
the two screenshots the tour took (desktop with a terminal, launcher open),
downscaled with macOS's sips and embedded as data URIs so the page is one
file that can be opened or published anywhere.
"""

from __future__ import annotations

import base64
import html
import json
import subprocess
import sys
import tempfile
from pathlib import Path

ISO_DIR = Path(__file__).resolve().parent
PALETTE = ISO_DIR.parents[1] / "artwork" / "palette" / "palette.json"


def jpeg_data_uri(png: Path, width: int = 1280) -> str:
    """Downscale a PNG to a JPEG of the given width and return a data URI."""
    with tempfile.NamedTemporaryFile(suffix=".jpg", delete=False) as handle:
        target = Path(handle.name)
    subprocess.run(
        ["sips", "-Z", str(width), "-s", "format", "jpeg", "-s", "formatOptions", "82", str(png), "--out", str(target)],
        check=True, capture_output=True,
    )
    data = base64.b64encode(target.read_bytes()).decode()
    target.unlink()
    return f"data:image/jpeg;base64,{data}"


def main() -> None:
    shots = Path(sys.argv[1]) if len(sys.argv) > 1 else ISO_DIR / "out" / "test" / "themes"
    output = Path(sys.argv[2]) if len(sys.argv) > 2 else shots / "gallery.html"
    palette = json.loads(PALETTE.read_text())
    base = palette["base"]

    sections = []
    for theme in palette["themes"]:
        desktop = shots / f"{theme['name']}.png"
        launcher = shots / f"{theme['name']}-launcher.png"
        if not desktop.exists():
            continue
        images = f'<img src="{jpeg_data_uri(desktop)}" alt="{theme["display"]} theme: desktop with a terminal window">'
        if launcher.exists():
            images += f'<img src="{jpeg_data_uri(launcher)}" alt="{theme["display"]} theme: application launcher">'
        swatches = "".join(
            f'<span class="swatch" style="--c:{colour}"><i></i>{label} {colour}</span>'
            for label, colour in (("accent", theme["accent"]), ("alt", theme["accent_alt"]), ("dim", theme["accent_dim"]))
        )
        sections.append(
            f'<section id="{theme["name"]}" style="--accent:{theme["accent"]};--accent-alt:{theme["accent_alt"]}">'
            f'<header><h2>{html.escape(theme["display"])}</h2><div class="swatches">{swatches}</div></header>'
            f'<div class="shots">{images}</div></section>'
        )

    nav = "".join(
        f'<a href="#{t["name"]}" style="--accent:{t["accent"]}"><i></i>{t["display"]}</a>' for t in palette["themes"]
    )
    page = f"""<title>MoltenArch Themes</title>
<style>
  :root {{
    --bg: {base["BG"]}; --bg-alt: {base["BG_ALT"]}; --raised: {base["BG_RAISED"]}; --border: {base["BORDER"]};
    --fg: {base["FG"]}; --fg-dim: {base["FG_DIM"]}; --fg-muted: {base["FG_MUTED"]};
    color-scheme: dark;
  }}
  body {{ margin: 0; background: var(--bg); color: var(--fg); font-family: "JetBrains Mono", ui-monospace, Menlo, monospace; padding-block: 32px 64px; padding-inline: clamp(16px, 4vw, 48px); }}
  a {{ color: inherit; }}
  .lead {{ max-width: 64ch; }}
  h1 {{ font-size: clamp(28px, 5vw, 44px); font-weight: 700; letter-spacing: -0.02em; margin: 0 0 8px; text-wrap: balance; }}
  .tagline {{ color: var(--fg-dim); margin: 0 0 20px; }}
  .meta {{ color: var(--fg-muted); font-size: 13px; line-height: 1.6; margin: 0 0 28px; }}
  nav {{ display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 40px; }}
  nav a {{ display: inline-flex; align-items: center; gap: 8px; text-decoration: none; font-size: 13px; padding: 6px 12px 6px 8px; border: 1px solid var(--border); border-radius: 999px; background: var(--bg-alt); }}
  nav a i, .swatch i {{ width: 12px; height: 12px; border-radius: 50%; background: var(--accent); display: inline-block; }}
  nav a:hover, nav a:focus-visible {{ border-color: var(--accent); outline: none; }}
  section {{ display: grid; gap: 16px; padding-block: 28px; border-top: 1px solid var(--border); }}
  section header {{ display: flex; flex-wrap: wrap; align-items: baseline; gap: 12px 24px; }}
  h2 {{ margin: 0; font-size: 22px; font-weight: 600; color: var(--accent); }}
  .swatches {{ display: flex; flex-wrap: wrap; gap: 8px 16px; font-size: 12px; color: var(--fg-dim); }}
  .swatch {{ display: inline-flex; align-items: center; gap: 6px; }}
  .swatch i {{ background: var(--c); border: 1px solid var(--border); }}
  .shots {{ display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 420px), 1fr)); gap: 16px; }}
  .shots img {{ width: 100%; max-width: 100%; height: auto; display: block; border-radius: 10px; border: 1px solid var(--border); background: var(--bg-alt); }}
  @media (prefers-reduced-motion: no-preference) {{ nav a {{ transition: border-color 120ms; }} }}
</style>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;600;700&display=swap">
<div class="lead">
  <h1>MoltenArch Themes</h1>
  <p class="tagline">Make some wonders.</p>
  <p class="meta">Ten themes on one dark base ({base["BG"]} background, {base["FG"]} text). Only the pastel accents change. Screenshots come from the live ISO in QEMU: each theme applied with <code>moltenarch-theme apply</code>, a kitty window open, then the rofi launcher.</p>
</div>
<nav>{nav}</nav>
{"".join(sections)}
"""
    output.write_text(page)
    print(f"wrote {output} ({output.stat().st_size // 1024} KiB, {len(sections)} themes)")


if __name__ == "__main__":
    main()
