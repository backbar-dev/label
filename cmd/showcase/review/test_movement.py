"""Prove that a restored toolbar can still fail the interaction check."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .movement import check_focus_ring, check_hit_area, filter_update, stationary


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

    def test_stationary_field_insets(self):
        self.page.set_content("""
            <style>
              input, textarea { box-sizing:border-box; width:200px; height:80px;
                                padding:10px; border:1px solid }
              [aria-invalid=true] { border-width:2px; padding:9px }
            </style>
            <input type="search"><textarea></textarea>
        """)
        with stationary(self.page, query="input", note="textarea"):
            self.page.evaluate("""() => document.querySelectorAll('input,textarea')
                .forEach(e => e.setAttribute('aria-invalid', 'true'))""")
        for selector, edge in [("input", "Left"), ("textarea", "Top")]:
            with self.subTest(selector=selector):
                field = self.page.locator(selector)
                before = field.bounding_box()
                with self.assertRaisesRegex(AssertionError, "field.inset" + edge):
                    with stationary(self.page, field=selector):
                        field.evaluate("""(e, edge) => new Promise(resolve => {
                            e.style['padding' + edge] = '16px';
                            requestAnimationFrame(() => requestAnimationFrame(() => {
                                e.removeAttribute('style');
                                resolve();
                            }));
                        })""", edge)
                self.assertEqual(field.bounding_box(), before)

    def test_clear_link_and_invisible_obstruction(self):
        self.page.set_content("""
            <a href="#return" style="display:block;width:160px;height:48px">
              <span style="display:block;height:100%">Return</span>
            </a>
            <div id="cover" style="position:absolute;top:8px;left:168px;height:48px"></div>
        """)
        back, cover = self.page.locator("a"), self.page.locator("#cover")
        before = back.bounding_box()
        check_hit_area(self.page, back)
        # The link neither moves nor changes visually. Even a centre click still works.
        cover.evaluate("e => { e.style.left = '120px'; e.style.paddingLeft = '48px' }")
        self.assertEqual(back.bounding_box(), before)
        with self.assertRaisesRegex(AssertionError, "covered at 80%, 50% by div#cover"):
            check_hit_area(self.page, back)
        self.assertEqual(self.page.url, self.url)
        cover.evaluate("e => e.style.pointerEvents = 'none'")
        check_hit_area(self.page, back)

    def test_focus_ring(self):
        self.page.set_content("""
            <div style="height:120px; overflow:auto; position:relative">
              <button style="margin:20px; height:40px; outline:3px solid; outline-offset:3px">One</button>
              <footer style="position:absolute; inset:70px 0 0">Actions</footer>
            </div>
        """)
        self.page.keyboard.press("Tab")
        button = self.page.locator("button")
        args = dict(control=button, pane="div", footer="footer")
        check_focus_ring(self.page, **args)
        self.page.locator("footer").evaluate("e => e.style.top = '63px'")
        with self.assertRaisesRegex(AssertionError, "overlaps footer"):
            check_focus_ring(self.page, **args)
        button.evaluate("e => e.style.marginTop = '3px'")
        with self.assertRaisesRegex(AssertionError, "clipped by pane"):
            check_focus_ring(self.page, **args)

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
