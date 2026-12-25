"""Check incoming replies against an in-memory host with scripts on and off."""
import argparse
import sys
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from thread import Conversations, RECORDS, conversation

sys.path.insert(0, str(RECORDS.parents[1] / "cmd/showcase"))
from review.movement import stationary


def check(browser, vendor, width, js, screens):
    model = Conversations()
    touch = width < 600
    with conversation(vendor, model) as url:
        page = browser.new_page(viewport=dict(width=width, height=440 if touch else 800), java_script_enabled=js,
                                has_touch=touch, reduced_motion="reduce" if touch else "no-preference")
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.set_default_timeout(3500)
        page.goto(url)
        find = page.locator
        q, field, back = find("input[type=search]"), find("textarea"), find(".bb-record-back")
        first, second = [find(f'.bb-record[href*="id={key}"]') for key in ("83", "86")]
        log, entries = find(".reply-window"), find(".reply-window li")
        submit, latest = find(".bb-save-actions button"), find(".reply-jump")
        q.fill("Lighting")
        if not js:
            q.press("Enter")
        expect(find(".bb-record")).to_have_count(2)
        second.tap() if touch else second.press("Enter")
        expect(log).to_contain_text("spare lamp")
        expect(entries).to_have_count(6)
        if js:
            def notice(key="86"):
                page.evaluate("""id => window.dispatchEvent(new CustomEvent('reply-arrived', {detail:{id}}))""", key)

            def selection():
                return field.evaluate("el => [el.value, el.selectionStart, el.selectionEnd, el.selectionDirection, el.scrollTop]")

            draft = "The new lamp takes a smaller fitting.\n" * 8
            field.fill(draft)
            field.evaluate("""el => { el.setSelectionRange(237, 252, 'backward'); el.scrollTop = el.scrollHeight }""")
            field.scroll_into_view_if_needed()
            original = selection()
            assert original[:4] == [draft, 237, 252, "backward"] and original[4] > 0, original
            with stationary(page, draft="textarea", send=".bb-save-actions button"):
                notice("83")
                model.add("86", "Committee", "Two spares in the office.")
                notice()
                expect(entries).to_have_count(7)
            expect(field).to_be_focused()
            assert selection() == original
            assert model.reads == [dict(id="86", after="6")], model.reads
            assert not model.posts and not model.writes
            assert log.evaluate("el => el.scrollHeight - el.clientHeight - el.scrollTop <= 2")
            expect(latest).to_be_hidden()
            if screens:
                screens.mkdir(exist_ok=True, parents=True)
                page.screenshot(path=screens/f"conversation-{width}.png", full_page=True)
            log.evaluate("el => el.scrollTop = 0")
            # A failed final notice must be recoverable without another one.
            recovery = find(".reply-recovery")
            retry = recovery.get_by_role("button")
            model.add("86", "Committee", "The office closes at five.")
            page.route("**/updates?*", lambda route: route.fulfill(status=503), times=1)
            with stationary(page, draft="textarea", send=".bb-save-actions button"):
                with page.expect_request("**/updates?*") as failed:
                    notice()
                expect(recovery.get_by_role("alert")).to_be_visible()
                expect(retry).to_be_visible()
                expect(field).to_be_focused()
                expect(entries).to_have_count(7)
            assert selection() == original
            if screens:
                page.screenshot(path=screens/f"retry-{width}.png", full_page=True)
            retry.scroll_into_view_if_needed()
            with stationary(page, draft="textarea", send=".bb-save-actions button"):
                with page.expect_request("**/updates?*") as recovered:
                    retry.tap() if touch else retry.press("Enter")
                expect(recovery).to_be_hidden()
                expect(entries).to_have_count(8)
            assert recovered.value.url == failed.value.url
            assert model.reads[-1] == dict(id="86", after="7")
            expect(entries.last).to_contain_text("closes at five")
            expect(log).to_be_focused()
            expect(latest).to_be_visible()
            assert log.evaluate("el => el.scrollTop") == 0
            assert selection() == original
            assert not model.posts and not model.writes
            latest.click()
            expect(latest).to_be_hidden()
            expect(log).to_be_focused()
            assert log.evaluate("el => el.scrollHeight - el.clientHeight - el.scrollTop <= 2")
            # Hold an earlier response while a second update arrives.
            held = []
            page.route("**/updates?*", lambda route: held.append(route), times=1)
            model.add("86", "Committee", "The spares are labelled.")
            with page.expect_request("**/updates?*"):
                notice()
            page.wait_for_function("() => document.querySelector('.reply-window .htmx-request')")
            route = held.pop()
            response = route.fetch()
            model.add("86", "Member", "I will collect one.")
            notice()
            route.fulfill(response=response)
            expect(entries).to_have_count(10)
            assert model.reads[-2:] == [dict(id="86", after="8"), dict(id="86", after="9")], model.reads
            expect(entries.filter(has_text="labelled")).to_have_count(1)
            expect(entries.last).to_contain_text("collect one")
            # A later notice can also clear a transient failure without a retry.
            page.route("**/updates?*", lambda route: route.fulfill(status=503), times=1)
            with stationary(page, draft="textarea", send=".bb-save-actions button"):
                notice()
                expect(recovery).to_be_visible()
                notice()
                expect(recovery).to_be_hidden()
            expect(entries).to_have_count(10)
            assert log.evaluate("el => el.scrollHeight - el.clientHeight - el.scrollTop <= 2")
            assert not model.posts and not model.writes
            back.click()
            expect(second).to_be_focused()
            first.click()
            expect(log).to_contain_text("studio delivery")
            expect(log).not_to_contain_text("spares")
            expect(field).to_have_value("")
            back.click()
            expect(first).to_be_focused()
            second.click()
            expect(field).to_have_value(draft)
            expect(field).to_be_focused()
            assert selection() == original, (selection(), original)
            field.clear()
        submit.click()
        expect(find("#error-reply")).to_be_visible()
        expect(field).to_be_focused()
        assert not model.writes
        field.fill("That will help.")
        with page.expect_response(url+"save") as response:
            submit.click()
        assert response.value.status == 200
        assert ("hx-request" in response.value.request.headers) == js
        expect(find("[data-receipt]")).to_be_visible()
        expect(entries.last).to_contain_text("That will help.")
        expect(field).to_have_value("")
        if js:
            expect(field).to_be_focused()
        back.click()
        expect(second).to_be_focused()
        expect(second).to_contain_text("Open")
        expect(q).to_have_value("Lighting")
        second.click()
        expect(field).to_have_value("")
        expect(entries.filter(has_text="That will help.")).to_have_count(1)
        expect(find("[data-receipt]")).to_have_count(0)
        assert len(model.posts) == 2 and model.writes == [("save", "86")]
        assert not errors, errors
        page.close()
        print(browser.browser_type.name, width, "enhanced" if js else "native", "passed", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--browser", choices=("chromium", "webkit", "firefox"), default="chromium")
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
