"""Prove that a restored toolbar can still fail the interaction check."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .movement import filter_update


class FilterUpdateTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        fixture = Path(tmp.name) / "index.html"
        fixture.write_text('<input id="q"><div id="matches"><button>One</button></div>')
        cls.url = fixture.as_uri()
        pw = sync_playwright().start()
        cls.addClassCleanup(pw.stop)
        cls.browser = pw.chromium.launch()
        cls.addClassCleanup(cls.browser.close)

    def setUp(self):
        self.page = self.browser.new_page()
        self.addCleanup(self.page.close)
        self.page.goto(self.url)
        self.page.locator("#q").focus()

    def watch(self):
        return filter_update(self.page, results="#matches", search="#q")

    def test_replace_results(self):
        with self.watch():
            self.page.locator("#matches").evaluate("el => el.replaceChildren()")

    def test_temporary_change(self):
        field = self.page.locator("#q")
        start = field.bounding_box()
        for css, reason in [("transform:translateX(8px)", "search.x"),
                            ("visibility:hidden", "missing.*search"),
                            ("opacity:0", "missing.*search")]:
            with self.subTest(css=css):
                with self.assertRaisesRegex(AssertionError, reason), self.watch():
                    field.evaluate("""async (field, css) => {
                        field.style.cssText = css;
                        await new Promise(resolve => requestAnimationFrame(
                            () => requestAnimationFrame(resolve)));
                        field.removeAttribute('style');
                    }""", css)
                self.assertEqual(field.bounding_box(), start)
                self.assertTrue(field.evaluate("el => el.checkVisibility({visibilityProperty: true, opacityProperty: true})"))

    def test_fleeting_result_focus(self):
        with self.assertRaisesRegex(AssertionError, "focus into the results"), self.watch():
            self.page.evaluate("""() => {
                document.querySelector('button').focus();
                document.querySelector('#q').focus();
            }""")

    def test_late_editor_without_focus(self):
        def watch():
            return filter_update(self.page, results="#matches", absent=".editor", search="#q")

        with watch():
            self.page.locator("#matches").evaluate("el => el.innerHTML = '<p>Empty</p>'")
        with self.assertRaisesRegex(AssertionError, "excluded result"), watch():
            self.page.locator("#matches").evaluate("""el => {
                el.innerHTML = '<section><input class="editor"></section>';
                el.replaceChildren();
            }""")
