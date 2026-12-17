"""Report distances in CSS pixels for one vertical list with a Finder above it."""
from .records import _require_local


def check_single_line(page, label):
    """Check a short label or identifier that should fit even next to a longer hint."""
    _require_local(page)
    issue = label.evaluate("""async el => {
        await document.fonts.ready
        const bounds = el.getBoundingClientRect()
        const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
        const range = document.createRange()
        let middle
        while (walker.nextNode()) {
            if (!walker.currentNode.textContent.trim()) continue
            range.selectNodeContents(walker.currentNode)
            for (const box of range.getClientRects()) {
                if (!box.width || !box.height) continue
                // Ink bounds can overlap on adjacent lines with tight leading.
                middle ??= box.top + box.height / 2
                if (middle < box.top || middle >= box.bottom) return "Text wraps onto another line"
                if (box.left < bounds.left - 1 || box.right > bounds.right + 1)
                    return "Text extends outside its label"
            }
        }
        if (middle === undefined || !el.checkVisibility({visibilityProperty: true, opacityProperty: true}))
            return "Expected visible text"
    }""")
    if issue:
        raise AssertionError(issue)


def measure_spacing(page, *, heading, finder, search, rows, title, marker=None):
    """Use CSS selectors. Scope title and optional marker to each unselected row."""
    _require_local(page)
    return page.evaluate("""async selectors => {
        await document.fonts.ready;
        const rect = node => node.getBoundingClientRect();
        const visible = node => rect(node).width && rect(node).height &&
            getComputedStyle(node).visibility === 'visible';
        function one(root, selector) {
            const nodes = [...root.querySelectorAll(selector)].filter(visible);
            if (nodes.length !== 1) throw Error('Expected one visible ' + selector);
            return nodes[0];
        }
        const round = x => Math.round(x * 10) / 10;
        function text(node) {
            const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT);
            const range = document.createRange();
            while (walker.nextNode()) {
                if (!walker.currentNode.textContent.trim()) continue;
                range.selectNodeContents(walker.currentNode);
                for (const box of range.getClientRects())
                    if (box.width && box.height) return box;
            }
            throw Error('Expected visible text');
        }
        const band = rect(one(document, selectors.heading));
        const panel = one(document, selectors.finder);
        const box = rect(panel);
        const field = rect(one(panel, selectors.search));
        const items = [...document.querySelectorAll(selectors.rows)].filter(visible);
        if (!items.length) throw Error('Expected at least one visible row');
        const gaps = [], details = [];
        for (const [i, item] of items.entries()) {
            const row = rect(item);
            const label = text(one(item, selectors.title));
            let inset = label.left;
            let leadingGap = null;
            if (selectors.marker) {
                const id = text(one(item, selectors.marker));
                inset = Math.min(inset, id.left);
                if (id.right <= label.left)
                    leadingGap = round(label.left - id.right);
            }
            if (i) gaps.push(round(row.top - rect(items[i - 1]).bottom));
            details.push({width: round(row.width), leftInset: round(inset - row.left),
                titleInset: round(label.left - row.left), leadingGap,
                topInset: round(label.top - row.top),
                edgeOffset: round(row.left - box.left)});
        }
        return {width: innerWidth, headingGap: round(box.top - band.bottom),
            searchTopInset: round(field.top - box.top),
            searchLeftInset: round(field.left - box.left),
            listGap: round(rect(items[0]).top - box.bottom),
            rowGaps: gaps, rows: details};
    }""", dict(heading=heading, finder=finder, search=search, rows=rows,
               title=title, marker=marker))


def spacing_findings(report, *, min_heading_gap, max_title_fraction,
                     max_marker_gap=None, tolerance=1):
    """Flag review candidates for separated bands and aligned, equal-gap rows."""
    findings = []
    if report["headingGap"] < min_heading_gap:
        findings.append("heading separation")
    if report["listGap"] < 0:
        findings.append("list overlaps finder")
    gaps = report["rowGaps"]
    if gaps and (min(gaps) < 0 or max(gaps) - min(gaps) > tolerance):
        findings.append("row rhythm")
    rows = report["rows"]
    if any(abs(row["edgeOffset"]) > tolerance for row in rows):
        findings.append("list and finder edges")
    if any(row["titleInset"] > max_title_fraction * row["width"] for row in rows):
        findings.append("space before title")
    if max_marker_gap is not None and any(
        row["leadingGap"] is not None and row["leadingGap"] > max_marker_gap
        for row in rows
    ):
        findings.append("marker separation")
    for name in ("titleInset", "topInset"):
        values = [row[name] for row in rows]
        if max(values) - min(values) > tolerance:
            findings.append(f"inconsistent {name}")
    return findings
