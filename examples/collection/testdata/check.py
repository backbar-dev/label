"""Exercise a real project variation using the unmodified records form."""
import argparse
import sys
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from gallery import Collection, RECORDS, gallery

sys.path.insert(0, str(RECORDS.parents[1] / "cmd/showcase"))
from review.movement import stationary
from review.spacing import check_single_line
from viewport import check_choice_label, check_clear, check_masthead


def check(browser, vendor, width, height, js, screens, large=False):
    model = Collection()
    touch = width < 600
    with gallery(vendor, model) as url:
        page = browser.new_page(viewport=dict(width=width, height=height), java_script_enabled=js,
                                has_touch=touch, color_scheme="dark" if large else "light",
                                reduced_motion="reduce" if touch else "no-preference")
        failures, pictures = [], []
        page.on("pageerror", lambda e: failures.append(str(e)))
        page.on("response", lambda r: failures.append((r.url, r.status)) if r.status >= 400 and r.status != 422 else None)
        page.on("request", lambda r: pictures.append(r.url.split("/")[-1]) if r.url.endswith(".webp") else None)
        page.set_default_timeout(4200)
        page.goto(url)
        if large:
            page.add_style_tag(content="html { font-size: 200% }")
        page.evaluate("document.fonts.ready")
        find = page.locator
        plate, sheet = find(".plate a"), find(".sheet-link")
        q, back = find("input[type=search]"), find(".bb-record-back")
        field, submit = find("textarea"), find(".bb-save-actions button")
        first, second = [find(f'.bb-record[href*="id={key}"]') for key in ("83", "86")]
        name = f"{width}-{height}-" + ("large" if large else "enhanced" if js else "native")

        def view(state):
            assert not failures, failures
            issues = page.evaluate("""() => {
                let bad = []
                for (const el of document.querySelectorAll('.record-screen *')) {
                    if (!el.clientWidth || el.clientWidth < 3 || !el.getClientRects().length ||
                        el.matches("textarea, input, svg, use, .sr")) continue
                    const r = el.getBoundingClientRect()
                    if (r.left < -1 || r.right > innerWidth + 1 || el.scrollWidth > el.clientWidth + 2)
                        bad.push([el.localName, el.className, el.scrollWidth, el.clientWidth])
                }
                return bad
            }""")
            if screens:
                screens.mkdir(exist_ok=True, parents=True)
                page.screenshot(path=screens/f"collection-{name}-{state}.png", full_page=True)
            assert not issues, (name, state, issues)

        def activate(control):
            control.tap() if touch else control.click()

        view("open")
        check_choice_label(page, "Decision")
        if not touch and js:
            check_masthead(page, field)
        assert {p for p in pictures if not p.endswith("-small.webp")} == {"east-wing.webp"}
        if not touch:
            rect = submit.bounding_box()
            assert rect["y"] + rect["height"] <= height, rect
        if js:
            before = page.evaluate("scrollY")
            activate(plate)
            expect(find("dialog.lightbox")).to_be_visible()
            view("image")
            page.keyboard.press("Escape")
            expect(plate).to_be_focused()
            assert page.evaluate("scrollY") == before
        activate(back)
        expect(q).to_be_visible()
        expect(second).to_be_focused()
        view("queue")
        activate(sheet)
        expect(find("#sheet-title")).to_be_visible()
        expect(find(".sheet li")).to_have_count(4)
        view("sheet")
        activate(find(".sheet .icon-button"))
        expect(find("#sheet-title")).to_be_hidden()
        if js:
            expect(sheet).to_be_focused()
        assert not model.posts
        q.fill("Willow")
        if not js:
            q.press("Enter")
        expect(find(".bb-record")).to_have_count(2)
        if touch:
            activate(second)
        else:
            with stationary(page, search="input[type=search]", neighbour='.bb-record[href*="id=83"]'):
                second.press("Enter")
                expect(find(".caption")).to_contain_text("Nell Rivers")
        expect(find(".caption")).to_contain_text("East wing")
        defer = find('[name=decision][value=Defer]')
        activate(defer.locator(".."))
        expect(defer).to_be_checked()
        activate(submit)
        expect(find("#error-note")).to_be_visible()
        expect(field).to_be_focused()
        if js and not large:
            check_clear(page, field)
        assert not model.writes
        view("error")
        field.fill("Awaiting a wider frame.")
        if js:
            if touch:
                activate(back)
            activate(first)
            expect(find(".caption")).to_contain_text("Ada Wren")
            expect(field).to_have_value("")
            if touch:
                activate(back)
            activate(second)
            expect(field).to_have_value("Awaiting a wider frame.")
            expect(defer).to_be_checked()
        activate(submit)
        saved = find(".bb-editor-saved")
        expect(saved).to_contain_text("Decision saved")
        expect(second).to_contain_text("Defer")
        expect(find(".saved-note")).to_have_text("Awaiting a wider frame.")
        assert model.writes == [("save", "86")]
        view("saved")
        if js:
            expect(find(".tally")).to_contain_text("3 of 4 reviewed")
            activate(sheet)
            expect(find(".sheet li").nth(1)).to_contain_text("Awaiting a wider frame.")
            page.keyboard.press("Escape")
            expect(sheet).to_be_focused()
        activate(find('a[href*="mode=edit"]'))
        expect(field).to_have_value("Awaiting a wider frame.")
        field.fill("Discard this change.")
        activate(find("[data-cancel]"))
        expect(find(".saved-note")).to_have_text("Awaiting a wider frame.")
        expect(saved).not_to_contain_text("Decision saved")
        assert len(model.posts) == 2
        activate(find('a[href*="mode=edit"]'))
        expect(field).to_have_value("Awaiting a wider frame.")
        view("revise")
        activate(find('[name=decision][value=Display]').locator(".."))
        field.clear()
        activate(submit)
        expect(saved).to_contain_text("Decision saved")
        expect(second).to_contain_text("Display")
        assert model.values["86"]["decision"] == "Display"
        activate(find(".actions .bb-button--primary"))
        expect(find(".caption")).to_contain_text("Ada Wren")
        activate(back)
        expect(first).to_be_focused()
        expect(q).to_have_value("Willow")
        if js:
            facet = find('.record-find [value="Defer"]').locator("..")
            facet.scroll_into_view_if_needed()
            with stationary(page, search="input[type=search]", filters=".record-find fieldset"):
                activate(facet)
                expect(find(".bb-empty")).to_be_visible()
            view("empty")
            # An outstanding search must not dismiss the sheet or move its opener.
            q.fill("Orchard")
            activate(sheet)
            expect(find("dialog.sheet")).to_be_visible()
            expect(find(".bb-record")).to_have_count(1)
            expect(find("dialog.sheet")).to_be_visible()
            expect(find(".sheet li")).to_have_count(4)
            expect(find(".sheet li").nth(1)).to_contain_text("Display")
            page.keyboard.press("Escape")
            expect(sheet).to_be_focused()
        assert model.writes == [("save", "86")] * 2 and len(model.posts) == 3, model.posts
        assert not failures, failures
        page.close()
        print("passed", browser.browser_type.name, name, flush=True)


def check_tabbing(browser, vendor):
    with gallery(vendor, Collection()) as url:
        page = browser.new_page(viewport={"width": 360, "height": 568})
        page.goto(url)
        page.evaluate("document.fonts.ready")
        note = page.locator("textarea")
        page.set_viewport_size({"width": 320, "height": 740})
        label = page.locator('label[for="field-note"]')
        label.evaluate("el => el.textContent = 'Caption'")
        page.locator("#hint-note").evaluate("el => el.textContent = 'Two short lines fit below the image.'")
        check_single_line(page, label)
        page.set_viewport_size({"width": 360, "height": 568})
        page.reload()
        # Some browsers move to the caret alone, leaving the field partly hidden.
        for key in ("Tab", "Shift+Tab"):
            for _ in range(12):
                page.keyboard.press(key)
                if note.evaluate("el => el === document.activeElement"):
                    break
            expect(note).to_be_focused()
            check_clear(page, note)
        page.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--browser", choices=["chromium", "webkit"], default="chromium")
    parser.add_argument("--screens", type=Path)
    args = parser.parse_args()
    vendor = args.gas.resolve() / "internal/web/static/js/vendor"
    with sync_playwright() as pw:
        browser = getattr(pw, args.browser).launch()
        check_tabbing(browser, vendor)
        for width, height, scripts in [(1280, 720, True), (1360, 900, True), (390, 800, True), (320, 648, False)]:
            check(browser, vendor, width, height, scripts, args.screens)
        check(browser, vendor, 320, 740, True, args.screens, large=True)
        browser.close()


if __name__ == "__main__":
    main()
