import unittest

from .rendered import check_finder_render


class FinderRenderTest(unittest.TestCase):
    def test_form_state(self):
        search = '<input type="search" name="q">'
        form = '<input type="HIDDEN" name="q"><textarea name="note"></textarea>'
        for full in (True, False):
            for editing in (True, False):
                html = (search if full else "") + (form if editing else "<ul></ul>")
                check_finder_render(html.encode(), template="test", full=full,
                                    editor="note", editing=editing)

    def test_template_mismatch_before_field_errors(self):
        with self.assertRaisesRegex(AssertionError, "base.html.*whitespace"):
            check_finder_render("  \n", template="base.html", full=True, editor="note",
                                editing=True)

    def test_fragment_defects(self):
        for html, reason in [
            ("<body></body>", "document"),
            ("<input name=q>", "found 1"),
            ("<input name=note>", "found 1"),
        ]:
            with self.subTest(html=html), self.assertRaisesRegex(AssertionError, reason):
                check_finder_render(html, template="panel", full=False, editor="note")

    def test_duplicate_editor(self):
        with self.assertRaisesRegex(AssertionError, "note.*found 2"):
            check_finder_render("<input name=note>" * 2, template="panel", full=False,
                                editor="note", editing=True)
