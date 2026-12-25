"""Add a note from a cue sheet, keeping the list and an edited form in place."""
import argparse
from pathlib import Path
import sys

from playwright.sync_api import expect, sync_playwright

from sheet import HERE, Sheet, rehearsal

sys.path.insert(0, str(HERE.parents[2] / "cmd/showcase"))
from review.movement import stationary


def check(browser, vendor, width, scripts, screens):
    touch = width < 600
    model = Sheet("chartroom" if touch else "atlas")
    with rehearsal(vendor, model) as url:
        page = browser.new_page(viewport=dict(width=width, height=520 if touch else 800),
                                java_script_enabled=scripts, has_touch=touch,
                                reduced_motion="reduce" if touch else "no-preference")
        page.set_default_timeout(4000)
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.goto(url)
        opener = page.locator(".short-task > a")
        field = page.get_by_label("Note for the next rehearsal")
        save = page.get_by_role("button", name="Save note")
        close = page.get_by_role("button", name="Close")
        note = "Wait for the platform lights."
        expect(opener).to_have_accessible_name("Add a cue note")

        def activate(control):
            control.tap() if touch else control.press("Enter")

        if scripts:
            page.emulate_media(reduced_motion="reduce")
            opener.scroll_into_view_if_needed()
            expect(opener).to_have_attribute("aria-haspopup", "dialog")
            with stationary(page, opener=".short-task > a", row="li[aria-current]"):
                page.locator("dialog header button").evaluate("""button => {
                    button.closest('dialog').addEventListener('htmx:beforeSwap', () => {
                        const {x,y} = button.getBoundingClientRect()
                        button.dataset.pending = JSON.stringify([x,y])
                    }, {once: true})
                }""")
                activate(opener)
                expect(field).to_be_visible()
                expect(close).to_be_focused()
                pending = close.evaluate("b => JSON.parse(b.dataset.pending)")
                loaded = close.bounding_box()
                assert pending == [loaded["x"], loaded["y"]], (pending, loaded)
                activate(close)
                expect(opener).to_be_focused()
                expect(field).to_have_count(0)
                if not touch:
                    page.emulate_media(reduced_motion="no-preference")
                activate(opener)
                expect(field).to_be_visible()
                assert model.reads == 2
                field.fill(note)
                if screens:
                    screens.mkdir(exist_ok=True, parents=True)
                    page.screenshot(path=screens / f"note-{width}.png", animations="disabled")
                page.keyboard.press("Escape")
                expect(opener).to_be_focused()
                expect(opener).to_have_accessible_name("Resume draft")
                activate(opener)
                expect(field).to_have_value(note)
                assert model.reads == 2 and page.url == url
        else:
            activate(opener)
            expect(page).to_have_url(url + "?cue=17")
            activate(save)
            expect(field).to_have_attribute("aria-invalid", "true")
            expect(page.get_by_text("Enter a note.")).to_be_visible()
            field.fill(note)

        assert not model.notes
        with page.expect_request("**/save") as write:
            activate(save)
        assert write.value.is_navigation_request() and write.value.method == "POST"
        expect(page.locator("li[aria-current] > [role=status]")).to_have_text(note)
        assert model.notes == [("17", note)]
        if scripts:
            page.route("**/?cue=17", lambda route: route.fulfill(status=503), times=1)
            activate(opener)
            expect(page.get_by_role("status").filter(has_text="didn’t load")).to_be_visible()
            activate(page.get_by_role("link", name="Open the full page"))
            expect(page).to_have_url(url + "?cue=17")
            expect(field).to_be_visible()
            assert model.notes == [("17", note)]
        assert not errors, errors
        page.close()
        print(browser.browser_type.name, width, "enhanced" if scripts else "native", "passed", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--browser", choices=("chromium", "webkit"), default="chromium")
    parser.add_argument("--screens", type=Path)
    args = parser.parse_args()
    vendor = args.gas.resolve() / "internal/web/static/js/vendor"
    with sync_playwright() as playwright:
        browser = getattr(playwright, args.browser).launch()
        for width, scripts in ((1280, True), (320, True), (390, False)):
            check(browser, vendor, width, scripts, args.screens)
        browser.close()


if __name__ == "__main__":
    main()
