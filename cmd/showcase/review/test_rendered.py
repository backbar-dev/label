import unittest

from .rendered import check_finder_render, check_record_form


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


class RecordFormTest(unittest.TestCase):
    detail = {"ID": "86", "Fields": {
        "Choice": {"Name": "choice", "Options": [{"Value": "a"}, {"Value": "b"}]},
        "Note": {"Name": "note"},
    }}
    page = ('<form><input type="search" name="q"></form><form data-record="86">'
            '<input type="hidden" name="id"><input name="choice" type="radio" value="a">'
            '<input name="choice" type="radio" value="b"><textarea name="note"></textarea></form>')

    def test_names_and_kinds_in_display_order(self):
        self.assertEqual(list(check_record_form(self.page, self.detail).items()),
                         [("choice", "radio"), ("note", "textarea")])
        menu = ('<form data-record="86"><input name="note">'
                '<select name="choice"><option value="" selected></option>'
                '<option value="a">A</option><option value="b">B</option></select></form>')
        self.assertEqual(list(check_record_form(menu, self.detail).items()), [("note", "text"), ("choice", "select")])

        with self.assertRaisesRegex(AssertionError, "initial selection"):
            check_record_form(menu.replace(" selected", ""), self.detail)
        with self.assertRaisesRegex(AssertionError, "choices"):
            check_record_form(menu.replace('<option value="b">B</option>', ''), self.detail)

    def test_faults_in_a_page_that_still_renders(self):
        for old, new, reason in [
            ('data-record="86"', 'data-record="83"', 'one edit form'),
            ('name="note"', 'name="memo"', 'Missing.*note.*unexpected.*memo'),
            ('name="note"', 'name="note" disabled', 'availability'),
            ('<textarea', '<input name="note"><textarea', '2 controls'),
            ('value="b"', 'value="a"', 'choices'),
            ('value="a"', 'value="a" checked', 'initial selection'),
            ('name="note"', 'name=""', 'name'),
            ('<textarea', '<select', 'options'),
            ('<textarea', '<input type=checkbox', 'standard record'),
        ]:
            with self.subTest(new=new), self.assertRaisesRegex(AssertionError, reason):
                check_record_form(self.page.replace(old, new), self.detail)
        with self.assertRaisesRegex(AssertionError, 'one edit form'):
            check_record_form(self.page * 2, self.detail)

    def test_incomplete_host(self):
        with self.assertRaisesRegex(ValueError, 'distinct Name'):
            check_record_form(self.page.replace('name="id"', 'name="note"'), self.detail)
        for detail in [{}, {"ID": "86", "Fields": {"A": {"Name": "note"}, "B": {"Name": "note"}}}]:
            with self.assertRaises(ValueError):
                check_record_form(self.page, detail)
