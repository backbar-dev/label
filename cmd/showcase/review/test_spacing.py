"""Exercise the review checks against disposable layout and focus defects."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .records import record_has_focus
from .spacing import measure_spacing, spacing_findings


class SpacingTest(unittest.TestCase):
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
