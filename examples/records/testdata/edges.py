"""Check the example with awkward content, quick input and late responses."""
import argparse
import re
import shutil
import sys
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.parse import parse_qsl, urlsplit

from playwright.sync_api import expect, sync_playwright

from fixture import HERE, LABEL, PACKS, Exhibits, fixture

sys.path.insert(0, str(LABEL / "cmd/showcase"))
from review.movement import check_hit_area, filter_update
from review.spacing import check_single_line


class LongLabels(Exhibits):
    def response(self, params, post):
        data = super().response(params, post)
        data["Title"] = "Loans from the permanent collection"
        data["Organisation"] = "Association of independent regional galleries"
        data["Create"]["Label"] = "Add an exhibit to the collection"
        data["BackLabel"] = "Back to the permanent collection"
        data["Finder"]["Filters"][1]["Label"] = "Approved for the exhibition"
        data["Finder"]["Filters"][2]["Label"] = "Awaiting a replacement frame"
        data["Finder"]["SubmitLabel"] = "Find matching exhibits"
        data["Finder"]["SearchLabel"] = "Title or location in the gallery"
        if detail := data["Detail"]:
            detail["Evidence"] = [dict(Label="Available space above the fireplace", Value="125 centimetres"),
                                  dict(Label="Inventory reference", Value="SPR2027" * 5)]
            detail["SubmitLabel"] = "Record the exhibition decision"
            detail["Fields"]["Decision"]["Options"][1]["Label"] = "Defer until the new frame is fitted"
        return data


def check_size(browser, vendor, pack, screens):
    records = LongLabels(pack)
    if pack == "drydock":
        records.rows["C-12"] = ("Frame", "Workshop")
    records.rows["86"] = ("Willow" * 12, "Gallery east of the permanent collection")
    with fixture(vendor, records) as url:
        page = browser.new_page(viewport=dict(width=320, height=740), color_scheme="dark", reduced_motion="reduce")
        page.set_default_timeout(3000)
        page.goto(url + "?id=86")
        # Let long comparisons stack before a unit breaks inside a word.
        check_single_line(page, page.locator(".record-evidence dd").first)
        page.locator(".bb-record-back").click()
        expect(page.locator(".bb-record-list")).to_be_visible()
        if pack == "drydock":
            marker = page.locator('.bb-record[href*="id=C-12"] .bb-record-marker')
            check_single_line(page, marker)
        page.add_style_tag(content="html { font-size: 200% !important }")
        page.evaluate("document.fonts.ready")
        assert page.evaluate("matchMedia('(prefers-color-scheme:dark)').matches")
        assert page.evaluate("getComputedStyle(document.documentElement).fontSize") == "32px"

        def bounds(name):
            issues = page.evaluate("""() => {
                const failures = new Set()
                for (const el of document.querySelectorAll('.record-screen *')) {
                    if (!el.clientWidth || !el.getClientRects().length || el.matches('textarea, input')) continue
                    const box = el.getBoundingClientRect()
                    if (box.left < -1 || box.right > innerWidth + 1 || el.scrollWidth > el.clientWidth + 1)
                        failures.add(el.tagName + '.' + el.className)
                }
                return [...failures]
            }""")
            if screens:
                screens.mkdir(exist_ok=True, parents=True)
                page.screenshot(path=screens/f"{pack}-large-{name}.png", full_page=True)
            assert not issues, (pack, name, issues)

        bounds("start")
        page.locator('.bb-record[href*="id=86"]').click()
        expect(page.locator("textarea")).to_be_visible()
        bounds("edit")
        page.locator(".bb-save-actions button").click()
        expect(page.locator("[aria-invalid]").first).to_be_focused()
        expect(page.locator("#error-decision")).to_be_visible()
        bounds("error")
        page.locator(".bb-record-back").click()
        expect(page.locator('.bb-record[href*="id=86"]')).to_be_focused()
        assert not records.writes
        page.close()


def check_reads(browser, vendor):
    model = Exhibits("chartroom")
    with fixture(vendor, model) as url:
        page = browser.new_page()
        page.set_default_timeout(4000)
        page.goto(url)
        search, rows = page.locator("input[type=search]"), page.locator(".bb-record")
        requests = []
        def on_request(request):
            if request.url.startswith(url + "?"):
                requests.append(dict(parse_qsl(urlsplit(request.url).query)))
        page.on("request", on_request)
        search.focus()
        search.evaluate("""q => {
            q.value = 'O'
            q.dispatchEvent(new InputEvent("input", {isComposing:true, bubbles:true}))
        }""")
        # Let the 200 ms live search timer expire between characters.
        page.wait_for_timeout(350)
        assert not requests, requests
        search.evaluate("""q => {
            q.value = 'Orchard'
            q.dispatchEvent(new CompositionEvent('compositionend', {bubbles:true}))
        }""")
        expect(rows).to_have_count(1)
        search.fill("Willow")
        search.press("Enter")
        expect(rows).to_have_count(2)
        page.wait_for_timeout(350)
        assert [r.get("q") for r in requests] == ["Orchard", "Willow"], requests

        # Type and undo a character either side of a discarded response.
        # Use capture and bubble to stay inside the same input delay on slow runners.
        search.evaluate("""q => {
            function type(value) {
                q.value = value;
                q.dispatchEvent(new InputEvent("input", {bubbles:true}));
            }
            document.addEventListener("htmx:beforeSwap", () => type("Atriumx"),
                {once:true, capture:true});
            document.addEventListener("htmx:beforeSwap", () => type("Atrium"), {once:true});
        }""")
        search.fill("Atrium")
        expect(rows).to_have_count(1)
        expect(rows.first).to_have_attribute("href", re.compile(r"\bid=90\b"))
        expect(search).to_have_value("Atrium")
        expect(search).to_be_focused()
        assert [r.get("q") for r in requests[2:]] == ["Atrium", "Atrium"], requests
        search.fill("Willow")
        expect(rows).to_have_count(2)

        # A slow read returning as the next query is typed cannot replace the list.
        delayed = []
        page.route("**/?q=Atrium*", lambda route: delayed.append(route))
        with page.expect_request("**/?q=Atrium*"):
            search.fill("Atrium")
        page.wait_for_function("() => document.querySelector('.htmx-request')")
        # Have the response ready before starting the next input delay.
        # Checking the final row alone misses a stale result that flashed first.
        route = delayed.pop()
        earlier = route.fetch()
        swaps = page.evaluate_handle("""() => {
            const seen = [];
            function record(event) {
                if (event.target.matches('.bb-records')) {
                    seen.push(event.detail.requestConfig.parameters.q);
                }
            }
            document.addEventListener('htmx:afterSwap', record);
            return () => {
                document.removeEventListener('htmx:afterSwap', record);
                return seen;
            };
        }""")
        with filter_update(page, results=".bb-records", search="input[type=search]"):
            search.fill("East wing")
            with page.expect_response("**/?q=Atrium*"):
                route.fulfill(response=earlier)
            expect(rows).to_have_count(1)
            expect(rows.first).to_contain_text("East wing")
        observed = swaps.evaluate("stop => stop()")
        swaps.dispose()
        assert observed == ["East wing"], observed
        expect(search).to_be_focused()

        # A quick open must carry the text already visible in the input.
        search.fill("Willow")
        rows.first.click()
        expect(page.locator("textarea")).to_be_visible()
        page.wait_for_timeout(350)
        expect(page.locator("textarea")).to_be_visible()
        expect(rows).to_have_count(2)
        assert requests[-1] == dict(q="Willow", id="86"), requests
        page.route("**/?q=error*", lambda route: route.fulfill(status=503))
        search.fill("error")
        expect(page.locator("[data-read-error]")).to_be_visible()
        expect(page.locator("textarea")).to_be_visible()
        page.unroute("**/?q=error*")
        search.press("Enter")
        expect(page.locator(".bb-empty")).to_be_visible()
        expect(page.locator("[data-read-error]")).to_be_hidden()
        assert not model.writes
        page.close()


def check_embedded(browser, vendor, width, height):
    """Use a host with its own top and bottom navigation, without the example masthead."""
    model = Exhibits("chartroom")
    with fixture(vendor, model) as url:
        page = browser.new_page(viewport={"width": width, "height": height})
        page.goto(url + "?q=Willow")
        page.evaluate("""() => {
            document.body.classList.remove("records-example")
            document.querySelector(".record-masthead")?.remove()
        }""")
        page.add_style_tag(content="""
            html { scroll-padding-block: 60px 64px }
            body { margin: 0; padding: 60px 16px 64px }
            body::before, body::after { content: ""; position: fixed; inset-inline: 0; z-index: 5 }
            body::before { top: 0; height: 60px }
            body::after { bottom: 0; height: 64px }
        """)
        page.evaluate("document.fonts.ready")

        def clear(target):
            # Measure before the next click. Playwright can otherwise reveal a hidden target.
            box = target.bounding_box()
            assert box and box["y"] >= 60 and box["y"] + box["height"] <= height - 64, box
            check_hit_area(page, target)

        row = page.locator('.bb-record[href*="id=86"]')
        row.click()
        heading = page.locator(".bb-record-detail h2")
        expect(heading).to_be_focused()
        clear(heading)
        clear(page.locator(".bb-record-back"))
        page.locator('[name=decision][value=Defer]').check()
        submit = page.locator(".bb-save-actions button")
        submit.click()
        note = page.locator('[name=note]')
        expect(note).to_be_focused()
        clear(page.locator(".bb-field").filter(has=note))
        note.fill("Borrow a frame")
        submit.click()
        receipt = page.locator(".bb-editor-saved")
        expect(receipt).to_be_focused()
        clear(receipt)
        page.locator(".bb-record-back").click()
        expect(row).to_be_focused()
        clear(row)
        assert model.writes == [("save", "86")]
        page.close()


def check_dropdown(browser, vendor):
    # Deliberately give a dropdown the two choices from a radio group.
    # Neither a native submission nor an enhanced one should invent a decision.
    with TemporaryDirectory() as tmp:
        directory = Path(tmp)
        for name in ("page.html", "controls.html", "records.js", "records.css"):
            shutil.copy(HERE / name, directory / name)
        fields = (HERE / "fields.html").read_text().replace('"record-choice"', '"record-select"')
        (directory / "fields.html").write_text(fields)
        for scripts in (True, False):
            model = Exhibits("chartroom")
            with fixture(vendor, model, directory) as url:
                page = browser.new_page(java_script_enabled=scripts)
                page.goto(url + "?id=86")
                dropdown = page.locator("select")
                save = page.locator(".bb-save-actions button")
                expect(dropdown).to_have_value("")
                save.click()
                expect(page.locator("#error-decision")).to_be_visible()
                expect(dropdown).to_be_focused()
                assert model.posts[0]["decision"] == "" and not model.writes
                dropdown.select_option(value="Display")
                save.click()
                expect(page.locator(".bb-editor-saved")).to_be_visible()
                assert model.writes == [("save", "86")]
                page.locator('a[href*="mode=edit"]').click()
                expect(dropdown).to_have_value("Display")
                page.close()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--browser", choices=("chromium", "webkit", "firefox"), default="chromium")
    parser.add_argument("--screens", type=Path)
    args = parser.parse_args()
    vendor = args.gas.resolve() / "internal/web/static/js/vendor"
    with sync_playwright() as playwright:
        browser = getattr(playwright, args.browser).launch()
        check_embedded(browser, vendor, 320, 480)
        check_embedded(browser, vendor, 1280, 420)
        print(args.browser, "embedded focus and return passed", flush=True)
        check_dropdown(browser, vendor)
        print(args.browser, 'unanswered native and enhanced selections passed', flush=True)
        check_reads(browser, vendor)
        print(args.browser, "live input and late replies passed", flush=True)
        for pack in PACKS:
            check_size(browser, vendor, pack, args.screens)
            print(args.browser, pack, "enlarged text and long labels passed", flush=True)
        browser.close()


if __name__ == "__main__":
    main()
