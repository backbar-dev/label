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


class _RecordForm(HTMLParser):
    """Read only the editable fields in the prepared records form."""

    def __init__(self):
        super().__init__()
        self.records = []
        self.hidden = set()
        self.editing = False
        self.fields = {}
        self.select = None
        self.options = {}
        self.selected = {}

    def handle_starttag(self, tag, attrs):
        attr = dict(attrs)
        if tag == "form":
            self.editing = "data-record" in attr
            if self.editing:
                self.records.append(attr["data-record"])
        if tag == "option" and self.select:
            self.option(self.select, attr, "selected")
        if not self.editing or tag not in ("input", "textarea", "select"):
            return
        kind = (attr.get("type") or "text").lower() if tag == "input" else tag
        name = attr.get("name")
        if kind == "hidden":
            self.hidden.add(name)
            return
        if kind not in ("radio", "select", "textarea", "text", "number", "date") or "multiple" in attr:
            raise AssertionError(f"Use a standard record control for {name!r}")
        if not name or "disabled" in attr:
            raise AssertionError(f"Check the name and availability of field {name!r}")
        self.fields.setdefault(name, []).append(kind)
        if tag == "select":
            self.select = name
        elif kind == "radio":
            self.option(name, attr, "checked")

    def option(self, name, attr, state):
        self.options.setdefault(name, []).append(attr.get("value"))
        if state in attr:
            self.selected.setdefault(name, []).append(attr.get("value"))

    def handle_endtag(self, tag):
        if tag in ("form", "select"):
            self.select = None
        if tag == "form":
            self.editing = False


def check_record_form(html, detail, *, order=None):
    """Compare one rendered edit form with its host fields. Return the controls in page order."""
    supplied = detail.get("Fields")
    if detail.get("ID") in (None, "") or not supplied:
        raise ValueError("Use an editable Detail with an ID and Fields")
    form = _RecordForm()
    form.feed(html)
    form.close()
    if form.records != [str(detail["ID"])]:
        raise AssertionError("Expected one edit form for the supplied record")
    expected = {}
    for key, field in supplied.items():
        name = field.get("Name")
        if not name or name in expected or name in form.hidden:
            raise ValueError(f"Supply a distinct Name for {key}")
        expected[name] = field
    if form.fields.keys() != expected.keys():
        missing = sorted(expected.keys() - form.fields.keys())
        extra = sorted(form.fields.keys() - expected.keys())
        raise AssertionError(f"Check field names. Missing {missing}, unexpected {extra}")
    if order is not None:
        keys = {field["Name"]: key for key, field in supplied.items()}
        actual = [keys[name] for name in form.fields]
        if actual != order:
            raise AssertionError(f"Check the field order in fields.html. Expected {order}, found {actual}")
    report = {}
    for name, controls in form.fields.items():
        kind = controls[0]
        if len(controls) != 1 and set(controls) != {"radio"}:
            raise AssertionError(f"Found {len(controls)} controls for {name!r}")
        field = expected[name]
        options = [option["Value"] for option in field.get("Options") or []]
        if (kind in ("select", "radio")) != bool(options):
            raise AssertionError(f"Check the control and options for {name!r}")
        if options:
            if len(set(options)) != len(options):
                raise ValueError(f"Supply distinct options for {name!r}")
            value = field.get("Value", "")
            selected = [value] if value in options else []
            if kind == "select" and not selected:
                # record-select leaves a missing or retired answer blank.
                selected = [""]
                if "" not in options:
                    options.insert(0, "")
            if form.options.get(name) != options:
                raise AssertionError(f"Check the choices and their order for {name!r}")
            if form.selected.get(name, []) != selected:
                raise AssertionError(f"Check the initial selection for {name!r}")
        report[name] = kind
    return report


if __name__ == "__main__":
    import argparse
    import json
    import sys
    from pathlib import Path

    parser = argparse.ArgumentParser(description="Check one records page from standard input.")
    parser.add_argument("sample", type=Path,
                        help="Fictional page data used to render the form")
    parser.add_argument("--order", type=Path, help="JSON list of field keys in task order")
    args = parser.parse_args()
    try:
        sample = json.loads(args.sample.read_text(encoding="utf-8"))
        order = json.loads(args.order.read_text(encoding="utf-8")) if args.order else None
        if args.order and not isinstance(order, list):
            raise ValueError("Supply a list of field keys in task order")
        controls = check_record_form(sys.stdin.read(), sample.get("Detail") or {}, order=order)
    except (AssertionError, KeyError, ValueError) as exc:
        sys.exit(str(exc))
    for name, kind in controls.items():
        print(name, kind)
