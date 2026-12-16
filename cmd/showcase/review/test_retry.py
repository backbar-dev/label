"""Exercise a rejection followed by a lost reply on the same form."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .records import check_save_retry


class RetryTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        fixture = Path(tmp.name) / "index.html"
        fixture.write_text("""
          <input value="A"><p hidden>Invalid</p><button>Save</button>
          <aside hidden>Retry</aside><strong hidden>Saved</strong>
          <script>
          const field = document.querySelector('input')
          const error = document.querySelector('p')
          const retry = document.querySelector('aside')
          window.state = [{one: 'A', two: 'B'}, 0]
          document.querySelector('button').onclick = () => {
            if (!field.value) {
              field.setAttribute('aria-invalid', 'true')
              error.hidden = false
              if (window.fault === 'write') state[1]++
              return
            }
            if (window.drop) {
              window.drop = false
              state[0].one = field.value
              state[1]++
              if (window.fault !== 'message') error.hidden = true
              if (window.fault !== 'attribute') field.removeAttribute('aria-invalid')
              retry.hidden = false
              return
            }
            retry.hidden = true
            document.querySelector('strong').hidden = false
          }
          </script>
        """)
        cls.url = fixture.as_uri()
        pw = sync_playwright().start()
        cls.addClassCleanup(pw.stop)
        cls.browser = pw.chromium.launch()
        cls.addClassCleanup(cls.browser.close)

    def exercise(self, fault=None):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        page.evaluate("fault => window.fault = fault", fault)
        check_save_retry(
            page, field=page.locator("input"), submit=page.locator("button"),
            alert=page.locator("aside"), confirmation=page.locator("strong"),
            record_id="one", value="C", rejected="", error=page.locator("p"),
            snapshot=lambda: tuple(page.evaluate("window.state")),
            drop_reply=lambda: page.evaluate("window.drop = true"),
        )

    def test_corrected(self):
        self.exercise()

    def test_detects_faults(self):
        for fault in ("write", "message", "attribute"):
            with self.subTest(fault=fault), self.assertRaises(AssertionError):
                self.exercise(fault)
