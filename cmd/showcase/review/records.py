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


def check_in_place_edit(page, *, link, scope, field):
    """Open one local GET link inside a persistent Alpine component."""
    _require_local(page)
    if not page.evaluate("() => Boolean(window.htmx?.version && window.Alpine?.version)"):
        raise AssertionError("Load the app's HTMX and Alpine assets before opening the editor")
    expect(scope).to_be_visible()
    expect(field).to_be_hidden()
    target = link.evaluate("a => a.href")
    if not target or urlsplit(target).scheme not in ("http", "https") or urlsplit(target)[:2] != urlsplit(page.url)[:2]:
        raise ValueError("Choose an edit link on the fixture origin")
    root = scope.element_handle()
    try:
        with page.expect_response(lambda r: r.url == target.split("#")[0]
                                  and r.request.method == "GET") as response:
            link.press("Enter")
        reply = response.value
        if not reply.ok or reply.request.headers.get("hx-request") != "true":
            raise AssertionError("Expected an HTMX response from the edit link")
        expect(field).to_be_visible()
        if not field.evaluate("(input, prior) => prior.contains(input)", root):
            raise AssertionError("Keep the Alpine component mounted across the swap")
    finally:
        root.dispose()


def check_record_context(page, *, back, heading):
    """Check a phone editor immediately after opening, before typing or scrolling."""
    _require_local(page)
    expect(back).to_be_in_viewport(ratio=1)
    expect(heading).to_be_visible()
    if not heading.evaluate("""element => {
        const box = element.getBoundingClientRect()
        const style = getComputedStyle(element)
        const line = parseFloat(style.lineHeight) || parseFloat(style.fontSize) * 1.2
        return box.top >= 0 && box.top + Math.min(line, box.height) <= innerHeight &&
               box.left >= 0 && box.right <= innerWidth
    }"""):
        raise AssertionError("Keep the start of the record heading in view")


def check_records(page, *, first, second, detail, field, search, edit=None,
                  back=None, missing=None, extra_fields=()):
    """Take live Playwright locators. Only use a fixture with local edits."""
    _require_local(page)

    # Compare document coordinates so scrolling a long list into view
    # cannot conceal a layout change or look like one.
    controls = (("search", search), ("first row", first), ("second row", second))

    def position(control):
        return control.evaluate("""el => {
            const r = el.getBoundingClientRect()
            return [r.left + scrollX, r.top + scrollY, r.width, r.height]
        }""")

    def assert_stable():
        for (name, control), original in zip(controls, baseline):
            if control.is_visible():
                if any(abs(a - b) > 1 for a, b in zip(position(control), original)):
                    raise AssertionError(f"Record detail moved or resized the {name}")

    for _, control in controls:
        expect(control).to_be_visible()
    page.evaluate("document.fonts.ready")
    baseline = [position(control) for _, control in controls]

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
        assert_stable()
        if edit is not None and edit.is_visible():
            edit.click()
        expect(field).to_be_visible()

    def leave():
        if back is not None and back.is_visible():
            back.click()
            # On a wide screen both rows stay visible during a delayed response.
            # Wait for the editor to close before grabbing either replacement row.
            expect(field).to_be_hidden()
            expect(first).to_be_visible()
            expect(second).to_be_visible()
            assert_stable()

    drafts = [(control, "draft-" + uuid4().hex) for control in (field, *extra_fields)]
    open_record(first)
    for control, marker in drafts:
        control.fill(marker)
    leave()
    open_record(second)
    for control, _ in drafts:
        expect(control).to_be_visible()
        for _, marker in drafts:
            expect(control).not_to_have_value(marker)
    leave()
    open_record(first)
    for control, marker in drafts:
        expect(control).to_be_visible()
        expect(control).to_have_value(marker)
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


def check_live_search(page, *, search, results, rows, query):
    """Use a local list with an empty query and one unique match."""
    _require_local(page)
    expect(search).to_have_value("")
    initial = rows.count()
    if initial < 2:
        raise ValueError("Start with several records")
    start = None
    for value, count in [("", initial), (query, 1), (uuid4().hex, 0), ("", initial)]:
        search.fill(value)
        expect(rows).to_have_count(count)
        expect(search).to_be_focused()
        expect(results).to_be_visible()
        box = search.bounding_box()
        slot = results.bounding_box()
        if box is None or slot is None:
            raise AssertionError("Keep the field and result slot visible")
        if box["height"] < 44 or box["width"] < slot["width"] - 1:
            raise AssertionError("Search needs a full column and a 44px target")
        if slot["y"] - box["y"] - box["height"] < 15:
            raise AssertionError("Leave a clear gap before results, including empty results")
        if start is None:
            start = box
        if any(abs(box[key] - start[key]) > 1 for key in start):
            raise AssertionError("Live filtering moved or resized the search field")


def check_save_retry(page, *, field, submit, alert, confirmation, record_id,
                     value, snapshot, drop_reply, rejected=None, error=None, retry=None):
    """Retry one committed edit on an isolated, in-memory local fixture."""
    _require_local(page)
    if (rejected is None) != (error is None):
        raise ValueError("Supply both the rejected value and its field error")
    before, writes = snapshot()
    before = dict(before)
    if len(before) < 2 or record_id not in before or before[record_id] == value:
        raise ValueError("Choose a changed value and include a neighbouring record")
    expected = dict(before)
    expected[record_id] = value

    def verify(stage):
        actual, count = snapshot()
        if actual != expected:
            raise AssertionError(f"Unexpected stored records after {stage}")
        if count != writes + 1:
            raise AssertionError(f"Expected exactly one write after {stage}")

    expect(alert).to_be_hidden()
    expect(confirmation).to_be_hidden()
    if error is not None:
        expect(error).to_be_hidden()
        field.fill(rejected)
        submit.click()
        expect(error).to_be_visible()
        expect(field).to_have_value(rejected)
        expect(alert).to_be_hidden()
        if snapshot() != (before, writes):
            raise AssertionError("A rejected edit changed storage")
    field.fill(value)
    if error is not None:
        expect(error).to_be_hidden()
        expect(field).not_to_have_attribute("aria-invalid", "true")
    drop_reply()
    submit.click()
    expect(alert).to_be_visible()
    expect(confirmation).to_be_hidden()
    expect(field).to_have_value(value)
    if error is not None:
        expect(error).to_be_hidden()
        expect(field).not_to_have_attribute("aria-invalid", "true")
    verify("lost reply")
    action = submit if retry is None else retry
    expect(action).to_be_visible()
    expect(action).to_be_enabled()
    action.click()
    expect(confirmation).to_be_visible()
    expect(alert).to_be_hidden()
    verify("retry")


def _check_retained(control, submitted):
    expect(control).to_have_value(submitted)
    if control.evaluate("e => e.matches('input[type=radio], input[type=checkbox]')"):
        expect(control).to_be_checked()


def check_save_conflict(page, *, alert, message, submit, retry, retained,
                        snapshot, before):
    """Inspect a stale editor after a confirmed conflict in a local fixture."""
    _require_local(page)
    if not message.strip() or not retained:
        raise ValueError("Supply the conflict message and the later draft")
    expect(alert).to_be_visible()
    expect(alert).to_have_text(message)
    expect(alert).to_be_in_viewport()
    if retry.is_visible():
        raise AssertionError("A confirmed conflict still offers a retry")
    if submit.is_visible() and submit.is_enabled():
        raise AssertionError("The stale submission is still available")
    for field, value in retained:
        expect(field).to_be_visible()
        _check_retained(field, value)
        if field.evaluate("e => !!e.closest('[inert]') || e.matches(':disabled')"):
            raise AssertionError("The later draft is inaccessible")
    if snapshot() != before:
        raise AssertionError("The conflicting submission changed storage")


def record_has_focus(page, record):
    """Check the exact visible control, including after a results swap."""
    _require_local(page)
    if record.count() != 1:
        return False
    return record.is_visible() and record.evaluate(
        """element => new Promise(resolve => {
            const observer = new IntersectionObserver(([entry]) => {
                observer.disconnect();
                const {width, height} = entry.intersectionRect;
                resolve(width > 0 && height > 0 &&
                        element.matches('a[href],button,[role=link],[role=button]') &&
                        element === element.ownerDocument.activeElement);
            });
            observer.observe(element);
        })"""
    )


def check_rejection(page, *, field, error, value, active_edit=None, retained=()):
    """Check a short inline correction after the local server rejects a draft."""
    _require_local(page)
    expect(field).to_have_value(value)
    expect(field).to_have_attribute("aria-invalid", "true")
    expect(error).to_be_visible()
    for control, submitted in retained:
        _check_retained(control, submitted)
    # A swap can focus the correct field even though a full page would
    # autofocus a different control. Dialogs have their own focus scope.
    if field.evaluate("""field => {
        const scope = e => e.closest('dialog, [popover]');
        return field.form && Array.from(field.form.elements).some(control =>
            control !== field && control.hasAttribute('autofocus') &&
            scope(control) === scope(field));
    }"""):
        raise AssertionError("Reserve autofocus for the first correction")
    if active_edit is None:
        expect(field).to_be_focused()
    else:
        control, draft = active_edit
        expect(control).to_be_focused()
        expect(control).to_have_value(draft)
        expect(control).to_be_in_viewport(ratio=1)
    error_id = error.get_attribute("id")
    references = (field.get_attribute("aria-describedby") or "").split()
    if not error_id or references[:1] != [error_id]:
        raise AssertionError("Describe the error before the hint")
    if not error.evaluate("e => e.ownerDocument.getElementById(e.id) === e && !!e.innerText.trim()"):
        raise AssertionError("Reference the visible correction")
    for control in (field, error):
        expect(control).to_be_in_viewport(ratio=1)


def check_interrupted_decision(page, *, alert, retry, alternative, empty, confirmation):
    """Inspect the last decision while its outcome is unknown to the user."""
    _require_local(page)
    expect(alert).to_be_visible()
    expect(retry).to_be_visible()
    expect(retry).to_be_enabled()
    # Allow fractional pixel rounding at the viewport edge.
    for control in (alert, retry):
        expect(control).to_be_in_viewport(ratio=0.995)
    expect(empty).to_be_hidden()
    expect(confirmation).to_be_hidden()
    if alternative.is_visible() and alternative.is_enabled():
        raise AssertionError("A competing decision is still available during retry")


def check_draft_retry(page, *, field, retry, save, original, draft, record_id,
                      before, snapshot):
    """Resolve an earlier submission without committing a later edit."""
    _require_local(page)
    records, writes = before
    if record_id not in records or len({records[record_id], original, draft}) != 3:
        raise ValueError("Use three distinct values for the same record")
    expected = dict(records)
    expected[record_id] = original
    expect(field).to_have_value(draft)
    expect(save).to_be_disabled()
    expect(retry).to_be_enabled()
    retry.press("Enter")
    expect(retry).to_be_hidden()
    expect(save).to_be_enabled()
    expect(field).to_have_value(draft)
    actual, count = snapshot()
    if actual != expected or count != writes + 1:
        raise AssertionError("Retry must commit only the original value exactly once")
