"""Check a new reading, its history, the saved result and the next channel."""
import argparse
import sys
from contextlib import nullcontext
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

from studio import HERE, Studio, studio

sys.path.insert(0, str(HERE.parents[1] / "cmd/showcase"))
from review.movement import check_hit_area, stationary
from viewport import check_choice_label, check_clear, check_masthead


def check(browser, vendor, width, height, scripts, large, screens):
    model = Studio()
    touch = width < 720
    name = f"{width}-{height}-" + ("large" if large else "enhanced" if scripts else "native")
    with studio(vendor, model) as url:
        page = browser.new_page(viewport=dict(width=width, height=height), has_touch=touch,
                                java_script_enabled=scripts, color_scheme="dark" if large or width == 1440 else "light",
                                reduced_motion="reduce" if touch else "no-preference")
        failures = []
        page.on("pageerror", lambda e: failures.append(str(e)))
        page.on("response", lambda r: failures.append((r.url, r.status)) if r.status >= 400 and r.status != 422 else None)
        page.set_default_timeout(4000)
        page.goto(url)
        if large:
            page.add_style_tag(content="html { font-size: 200% }")
        page.evaluate("document.fonts.ready")
        find = page.locator
        exact, values = find(".history summary"), find(".history dl")
        previous, field = find(".record-evidence dd").first, find('[name="peak"]')
        back, search = find(".bb-record-back"), find("input[type=search]")
        first, second = [find(f'.bb-record[href*="id={key}"]') for key in ("83", "86")]
        save = find(".bb-save-actions button")

        def view(stage):
            assert not failures, failures
            issues = page.evaluate("""() => {
                const bad = []
                for (const el of document.querySelectorAll('.record-screen *')) {
                    if (el.clientWidth < 3 || !el.getClientRects().length || el.matches("input, svg, use")) continue
                    const r = el.getBoundingClientRect()
                    if (r.left < -1 || r.right > innerWidth + 1 || el.scrollWidth > el.clientWidth + 2)
                        bad.push([el.localName, el.className, el.scrollWidth, el.clientWidth])
                }
                return bad
            }""")
            if screens:
                screens.mkdir(exist_ok=True, parents=True)
                page.screenshot(path=screens/f"readings-{name}-{stage}.png", full_page=True, animations="disabled")
            assert not issues, (name, stage, issues)

        def press(control):
            control.tap() if touch else control.click()

        def submit(status):
            with page.expect_response(url+"save") as response:
                press(save)
            assert response.value.status == status
            assert ("hx-request" in response.value.request.headers) == scripts

        expect(previous).to_have_text("−8.4 dBFS")
        expect(field).to_have_value("")
        check_choice_label(page, "Input gain")
        view("open")
        if not touch and scripts:
            check_masthead(page, save)
        check_hit_area(page, back)
        if not large:
            check_hit_area(page, exact)
        if not touch:
            expect(save).to_be_in_viewport(ratio=1)
        held = dict(field='[name="peak"]', action=".bb-save-actions button", label=".history summary")
        # Without scripts Chromium also stops the animation-frame sampler.
        # Measure at each state as well as between frames where supported.
        def boxes():
            return [find(css).bounding_box() for css in held.values()] + [page.evaluate("scrollY")]

        before = boxes()
        for opening in (True, False):
            with stationary(page, **held) if scripts and not large else nullcontext():
                press(exact)
                if opening:
                    expect(values).to_be_visible()
                else:
                    expect(values).to_be_hidden()
            if not large:
                assert boxes() == before, (name, before, boxes())
            if opening:
                expect(values.locator("dd")).to_have_count(10)
                expect(values.locator("dd").last).to_have_text("−8.4")
                view("values")
        assert not model.posts
        if scripts:
            field.fill("-10.5")
            press(back)
            expect(second).to_be_focused()
            press(first)
            expect(previous).to_have_text("−12.2 dBFS")
            press(back)
            press(second)
            expect(field).to_have_value("-10.5")
            assert not model.posts
        field.fill("6")
        press(find('label:has([value="Adjust"])'))
        submit(422)
        expect(field).to_be_focused()
        if scripts and not large:
            check_clear(page, field)
        expect(find("#error-peak")).to_be_visible()
        expect(find('[value="Adjust"]')).to_be_checked()
        expect(previous).to_have_text("−8.4 dBFS")
        assert not model.writes
        view("rejected")
        field.fill("-10.5")
        submit(200)
        expect(find(".bb-editor-saved")).to_have_text("Check saved")
        expect(find(".record-facts")).to_contain_text("Adjust")
        expect(second).to_contain_text("−10.5 dBFS")
        expect(first).to_contain_text("−12.0 dBFS")
        expect(second).to_contain_text("Adjust gain")
        view("saved")
        press(find('a[href*="mode=edit"]'))
        expect(field).to_have_value("-10.5")
        field.fill("0")
        press(find("[data-cancel]"))
        expect(find(".record-facts")).to_contain_text("−10.5 dBFS")
        press(find(".record-actions .bb-button--primary"))
        expect(find(".reading-heading")).to_contain_text("Acoustic guitar")
        expect(field).to_have_value("")
        press(back)
        expect(find('.bb-record[href*="id=90"]')).to_be_focused()
        view("queue")
        press(find('.bb-record[href*="id=92"]'))
        expect(previous).to_have_text("0.0 dBFS")
        press(back)
        press(find('.bb-record[href*="id=96"]'))
        expect(previous).to_have_text("No reading")
        expect(find(".history")).to_have_count(0)
        press(back)
        last = find('.bb-record[href*="id=96"]')
        expect(last).to_be_focused()
        if scripts and not large:
            check_clear(page, last)
        if scripts and not touch:
            with stationary(page, search="input[type=search]", filter=".record-find fieldset"):
                search.fill("nothing")
                expect(find(".bb-empty")).to_be_visible()
        search.fill("lead")
        if not scripts:
            search.press("Enter")
        expect(find(".bb-record")).to_have_count(2)
        assert model.writes == [("save", "86")] and len(model.posts) == 2
        assert model.values["86"]["peak"] == "-10.5" and model.values["86"]["gain"] == "Adjust"
        assert not failures, failures
        page.close()
        print(browser.browser_type.name, name, "passed", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--browser", choices=("chromium", "webkit", "firefox"), default="chromium")
    parser.add_argument("--screens", type=Path)
    args = parser.parse_args()
    vendor = args.gas.resolve() / "internal/web/static/js/vendor"
    with sync_playwright() as pw:
        browser = getattr(pw, args.browser).launch()
        for size in [(1280, 720, True, False), (1440, 900, True, False), (320, 700, True, False),
                     (390, 844, False, False), (320, 740, True, True)]:
            check(browser, vendor, *size, args.screens)
        browser.close()
