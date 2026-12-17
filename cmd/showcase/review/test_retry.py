"""Exercise a rejection followed by a lost reply on the same form."""
import tempfile
import unittest
from pathlib import Path

from playwright.sync_api import sync_playwright

from .records import check_draft_retry, check_interrupted_decision, check_records, check_rejection, check_save_conflict, check_save_retry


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
          field.oninput = () => {
            if (window.fault === 'late') return
            error.hidden = true
            field.removeAttribute('aria-invalid')
          }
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
              error.hidden = window.fault !== 'message'
              if (window.fault === 'attribute') field.setAttribute('aria-invalid', 'true')
              if (window.fault !== 'silent') document.querySelector('button').textContent = 'Retry'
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
            retry=page.get_by_role("button", name="Retry"),
            record_id="one", value="C", rejected="", error=page.locator("p"),
            snapshot=lambda: tuple(page.evaluate("window.state")),
            drop_reply=lambda: page.evaluate("window.drop = true"),
        )

    def test_correction_has_one_focus_target(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        page.set_content("""
            <form>
              <textarea autofocus aria-invalid="true" aria-describedby="error"></textarea>
              <p id="error">Give a reason.</p>
              <input type="radio" name="choice">
              <dialog><button autofocus>Close</button></dialog>
            </form>
        """)
        field = page.locator("textarea")
        field.focus()
        error = page.locator("#error")
        check_rejection(page, field=field, error=error, value="")
        # The intended field still has focus, masking the competing target.
        page.locator("input").evaluate("e => e.autofocus = true")
        with self.assertRaisesRegex(AssertionError, "autofocus"):
            check_rejection(page, field=field, error=error, value="")
        field.evaluate("e => e.autofocus = false")
        with self.assertRaisesRegex(AssertionError, "autofocus"):
            check_rejection(page, field=field, error=error, value="")
        page.locator("input").evaluate("e => e.autofocus = false")
        check_rejection(page, field=field, error=error, value="")

    def test_rejected_draft_keeps_submitted_choice(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        page.set_content("""
            <form>
              <input type="radio" name="choice" value="now">
              <input type="radio" name="choice" value="later" checked>
              <input type="checkbox" value="notify" checked>
              <textarea aria-invalid="true" aria-describedby="error"></textarea>
              <p id="error">Give a reason.</p>
            </form>
        """)
        field = page.locator("textarea")
        field.focus()
        for value in ("later", "notify"):
            with self.subTest(value=value):
                control = page.locator(f'input[value="{value}"]')
                args = dict(field=field, error=page.locator("#error"), value="",
                            retained=[(control, value)])
                check_rejection(page, **args)
                # Losing the selection leaves the submitted value in the markup.
                control.evaluate("e => e.checked = false")
                with self.assertRaisesRegex(AssertionError, "checked"):
                    check_rejection(page, **args)

    def test_corrected(self):
        self.exercise()

    def test_detects_faults(self):
        for fault in ("write", "message", "attribute", "late", "silent"):
            with self.subTest(fault=fault), self.assertRaises(AssertionError):
                self.exercise(fault)

    def test_confirmed_conflict(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        page.set_content("""
          <textarea>Later draft</textarea><button disabled>Save</button>
          <input type="checkbox" value="notify" checked>
          <p role="alert">Record changed</p>
        """)
        field = page.locator("textarea")
        save = page.locator("button")
        args = dict(alert=page.get_by_role("alert"), message="Record changed",
                    submit=save, retry=page.get_by_role("button", name="Retry"),
                    retained=[(field, "Later draft")], snapshot=lambda: ({"a": "First"}, 1),
                    before=({"a": "First"}, 1))
        choice = page.locator("input")
        args["retained"].append((choice, "notify"))
        check_save_conflict(page, **args)
        choice.uncheck()
        with self.assertRaisesRegex(AssertionError, "checked"):
            check_save_conflict(page, **args)
        choice.check()
        with self.assertRaisesRegex(AssertionError, "storage"):
            check_save_conflict(page, **dict(args, before=({"a": "First"}, 0)))
        field.evaluate("e => e.inert = true")
        with self.assertRaisesRegex(AssertionError, "inaccessible"):
            check_save_conflict(page, **args)
        field.evaluate("e => e.inert = false")
        save.evaluate("e => e.disabled = false")
        with self.assertRaisesRegex(AssertionError, "submission"):
            check_save_conflict(page, **args)
        save.evaluate("e => e.textContent = 'Retry'")
        with self.assertRaisesRegex(AssertionError, "retry"):
            check_save_conflict(page, **args)

    def test_interrupted_decision(self):
        page = self.browser.new_page(viewport={"width": 320, "height": 420})
        self.addCleanup(page.close)
        page.goto(self.url)
        page.set_content("""
            <p role="alert">Unknown outcome</p>
            <button id="retry">Retry</button><button id="other" disabled>Other</button>
            <aside hidden>Empty</aside><strong hidden>Saved</strong>
        """)
        args = dict(alert=page.get_by_role("alert"), retry=page.locator("#retry"),
                    alternative=page.locator("#other"), empty=page.locator("aside"),
                    confirmation=page.locator("strong"))
        check_interrupted_decision(page, **args)
        for key in ("alert", "retry"):
            with self.subTest(control=key):
                control = args[key]
                control.evaluate("e => e.style.cssText = 'position:fixed;top:-8px;margin:0'")
                self.assertTrue(control.is_visible())
                with self.assertRaisesRegex(AssertionError, "viewport"):
                    check_interrupted_decision(page, **args)
                control.evaluate("e => e.removeAttribute('style')")

        page.locator("#other").evaluate("button => button.disabled = false")
        with self.assertRaisesRegex(AssertionError, "competing decision"):
            check_interrupted_decision(page, **args)
        page.locator("#other").evaluate("button => button.remove()")
        check_interrupted_decision(page, **args)
        for selector in ("aside", "strong"):
            with self.subTest(selector=selector), self.assertRaises(AssertionError):
                page.locator(selector).evaluate("node => node.hidden = false")
                check_interrupted_decision(page, **args)
            page.locator(selector).evaluate("node => node.hidden = true")

    def test_retry_preserves_later_draft(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        for value, count in (("B", 1), ("C", 1), ("B", 2)):
            with self.subTest(value=value, count=count):
                page.set_content("""
                    <input value="C">
                    <button id="retry" onclick="this.hidden=true; document.querySelector('#save').disabled=false">Retry</button>
                    <button id="save" disabled>Save</button>
                """)
                args = dict(field=page.locator("input"), retry=page.locator("#retry"),
                            save=page.locator("#save"), original="B", draft="C",
                            record_id="one", before=({"one": "A"}, 0),
                            snapshot=lambda: ({"one": value}, count))
                if value == "B" and count == 1:
                    check_draft_retry(page, **args)
                else:
                    with self.assertRaisesRegex(AssertionError, "original value"):
                        check_draft_retry(page, **args)

    def test_second_draft_field(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        for fault in ("none", "lost", "copied"):
            with self.subTest(fault=fault):
                page.set_content("""
                    <input id="search" oninput="document.querySelector('section').hidden=!!this.value">
                    <section>
                      <button id="first">First</button><button id="second">Second</button>
                      <form><input id="name"><textarea id="note"></textarea></form>
                    </section>
                """)
                page.evaluate("""fault => {
                    const name = document.querySelector('#name')
                    const note = document.querySelector('#note')
                    let values = ['', '']
                    document.querySelector('#second').onclick = () => {
                        values = [name.value, note.value]
                        name.value = fault === 'copied' ? note.value : ''
                        note.value = ''
                    }
                    document.querySelector('#first').onclick = () => {
                        name.value = values[0]
                        note.value = fault === 'lost' ? '' : values[1]
                    }
                }""", fault)
                args = dict(first=page.locator('#first'), second=page.locator('#second'),
                            detail=page.locator('form'), search=page.locator('#search'),
                            field=page.locator('#name'), extra_fields=(page.locator('#note'),))
                if fault == "none":
                    check_records(page, **args)
                else:
                    with self.assertRaisesRegex(AssertionError, "value"):
                        check_records(page, **args)

    def test_detail_changes_app_layout(self):
        page = self.browser.new_page()
        self.addCleanup(page.close)
        page.goto(self.url)
        for action, selector, style, name in [
            ("open", "section", "margin-left: 12px", "first row"),
            ("open", "#search", "width: 80px", "search"),
            ("back", "#two", "width: 100px", "second row"),
        ]:
            with self.subTest(action=action, selector=selector):
                page.set_content("""
                    <input id="search">
                    <section><button id="one">One</button><button id="two">Two</button></section>
                    <article hidden><input id="name"><button id="back">Back</button></article>
                """)
                page.evaluate("""([action, selector, style]) => {
                    const editor = document.querySelector('article')
                    for (const id of ['one', 'back']) {
                        document.getElementById(id).onclick = () => {
                            editor.hidden = id === 'back'
                            if (editor.hidden === (action === 'back'))
                                document.querySelector(selector).style.cssText = style
                        }
                    }
                }""", [action, selector, style])
                with self.assertRaisesRegex(AssertionError, "moved or resized the " + name):
                    check_records(page, first=page.locator('#one'), second=page.locator('#two'),
                                  detail=page.locator('article'), field=page.locator('#name'),
                                  back=page.locator('#back'), search=page.locator('#search'))

    def test_back_replaces_hidden_rows(self):
        page = self.browser.new_page(viewport={"width": 390, "height": 844})
        self.addCleanup(page.close)
        page.goto(self.url)
        page.set_content("""
            <input id="search">
            <section><button id="one">One</button><button id="two">Two</button></section>
            <article hidden><input id="name"><button id="back">Back</button></article>
        """)
        page.evaluate("""() => {
            let list = document.querySelector('section')
            const editor = document.querySelector('article')
            const field = document.querySelector('#name')
            const drafts = new Map()
            let current
            document.addEventListener('click', ({target}) => {
                if (list.contains(target)) {
                    current = target.id
                    field.value = drafts.get(current) || ''
                    list.hidden = true
                    editor.hidden = false
                } else if (target.id === 'back') {
                    drafts.set(current, field.value)
                    setTimeout(() => {
                        const fresh = list.cloneNode(true)
                        list.replaceWith(fresh)
                        list = fresh
                        list.hidden = false
                        editor.hidden = true
                    }, 100)
                }
            })
            document.querySelector('#search').oninput = e => list.hidden = !!e.target.value
        }""")
        check_records(page, first=page.locator('#one'), second=page.locator('#two'),
                      detail=page.locator('article'), field=page.locator('#name'),
                      back=page.locator('#back'), search=page.locator('#search'))
