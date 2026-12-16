"""Measure local Finder controls on a disposable page. No form submissions."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import sync_playwright


def snapshot(page, button, search):
    return {
        "scroll": page.evaluate("scrollY"),
        "trigger": button.bounding_box(),
        "search": search.bounding_box(),
        "pressed": button.get_attribute("aria-pressed"),
    }


def measure(page, url, width):
    page.set_viewport_size({"width": width, "height": 800})
    page.goto(url)
    search = page.locator('.bb-refine input[type="search"]:visible').first
    search.wait_for()
    page.evaluate("document.fonts.ready")
    buttons = page.locator('.bb-refine button[aria-pressed]:visible')
    if buttons.count() < 2:
        raise ValueError("Need at least two single-choice Finder buttons")
    initial = [b for b in buttons.all() if b.get_attribute("aria-pressed") == "true"]
    if len(initial) != 1:
        raise ValueError("Select exactly one filter initially")
    inactive = [b for b in buttons.all() if b.get_attribute("aria-pressed") == "false"]
    for button in inactive + initial:
        button.scroll_into_view_if_needed()
        button.hover()
        start = snapshot(page, button, search)
        page.mouse.down()
        page.evaluate("window.dispatchEvent(new Event('focus'))")
        page.wait_for_timeout(150)
        held = snapshot(page, button, search)
        page.mouse.up()
        page.wait_for_timeout(400)
        end = snapshot(page, button, search)
        stable = all(start[key] == held[key] == end[key] for key in ("scroll", "trigger", "search"))
        selected = end["pressed"] == "true" and page.locator(
            '.bb-refine button[aria-pressed="true"]:visible').count() == 1
        yield dict(width=width, label=button.inner_text(), stable=stable, selected=selected,
                   start=start, held=held, end=end)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("page", help="Loopback URL or path to a local HTML file")
    parser.add_argument("--browser", choices=("chromium", "webkit"), default="chromium")
    args = parser.parse_args()
    url = args.page
    if Path(url).is_file():
        url = Path(url).resolve().as_uri()
    elif urlsplit(url).scheme != "http" or urlsplit(url).hostname not in {"localhost", "127.0.0.1", "::1"}:
        parser.error("Use a local file or a loopback preview")
    passed = True
    with sync_playwright() as pw:
        browser = getattr(pw, args.browser).launch()
        for width in (320, 390, 1280):
            page = browser.new_page()
            page.set_default_timeout(5000)
            for result in measure(page, url, width):
                print(json.dumps(result))
                passed &= result["stable"] and result["selected"]
            page.close()
        browser.close()
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
