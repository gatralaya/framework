from pathlib import Path

import cairosvg

static_dir = Path(__file__).resolve().parent
cairosvg.svg2png(
    url=str(static_dir / "og-image.svg"),
    write_to=str(static_dir / "og-image.png"),
    output_width=1200,
    output_height=630,
)