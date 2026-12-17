"""A curator's workspace. All records and decisions are fictional and held in memory."""
import argparse
import shutil
import sys
import time
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.parse import urlencode

HERE = Path(__file__).resolve().parents[1]
RECORDS = HERE.parent / "records"
sys.path.insert(0, str(RECORDS / "testdata"))
from fixture import Exhibits, fixture


class Collection(Exhibits):
    def __init__(self):
        super().__init__("atlas")
        self.works = {
            "83": ("reading-room", "Ada Wren", "Monotype", "2025", "54 × 36 cm",
                   "Willow branches in blue, mint and ivory, reflected in water."),
            "86": ("east-wing", "Nell Rivers", "Colour woodcut", "2026", "63 × 42 cm",
                   "A willow tree frames a low red sun on an apricot river."),
            "90": ("still-life", "Iris Bell", "Linocut", "2025", "45 × 30 cm",
                   "A red jug, a blue bowl and golden pears on a striped table."),
            "92": ("orchard", "Tom Ellis", "Reduction linocut", "2026", "60 × 40 cm",
                   "A path between rows of green fruit trees leads to a hillside shed."),
        }
        self.values = {"90": dict(decision="Display", note="Hang beside the west window."),
                       "92": dict(decision="Defer", note="Waiting for the replacement mount.")}
        self.versions = {"90": 1, "92": 1}

    def outcome(self, key):
        return self.values.get(key, {}).get("decision", "To review")

    def piece(self, key):
        image, artist, medium, year, size, alt = self.works[key]
        decision = self.outcome(key)
        return dict(Artist=artist, Artwork=f"/art/{image}.webp", Thumb=f"/art/{image}-small.webp",
                    Medium=medium, Year=year, Size=size, Alt=alt, Reviewed=key in self.values,
                    Tone={"Display": "positive", "Defer": "waiting"}.get(decision, ""),
                    Symbol={"Display": "check", "Defer": "clock"}.get(decision, ""),
                    Note=self.values.get(key, {}).get("note", ""))

    def response(self, params, post):
        # Land on one actual decision. An explicit search, even empty, opens the list.
        if not params and not post:
            params = dict(id="86")
        if params.get("id") not in self.rows:
            if post:
                raise ValueError("Unknown work")
            params.pop("id", None)
        if params.get("mode") != "edit":
            params.pop("mode", None)
        sheet = params.pop("sheet", "") == "1" and not post
        key = params.get("id")
        if sheet:
            params.pop("id", None)
        page = super().response(params, post)
        query, group = params.get("q", ""), params.get("filter", "")

        def url(**kw):
            return "/?" + urlencode(dict(q=query, filter=group, **kw))

        def matches(row):
            text = " ".join(row[name] for name in ("Title", "Summary", "Artist", "Medium"))
            return (not group or group == row["Meta"]) and query.casefold() in text.casefold()

        works = [dict(Title=title, Summary=room, Marker=k, Meta=self.outcome(k), URL=url(id=k),
                      Current=k == key, ReturnFocus=k == params.get("origin"), **self.piece(k))
                 for k, (title, room) in self.rows.items()]
        rows = [work for work in works if matches(work)]
        count = len(rows)
        selected = dict(id=key) if key else {}
        page["Finder"].update(
            Query=query, SearchLabel="Search the collection", Placeholder="Search works or artists",
            FilterLabel="Filter by decision", ReturnSearch=bool(params.get("origin") and
                                                               not any(r["ReturnFocus"] for r in rows)),
            Filters=[dict(Label=v or "All", Value=v, Selected=v == group)
                     for v in ("", "To review", "Display", "Defer")])
        page.update(Title="Exhibition review", Organisation="Alder House", Department="Community Gallery",
                    Edition="Summer show · 2026", Purpose="", Mark="/art/stamp.svg", Create=None,
                    AllRows=works, Rows=rows, Empty="No matching works.",
                    Progress=f"{len(self.values)} of {len(works)} reviewed",
                    ResultLabel=f"{count} " + ("work" if count == 1 else "works"),
                    Sheet=dict(Open=sheet, URL=url(sheet=1, **selected), CloseURL=url(**selected),
                               Label="Review sheet", CloseLabel="Close review sheet"),
                    BackLabel="Back to list", BackURL=url(origin=key) if key else url())
        if edit := page["Detail"]:
            edit.update(**self.piece(key), Remove=None, SubmitLabel="Save decision",
                        Confirmation="Decision saved" if edit["Confirmation"] else "", CloseImage="Close image")
            edit["Enlarge"] = f'Enlarge {edit["Title"]} by {edit["Artist"]}'
            for option in edit["Fields"]["Decision"]["Options"]:
                option["Symbol"] = "check" if option["Value"] == "Display" else "clock"
            note = edit["Fields"]["Note"]
            note["Hint"] = "" if note["Error"] else "Required for deferral."
            edit["Edit"]["Label"] = "Edit decision"
            if key not in self.values:
                edit["Cancel"] = None
            following = next((r for r in rows if not r["Reviewed"] and not r["Current"]), None)
            if following:
                edit["Next"] = dict(URL=following["URL"], Label="Next work")
        return page


@contextmanager
def gallery(vendor, model, port=0):
    art = HERE / "testdata/art"
    assets = {"/art/" + p.name: p for p in art.iterdir() if p.suffix in (".webp", ".svg")}
    with TemporaryDirectory() as tmp:
        page = Path(tmp)
        for name in ("page.html", "controls.html", "fields.html"):
            shutil.copy(RECORDS / name, page / name)
        shutil.copy(HERE / "collection.css", page / "records.css")
        scripts = [RECORDS / "records.js", HERE / "collection.js"]
        (page / "records.js").write_bytes(b"\n".join(p.read_bytes() for p in scripts))
        with fixture(vendor, model, page, port, extra_assets=assets,
                     templates=[HERE / "collection.html"], partial="collection-response") as url:
            yield url


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--port", type=int, default=0)
    args = parser.parse_args()
    with gallery(args.gas.resolve() / "internal/web/static/js/vendor", Collection(), args.port) as address:
        print(address, flush=True)
        try:
            while True:
                time.sleep(3600)
        except KeyboardInterrupt:
            pass
