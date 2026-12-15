"""Build a portable comparison from a local Label showcase. Requires Playwright."""
import argparse
import base64
import json
from pathlib import Path

from playwright.sync_api import sync_playwright

PACKS = ["sailcloth", "chartroom", "helm", "harbour-glass", "drydock", "atlas"]
SIZES = [(1280, 900), (390, 844)]
VIEWS = ["overview", "detail"]
THEMES = ["light", "dark"]


def capture(browser, port):
    origin = f"http://127.0.0.1:{port}"
    page = browser.new_page(reduced_motion="reduce", service_workers="block")
    failures = []
    page.route("**/*", lambda route: route.continue_()
               if route.request.url.startswith(origin + "/") else route.abort())
    page.on("pageerror", lambda error: failures.append(str(error)))
    page.on("response", lambda r: failures.append(r.url) if r.status >= 400 else None)
    page.on("requestfailed", lambda r: failures.append(r.url))
    result = {}
    for width, height in SIZES:
        page.set_viewport_size({"width": width, "height": height})
        for theme in THEMES:
            for view in VIEWS:
                row = []
                for pack in PACKS:
                    url = f"{origin}/?pack={pack}&theme={theme}&view={view}"
                    page.goto(url)
                    body = page.locator(f'body[data-pack="{pack}"][data-theme="{theme}"][data-view="{view}"]')
                    if body.count() != 1 or not page.locator(f'.scene[data-language="{pack}"]').is_visible():
                        raise ValueError(f"Unexpected scene at {url}")
                    page.evaluate("""() => {
                      const chrome = '.gallery-head,.collection,.screen-list,.scope,.gallery-foot,.comparison-note';
                      document.querySelectorAll(chrome).forEach(el => el.remove());
                      return document.fonts.ready;
                    }""")
                    if page.evaluate("document.documentElement.scrollWidth > innerWidth"):
                        raise ValueError(f"Horizontal overflow at {width} on {url}")
                    image = page.screenshot(full_page=True, animations="disabled")
                    if failures:
                        raise ValueError(f"Capture failed at {url}: {failures}")
                    row.append(base64.b64encode(image).decode("ascii"))
                result[f"{width}-{theme}-{view}"] = row
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="New HTML file outside the checkout")
    parser.add_argument("--port", type=int, default=8768)
    args = parser.parse_args()
    if not 1 <= args.port <= 65535 or args.output.suffix != ".html" or args.output.exists():
        parser.error("Use a valid port and a new .html output path")
    template = Path(__file__).with_name("comparison.html").read_text(encoding="utf-8")
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(headless=True)
        try:
            rows = capture(browser, args.port)
        finally:
            browser.close()
    with args.output.open("x", encoding="utf-8") as out:
        out.write(template.replace("/*CAPTURES*/{}", json.dumps(rows)))
    print(f"Saved {sum(map(len, rows.values()))} local captures to {args.output}")


if __name__ == "__main__":
    main()
