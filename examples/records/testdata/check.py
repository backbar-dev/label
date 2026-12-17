"""Exercise a disposable records screen against a Gas checkout."""
import argparse
import sys
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from fixture import LABEL, PACKS, fixture, hanging_plan

sys.path.insert(0, str(LABEL / "cmd/showcase"))
from viewport import check_choice_label, check_clear
from review.movement import stationary
from review.records import check_cancel_create, check_live_search, check_records


def check(browser, vendor, pack, width, scripts, output):
    model = hanging_plan(pack)
    mobile = width < 600
    errors = []
    with fixture(vendor, model) as url:
        page = browser.new_page(viewport={"width": width, "height": 740 if mobile else 720}, has_touch=mobile,
                                java_script_enabled=scripts, reduced_motion="reduce" if mobile else "no-preference")
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.goto(url)
        page.set_default_timeout(5000)
        find = page.locator
        search = find('input[type="search"]')
        # A generic records page gives all the space back as it scrolls.
        expect(find(".record-masthead")).to_have_css("position", "static")
        rows, detail = find(".bb-record"), find(".bb-record-detail")
        first, second = [find(f'.bb-record[href*="id={key}"]') for key in ("83", "86")]
        create, cancel = find(".record-results-heading a"), find("[data-cancel]")
        back, field = find(".bb-record-back"), find("textarea")
        save = find(".bb-save-actions button")
        defer = find('[name="decision"][value="Defer"]')
        display = find('[name="decision"][value="Display"]')

        def inspect(state):
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), state
            if output:
                output.mkdir(parents=True, exist_ok=True)
                page.screenshot(path=output/f"{pack}-{width}-{scripts}-{state}.png",
                                full_page=True, animations="disabled")

        def submit(status):
            with page.expect_response(url+"save") as reply:
                save.click()
            assert reply.value.status == status
            assert ("hx-request" in reply.value.request.headers) == scripts

        page.evaluate("document.fonts.ready")
        inspect("start")
        if scripts:
            assert page.evaluate("Boolean(window.htmx?.version && window.Alpine?.version)")
            check_live_search(page, search=search, results=find(".bb-record-list"), rows=rows, query="Orchard")
            check_records(page, first=first, second=second, detail=detail, field=field,
                          search=search, back=back, missing=find(".bb-empty"))
            check_cancel_create(page, rows=rows, create=create, field=field, cancel=cancel, key="href")
            expect(search).to_be_in_viewport(ratio=1)
            expect(find(".record-find .bb-field > span").first).to_be_in_viewport(ratio=1)
            if mobile:
                page.evaluate("scrollTo(0, 70)")
            with stationary(page, search='input[type="search"]', facet='.record-find [value="Display"]'):
                find('.record-find [value="Display"]').check()
                expect(find(".bb-empty")).to_be_visible()
                inspect("empty")
            find('.record-find [type="radio"][value=""]').check()
            expect(rows).to_have_count(4)
        search.fill("Willow")
        if not scripts:
            search.press("Enter")
        expect(rows).to_have_count(2)
        second.tap() if mobile else second.press("Enter")
        expect(detail).to_contain_text("East wing")
        evidence = find(".record-evidence dd")
        expect(evidence).to_have_text(["63 cm", "60 cm"])
        check_choice_label(page, "Decision")
        # Measure the first view before a driver can scroll to a control.
        # This short two-field decision fits. Long content may need the page.
        if scripts:
            for control in (back, save, cancel):
                check_clear(page, control)
        inspect("edit")
        defer.check()
        field.fill("")
        submit(422)
        expect(evidence).to_have_text(["63 cm", "60 cm"])
        expect(field).to_be_focused()
        expect(defer).to_be_checked()
        expect(find("#error-note")).to_be_visible()
        assert not model.writes
        inspect("rejected")
        field.fill("Frame missing")
        submit(200)
        expect(evidence).to_have_text(["63 cm", "60 cm"])
        expect(find(".bb-editor-saved")).to_have_text("Decision recorded.")
        expect(detail).to_contain_text("Frame missing")
        expect(second).to_contain_text("Defer")
        assert model.writes == [("save", "86")]
        inspect("saved")
        find('a[href*="mode=edit"]').click()
        expect(field).to_have_value("Frame missing")
        display.check()
        field.fill("Frame received")
        submit(200)
        expect(detail).to_contain_text("Frame received")
        back.click()
        expect(detail).to_be_hidden()
        expect(search).to_have_value("Willow")
        expect(second).to_be_focused()
        expect(second).to_contain_text("Display")
        expect(first).to_contain_text("Awaiting review")
        inspect("return")
        second.click()
        remove = find('a[href*="mode=remove"]')
        remove.click()
        cancel.click()
        expect(remove).to_be_visible()
        assert len(model.writes) == 2
        remove.click()
        submit(200)
        expect(rows).to_have_count(1)
        expect(first).to_be_focused()
        search.clear()
        if not scripts:
            search.press("Enter")
        expect(rows).to_have_count(3)
        create.click()
        expect(field).to_have_value("")
        display.check()
        field.fill("Framed")
        submit(200)
        expect(rows).to_have_count(4)
        assert model.writes == [("save", "86"), ("save", "86"), ("remove", "86"), ("save", "95")]
        if scripts:
            back.click()
            first.click()
            display.check()
            field.fill("Do not lose this")
            model.delay, model.drop = .4, True
            with page.expect_request(url+"save"):
                save.click()
            expect(save).to_be_disabled()
            save.evaluate("button => button.click()")
            expect(find(".bb-save-actions [role=alert]")).to_be_visible()
            expect(field).to_have_value("Do not lose this")
            assert len(model.posts) == 6 and model.writes[4:] == [("save", "83")]
            inspect("unconfirmed")
            back.click()
            first.click()
            expect(detail).to_contain_text("Do not lose this")
            find('a[href*="mode=edit"]').click()
            expect(find(".record-previous")).to_contain_text("Do not lose this")
        assert not errors, errors
        page.close()
        print(browser.browser_type.name, pack, width, "enhanced" if scripts else "native", "passed", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--pack", choices=PACKS, action="append")
    parser.add_argument("--browser", choices=("chromium", "webkit", "firefox"), default="chromium")
    parser.add_argument("--screens", type=Path)
    args = parser.parse_args()
    vendor = args.gas.resolve() / "internal/web/static/js/vendor"
    with sync_playwright() as playwright:
        browser = getattr(playwright, args.browser).launch()
        for pack in args.pack or PACKS:
            for width, scripts in ((1280, True), (320, True), (390, False)):
                check(browser, vendor, pack, width, scripts, args.screens)
        browser.close()


if __name__ == "__main__":
    main()
