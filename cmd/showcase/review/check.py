"""Check a generated whole-screen comparison offline with bundled Chromium."""
import argparse
from pathlib import Path

from playwright.sync_api import sync_playwright, expect


def check(page, path):
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.on("request", lambda r: errors.append(r.url) if r.url.startswith("http") else None)
    page.goto(path.resolve().as_uri())
    expect(page.locator("figure")).to_have_count(6)
    expect(page.locator("figcaption small")).to_have_count(0)
    expect(page.locator("figure img").first).to_have_css("filter", "grayscale(1)")
    page.check("#names")
    expect(page.locator("figcaption small")).to_have_count(6)
    page.check("#colour")
    expect(page.locator("figure img").first).to_have_css("filter", "none")
    for width in (1280, 390):
        page.set_viewport_size({"width": width, "height": 900})
        page.select_option("#size", str(width))
        for view in ("overview", "detail"):
            page.select_option("#view", view)
            for theme in ("light", "dark"):
                page.select_option("#theme", theme)
                sizes = page.locator("figure img").evaluate_all(
                    "els => Promise.all(els.map(async img => {await img.decode(); return img.naturalWidth}))"
                )
                if sizes != [width] * 6 or page.evaluate("document.documentElement.scrollWidth > innerWidth"):
                    raise ValueError(f"Wrong sizes or overflow at {width}, {theme}, {view}")
                for index in range(6):
                    opener = page.locator("figure button").nth(index)
                    opener.focus()
                    page.keyboard.press("Enter")
                    expect(page.locator("dialog")).to_be_visible()
                    page.click("#zoom")
                    expect(page.locator("#zoom")).to_have_attribute("aria-pressed", "true")
                    full = page.locator("dialog img")
                    match = full.evaluate("""async (img, index) => {
                        await img.decode();
                        return img.src === document.querySelectorAll("figure img")[index].src
                            && img.clientWidth === img.naturalWidth;
                    }""", index)
                    if not match:
                        raise ValueError(f"Wrong image or zoom for screen {index + 1}")
                    page.keyboard.press("Escape")
                    expect(opener).to_be_focused()
    if errors:
        raise ValueError(errors)
    print("48 images, eight views, colour and name controls, dialog and focus return passed.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("comparison", type=Path)
    args = parser.parse_args()
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True)
        try:
            check(browser.new_page(), args.comparison)
        finally:
            browser.close()
