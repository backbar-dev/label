"""Check a rendered Finder page and its results fragment before browser review."""
from html.parser import HTMLParser


class _Fields(HTMLParser):
    def __init__(self):
        super().__init__()
        self.fields = []
        self.documents = []

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        if tag in ("html", "head", "body"):
            self.documents.append(tag)
        if tag in ("input", "textarea", "select"):
            if tag == "input" and (values.get("type") or "").lower() == "hidden":
                return
            self.fields.append(values.get("name"))


def check_finder_render(html, *, template, full, search="q", editor=None, editing=False):
    """Check a Finder with one persistent search and an optional named edit field."""
    if editing and not editor:
        raise ValueError("Supply the name of the edit field")
    if editor == search:
        raise ValueError("Choose distinct search and edit fields")
    if isinstance(html, bytes):
        html = html.decode()
    if not html.strip():
        raise AssertionError(
            f"{template!r} rendered only whitespace. Check the executed template name "
            "against the file name and named definitions."
        )
    parsed = _Fields()
    parsed.feed(html)
    parsed.close()
    if not full and parsed.documents:
        raise AssertionError(f"{template!r} returned a document inside the results fragment")
    expected = {search: int(full)}
    if editor:
        expected[editor] = int(editing)
    for name, count in expected.items():
        actual = parsed.fields.count(name)
        if actual != count:
            raise AssertionError(
                f"{template!r} expected {count} field(s) named {name!r}, found {actual}. "
                f"Fields excluding hidden inputs: {parsed.fields!r}"
            )
