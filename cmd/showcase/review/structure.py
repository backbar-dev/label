"""Compare the same synthetic task across packs on a disposable local page."""
from pathlib import Path

from .records import _require_local


def capture_structure(page, directory, *, artwork):
    """Save the full design and a monochrome copy with decorative art hidden."""
    _require_local(page)
    target = Path(directory)
    page.evaluate("async () => { await document.fonts.ready }")
    if page.evaluate("document.documentElement.scrollWidth > innerWidth"):
        raise ValueError("Horizontal overflow in the comparison fixture")
    target.mkdir(parents=True, exist_ok=False)
    page.screenshot(path=target / "full.png", full_page=True, animations="disabled")
    # Only mask the supplied decoration. Keep its space and all task controls.
    style = f"""
        html {{ filter: grayscale(1) !important }}
        {artwork} {{ opacity: 0 !important }}
    """
    page.screenshot(path=target / "structure.png", full_page=True,
                    animations="disabled", style=style)
