"""Exercise a disposable local list with two records and unsaved edits."""
from urllib.parse import urlsplit
from uuid import uuid4

from playwright.sync_api import expect


def _require_local(page):
    url = urlsplit(page.url)
    if url.scheme != "file" and not (
        url.scheme in ("http", "https") and url.hostname in ("localhost", "127.0.0.1", "::1")
    ):
        raise ValueError("Use a disposable local fixture")


def check_records(page, *, first, second, detail, field, search, edit=None,
                  back=None, missing=None):
    """Take live Playwright locators. Only use a fixture with local edits."""
    _require_local(page)

    def open_record(row):
        # Playwright may move the page to reach the row before the click.
        row.scroll_into_view_if_needed()
        start = page.evaluate("scrollY")
        row.click()
        # Inspect the result before another Playwright action scrolls it into view.
        expect(detail).to_be_in_viewport()
        page.evaluate("new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done)))")
        delta = page.evaluate("scrollY") - start
        if abs(delta) > 1:
            raise AssertionError(f"Opening the record moved the page by {delta}px")
        if edit is not None and edit.is_visible():
            edit.click()
        expect(field).to_be_visible()

    def leave():
        if back is not None and back.is_visible():
            back.click()

    marker = "draft-" + uuid4().hex
    open_record(first)
    field.fill(marker)
    leave()
    open_record(second)
    expect(field).not_to_have_value(marker)
    leave()
    open_record(first)
    expect(field).to_have_value(marker)
    leave()
    search.fill("missing-" + uuid4().hex)
    expect(first).to_be_hidden()
    expect(second).to_be_hidden()
    expect(detail).to_be_hidden()
    if missing is not None:
        expect(missing).to_be_visible()
    search.clear()
    expect(first).to_be_visible()
    expect(second).to_be_visible()


def check_cancel_create(page, *, rows, create, field, cancel, key):
    """Cancel an unsaved creation and compare the visible list by record ID."""
    _require_local(page)
    expect(rows.first).to_be_visible()
    before = [row.get_attribute(key) for row in rows.all()]
    if not all(before) or len(set(before)) != len(before):
        raise ValueError("Each row needs a distinct nonempty record key")
    create.click()
    expect(field).to_be_visible()
    field.fill("unsaved-" + uuid4().hex)
    cancel.click()
    expect(field).to_be_hidden()
    expect(rows.first).to_be_visible()
    expect(rows).to_have_count(len(before))
    for row, record_id in zip(rows.all(), before):
        expect(row).to_have_attribute(key, record_id)
