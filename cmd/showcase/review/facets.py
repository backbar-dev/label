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


def measure_return(page, url, width, close_name):
    """Exercise a local disclosure and its separate Close button."""
    page.set_viewport_size({"width": width, "height": 568 if width == 320 else 740})
    page.goto(url)
    trigger = page.locator(".bb-result-row button[aria-controls][aria-expanded=false]:visible").last
    trigger.wait_for()
    page.evaluate("document.fonts.ready")
    trigger.scroll_into_view_if_needed()
    trigger.focus()
    target = trigger.get_attribute("aria-controls")
    # The last collapsed button changes as soon as the panel opens.
    trigger = page.locator(".bb-result-row button[aria-controls=" + json.dumps(target) + "]")
    panel = page.locator("[id=" + json.dumps(target) + "]")
    start = trigger.bounding_box()
    trigger.press("Enter")
    panel.wait_for()
    close = panel.get_by_role("button", name=close_name, exact=True)
    close.scroll_into_view_if_needed()
    close.press("Enter")
    page.wait_for_timeout(400)
    same = trigger.get_attribute("aria-controls") == target
    focused = trigger.evaluate("el => el === document.activeElement")
    end = trigger.bounding_box()
    returned = same and focused and not panel.is_visible() and start == end
    trigger.press("Enter")
    panel.wait_for()
    trigger.press("Space")
    page.wait_for_timeout(400)
    toggled = not panel.is_visible() and trigger.get_attribute("aria-expanded") == "false"
    return dict(width=width, target=target, returned=returned, toggled=toggled,
                focused=focused, start=start, end=end)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("page", help="Loopback URL or path to a local HTML file")
    parser.add_argument("--browser", choices=("chromium", "webkit"), default="chromium")
    parser.add_argument("--close-name", help="Also check the last row and its named Close button")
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
            if args.close_name:
                result = measure_return(page, url, width, args.close_name)
                print(json.dumps(result))
                passed &= result["returned"] and result["toggled"]
            page.close()
        browser.close()
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
