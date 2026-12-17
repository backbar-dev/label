"""Check which parts of a standalone task stay in reach on the page."""
from playwright.sync_api import expect

from review.movement import check_hit_area


def check_choice_label(page, text):
    """A clipped legend can name the group while leaving its choices unexplained on screen."""
    legend = page.locator(".record-fields legend").filter(has_text=text)
    expect(legend).to_be_visible()
    assert legend.evaluate("""el => {
        const box = el.getBoundingClientRect(), style = getComputedStyle(el)
        const options = el.parentElement.querySelector(".record-choices").getBoundingClientRect()
        return style.clipPath === "none" && box.height >= parseFloat(style.fontSize)
            && box.width >= el.scrollWidth - 1
            && (box.bottom <= options.top + 1 || box.right <= options.left + 1)
    }"""), ("Hidden or overlapping choice label", text, legend.bounding_box())


def check_clear(page, control):
    """Inspect the actual position before a browser driver can scroll to the control."""
    expect(control).to_be_in_viewport(ratio=1)
    top = page.evaluate("""() =>
        document.querySelector(".record-masthead[data-pinned]")?.getBoundingClientRect().bottom || 0""")
    box = control.bounding_box()
    assert box["y"] >= top - .5, (top, box)
    check_hit_area(page, control)


def check_masthead(page, anchor):
    """Check a short task, then force a real scroll on the same page."""
    head = page.locator(".record-masthead")
    expect(head).to_have_attribute("data-pinned", "")
    extra = page.evaluate("document.documentElement.scrollHeight - innerHeight")
    assert extra <= 1, ("Initial page exceeds the window", extra)
    check_clear(page, anchor)
    size = page.viewport_size
    original = head.bounding_box()
    more = page.add_style_tag(content=".record-desk { padding-bottom: 110vh }")
    try:
        anchor.evaluate('el => el.scrollIntoView({block: "start", behavior: "instant"})')
        assert page.evaluate("scrollY") > 0
        assert head.bounding_box() == original
        check_clear(page, anchor)
        # A wrapped header can become too tall even in the same window.
        wrap = page.add_style_tag(content=".record-masthead { min-height: 25vh }")
        expect(head).not_to_have_attribute("data-pinned", "")
        wrap.evaluate("el => el.remove()")
        expect(head).to_have_attribute("data-pinned", "")
        # A short window should give the space back to the task.
        page.set_viewport_size(dict(width=size["width"], height=375))
        expect(head).not_to_have_attribute("data-pinned", "")
        page.evaluate("window.scrollTo(0, 120)")
        assert head.bounding_box()["y"] < 0
    finally:
        page.evaluate("window.scrollTo(0, 0)")
        more.evaluate("el => el.remove()")
        page.set_viewport_size(size)
    expect(head).to_have_attribute("data-pinned", "")
