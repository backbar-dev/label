"""Measure controls that must stay put during a local interaction."""
import argparse
from contextlib import contextmanager

from playwright.sync_api import Error, sync_playwright

from .capture import PACKS
from .records import _require_local


def check_hit_area(page, control):
    """Test five points on one visible rectangular control without scrolling or clicking it."""
    _require_local(page)
    problem = control.evaluate("""el => {
        const box = el.getBoundingClientRect()
        if (!el.checkVisibility({visibilityProperty: true, opacityProperty: true}) ||
            !box.width || !box.height || el.matches(':disabled') || el.closest('[inert]'))
            return 'Expected a visible, enabled control'
        if (box.left < 0 || box.top < 0 || box.right > innerWidth || box.bottom > innerHeight)
            return 'Bring the whole control into view before checking it'
        for (const [x, y] of [[.5, .5], [.2, .5], [.8, .5], [.5, .2], [.5, .8]]) {
            const hit = document.elementFromPoint(box.x + box.width * x, box.y + box.height * y)
            if (!el.contains(hit))
                return "Control covered at " + (x*100) + "%, " + (y*100) + "% by " +
                    (hit ? hit.localName + (hit.id ? '#' + hit.id : '') : 'the viewport')
        }
    }""")
    if problem:
        raise AssertionError(problem)


def check_focus_ring(page, *, control, pane, footer):
    """Measure a keyboard outline in a local scrolling pane with a bottom bar."""
    _require_local(page)
    problem = control.evaluate("""(button, selectors) => {
        const pane = button.closest(selectors.pane);
        const bar = pane?.querySelector(selectors.footer);
        if (!bar || !bar.getClientRects().length) return 'Missing visible footer in pane';
        const style = getComputedStyle(button);
        if (!button.matches(':focus-visible') || !parseFloat(style.outlineWidth))
            return 'Expected a keyboard focus outline';
        const edge = parseFloat(style.outlineOffset) + parseFloat(style.outlineWidth);
        const b = button.getBoundingClientRect(), p = pane.getBoundingClientRect();
        const f = bar.getBoundingClientRect();
        const x = p.left + pane.clientLeft, y = p.top + pane.clientTop;
        const room = Math.min(b.left - Math.max(0, x), b.top - Math.max(0, y),
            Math.min(innerWidth, x + pane.clientWidth) - b.right,
            Math.min(innerHeight, y + pane.clientHeight) - b.bottom);
        if (room < edge) return 'Focus outline clipped by pane or window';
        if (b.left - edge < f.right && b.right + edge > f.left &&
            b.top - edge < f.bottom && b.bottom + edge > f.top)
            return 'Focus outline overlaps footer';
    }""", {"pane": pane, "footer": footer})
    if problem:
        raise AssertionError(problem)


@contextmanager
def stationary(page, **selectors):
    """Watch one visible element per named CSS selector through a same-page action."""
    _require_local(page)
    if not selectors:
        raise ValueError("Choose at least one control")
    page.evaluate("async () => { await document.fonts.ready }")
    tracker = page.evaluate_handle("""selectors => {
        const peaks = {};
        const missing = new Set();
        function read() {
            const values = {scrollX, scrollY};
            for (const [name, selector] of Object.entries(selectors)) {
                const nodes = document.querySelectorAll(selector);
                if (nodes.length !== 1 || !nodes[0].checkVisibility({
                    visibilityProperty: true, opacityProperty: true
                })) {
                    missing.add(name);
                    continue;
                }
                const field = nodes[0];
                if (field.matches('textarea') || (field.matches('input') &&
                        ['text', 'search', 'email', 'url', 'tel', 'password'].includes(field.type))) {
                    const style = getComputedStyle(field);
                    for (const edge of ['Top', 'Right', 'Bottom', 'Left']) {
                        const inset = parseFloat(style['border' + edge + 'Width']) +
                                      parseFloat(style['padding' + edge]);
                        values[name + '.inset' + edge] = Math.round(inset * 1000) / 1000;
                    }
                }
                const rect = field.getBoundingClientRect();
                for (const key of ['x', 'y', 'width', 'height']) {
                    values[name + '.' + key] = rect[key];
                }
            }
            return values;
        }
        const start = read();
        let id, frames = 0;
        function sample() {
            frames++;
            for (const [key, value] of Object.entries(read())) {
                if (key in start && start[key] !== value) {
                    peaks[key] = Math.max(peaks[key] || 0, Math.abs(value - start[key]));
                }
            }
            id = requestAnimationFrame(sample);
        }
        id = requestAnimationFrame(sample);
        return {
            count: () => frames,
            stop() {
                cancelAnimationFrame(id);
                return {frames, peaks, missing: [...missing]};
            }
        };
    }""", selectors)
    try:
        yield
        # Include two more samples even when the action completed synchronously.
        count = tracker.evaluate("t => t.count()")
        page.wait_for_function("([t, count]) => t.count() >= count + 2",
                               arg=[tracker, count], timeout=3000)
    finally:
        try:
            result = tracker.evaluate("t => t.stop()")
        except Error as exc:
            raise AssertionError("The page changed during a same-page check") from exc
        finally:
            tracker.dispose()
    if result["peaks"] or result["missing"]:
        raise AssertionError(f"Movement in CSS pixels or missing controls: {result}")


@contextmanager
def filter_update(page, *, results, absent=None, **controls):
    """Watch for unwanted focus in the results during a local toolbar action."""
    _require_local(page)
    observer = page.evaluate_handle("""([selector, absent]) => {
        function region() {
            const matches = document.querySelectorAll(selector);
            if (matches.length !== 1) throw Error("Choose one results container");
            return matches[0];
        }
        const root = region();
        let appeared = false;
        let observer;
        if (absent) {
            if (root.querySelector(absent)) throw Error("Start without the excluded result");
            observer = new MutationObserver(records => {
                for (const record of records) {
                    for (const node of record.addedNodes) {
                        if (node.nodeType === 1 && (node.matches(absent) || node.querySelector(absent))) {
                            appeared = true;
                        }
                    }
                }
            });
            observer.observe(root, {subtree: true, childList: true});
        }
        let entered = false;
        function record(event) {
            if (event.target.closest(selector)) entered = true;
        }
        document.addEventListener("focusin", record, true);
        return () => {
            document.removeEventListener("focusin", record, true);
            observer?.disconnect();
            const current = region();
            if (absent && current !== root) throw Error("Keep the observed container in place");
            return [entered || current.contains(document.activeElement), appeared];
        };
    }""", [results, absent])
    try:
        with stationary(page, **controls):
            yield
    finally:
        try:
            entered, appeared = observer.evaluate("stop => stop()")
        except Error as exc:
            raise AssertionError("Expected the same page and one results container") from exc
        finally:
            observer.dispose()
    if appeared:
        raise AssertionError(f"Filtering inserted an excluded result: {absent}")
    if entered:
        raise AssertionError("Filtering moved focus into the results")


def check_finder(page):
    """Toggle a local filter without submitting the showcase form."""
    choice = '.bb-finder input[value="instructors"]'
    field = page.locator(choice)
    field.evaluate("el => el.scrollIntoView({block: 'center'})")
    for selected in (True, False):
        with stationary(page, search="#q", checkbox=choice, apply=".bb-finder fieldset + button"):
            field.set_checked(selected)
            # Keep measuring through the specimen's colour transition.
            page.wait_for_timeout(230)
            if field.is_checked() != selected:
                raise AssertionError("Filter selection did not persist")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8768)
    parser.add_argument("--browser", choices=("chromium", "webkit"), default="chromium")
    args = parser.parse_args()
    if not 1 <= args.port <= 65535:
        parser.error("Use a valid local port")
    with sync_playwright() as pw:
        browser = getattr(pw, args.browser).launch()
        try:
            for width in (320, 390, 1280):
                page = browser.new_page(viewport={"width": width, "height": 800})
                page.set_default_timeout(5000)
                for pack in [*PACKS, "backbar"]:
                    print(args.browser, width, pack, flush=True)
                    page.goto(f"http://127.0.0.1:{args.port}/controls?pack={pack}&theme=light")
                    if page.locator("body").get_attribute("data-pack") != pack:
                        raise AssertionError("Unexpected pack")
                    check_finder(page)
                page.close()
        finally:
            browser.close()


if __name__ == "__main__":
    main()
