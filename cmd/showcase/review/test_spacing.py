"""Exercise the review checks against disposable layout and focus defects."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .records import check_record_context, check_rejection, record_has_focus
from .spacing import check_single_line, measure_spacing, spacing_findings


class SpacingTest(unittest.TestCase):
    def test_split_and_clipped_label(self):
        with tempfile.TemporaryDirectory() as directory, sync_playwright() as pw:
            path = Path(directory) / "index.html"
            path.write_text("""
                <div style="font: 16px/.95 monospace; width: 7ch; overflow-wrap: anywhere">Caption</div>
            """)
            browser = pw.chromium.launch()
            page = browser.new_page()
            page.goto(path.as_uri())
            label = page.locator("div")
            check_single_line(page, label)
            label.evaluate("el => el.style.width = '6ch'")
            with self.assertRaisesRegex(AssertionError, "wraps"):
                check_single_line(page, label)
            label.evaluate("el => { el.style.whiteSpace = 'nowrap'; el.style.overflow = 'hidden' }")
            with self.assertRaisesRegex(AssertionError, "outside"):
                check_single_line(page, label)
            label.evaluate("el => el.style.display = 'none'")
            with self.assertRaisesRegex(AssertionError, "visible"):
                check_single_line(page, label)
            browser.close()

    def test_layout_and_focus(self):
        with tempfile.TemporaryDirectory() as directory, sync_playwright() as pw:
            path = Path(directory) / "index.html"
            path.write_text("""
                <style>
                  body { margin: 0; width: 360px }
                  header { height: 60px }
                  form { margin: 16px 0; padding: 16px }
                  a { display: grid; grid-template-columns: 40px 1fr;
                      margin-bottom: 8px; padding: 12px }
                </style>
                <header>Roster</header>
                <form><input type="search"></form>
                <a href="#a"><span>1</span><strong>Morning</strong></a>
                <a href="#b"><span>2</span><strong>Evening</strong></a>
                <a href="#c"><span>3</span><strong>Evening</strong></a>
            """)
            browser = pw.chromium.launch()
            page = browser.new_page()
            page.goto(path.as_uri())

            def inspect():
                data = measure_spacing(page, heading="header", finder="form", search="input",
                                       rows="a", marker="span", title="strong")
                return spacing_findings(data, min_heading_gap=8, max_title_fraction=1/3,
                                        max_marker_gap=64)

            self.assertEqual(inspect(), [])
            row = page.get_by_role("link", name="1 Morning")
            self.assertFalse(record_has_focus(page, row))
            row.focus()
            self.assertTrue(record_has_focus(page, row))
            # A focused row can be entirely below the viewport after reflow.
            row.evaluate("e => e.style.transform = 'translateY(110vh)'")
            self.assertFalse(record_has_focus(page, row))
            self.assertEqual(page.evaluate("scrollY"), 0)
            row.evaluate("""e => {
                e.style.transform = '';
                const top = e.getBoundingClientRect().top;
                e.style.transform = `translateY(${innerHeight - 10 - top}px)`;
            }""")
            self.assertTrue(record_has_focus(page, row))
            row.evaluate("e => e.style.transform = ''")
            self.assertFalse(record_has_focus(page, page.locator("a")))
            self.assertFalse(record_has_focus(page, page.locator("a").last))
            page.locator("form").evaluate("e => e.style.marginTop = '0'")
            self.assertEqual(inspect(), ["heading separation"])
            page.reload()
            page.locator("a").first.evaluate("e => e.style.gridTemplateColumns = '128px 1fr'")
            self.assertEqual(inspect(), ["space before title", "marker separation",
                                         "inconsistent titleInset"])
            page.reload()
            page.locator("a").first.evaluate("e => e.style.marginBottom = '24px'")
            self.assertEqual(inspect(), ["row rhythm"])
            page.reload()
            self.assertEqual(inspect(), [])
            browser.close()

    def test_record_error_keeps_field_and_action_still(self):
        ui = Path(__file__).resolve().parents[3] / "ui"
        with sync_playwright() as pw:
            browser = pw.chromium.launch()
            page = browser.new_page(viewport={"width": 390, "height": 844})
            page.set_content("""
                <main class="bb-ui"><div class="bb-record-detail">
                  <label class="bb-field">Reason<textarea rows="3"></textarea></label>
                  <button>Return</button>
                </div></main>
            """)
            page.add_style_tag(path=ui.parent / "brands/atlas/brand.css")
            for name in ("common", "controls", "finder"):
                page.add_style_tag(path=ui / (name + ".css"))
            field = page.locator("textarea")
            action = page.locator("button")
            for colors in ("none", "active"):
                page.emulate_media(forced_colors=colors)
                before = field.bounding_box(), action.bounding_box()
                field.evaluate("e => e.setAttribute('aria-invalid', 'true')")
                self.assertEqual(field.evaluate("e => getComputedStyle(e).borderTopWidth"), "2px")
                self.assertEqual((field.bounding_box(), action.bounding_box()), before)
                field.evaluate("e => e.removeAttribute('aria-invalid')")
                self.assertEqual((field.bounding_box(), action.bounding_box()), before)
            browser.close()

    def test_rejected_draft(self):
        with tempfile.TemporaryDirectory() as directory, sync_playwright() as pw:
            path = Path(directory) / "index.html"
            path.write_text("""
                <input value="A" aria-invalid="true" aria-describedby="error hint">
                <p id="error">Invalid</p><p id="hint">Hint</p>
                <textarea>Later edit</textarea>
            """)
            browser = pw.chromium.launch()
            page = browser.new_page()
            page.goto(path.as_uri())
            field = page.locator("input")
            field.focus()
            args = dict(field=field, error=page.locator("#error"), value="A")
            check_rejection(page, **args)
            note = page.locator("textarea")
            check_rejection(page, **args, retained=[(note, "Later edit")])
            note.evaluate("e => e.value = ''")
            check_rejection(page, **args, retained=[(note, "")])
            note.evaluate("e => e.value = 'Original'")
            with self.assertRaisesRegex(AssertionError, "Original"):
                check_rejection(page, **args, retained=[(note, "")])
            note.fill("Later edit")
            check_rejection(page, **args, active_edit=(note, "Later edit"))
            note.fill("")
            with self.assertRaisesRegex(AssertionError, "Later edit"):
                check_rejection(page, **args, active_edit=(note, "Later edit"))
            check_rejection(page, **args, active_edit=(note, ""))
            field.focus()
            with self.assertRaisesRegex(AssertionError, "focused"):
                check_rejection(page, **args, active_edit=(note, ""))
            field.evaluate("e => e.setAttribute('aria-describedby', 'hint error')")
            with self.assertRaisesRegex(AssertionError, "before the hint"):
                check_rejection(page, **args)
            browser.close()

    def test_phone_record_context(self):
        with tempfile.TemporaryDirectory() as directory, sync_playwright() as pw:
            path = Path(directory) / "index.html"
            path.write_text("""
                <button>Back</button><h2>Practice</h2>
                <style>h2 { height: 700px; line-height: 32px }</style>
            """)
            browser = pw.chromium.launch()
            page = browser.new_page(viewport={"width": 320, "height": 568})
            page.goto(path.as_uri())
            back, heading = page.locator("button"), page.locator("h2")
            check_record_context(page, back=back, heading=heading)
            for top in ("-8px", "550px"):
                heading.evaluate("(e, top) => e.style.cssText = 'position:fixed;margin:0;top:' + top", top)
                with self.assertRaisesRegex(AssertionError, "start of the record"):
                    check_record_context(page, back=back, heading=heading)
            heading.evaluate("e => e.removeAttribute('style')")
            back.evaluate("e => e.style.cssText = 'position:fixed;top:-5px'")
            self.assertTrue(back.is_visible())
            with self.assertRaisesRegex(AssertionError, "viewport"):
                check_record_context(page, back=back, heading=heading)
            browser.close()
