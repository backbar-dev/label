"""Fictional sound checks kept in memory. The server supplies the observations and the chart scale."""
import argparse
import math
import shutil
import sys
import time
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory

HERE = Path(__file__).resolve().parents[1]
RECORDS = HERE.parent / "records"
sys.path.insert(0, str(RECORDS / "testdata"))
from fixture import Exhibits, fixture


def number(value):
    return f"{value:.1f}".replace("-", "−")


def plot(values):
    """One sample each minute, oldest first, on the same scale for every input."""
    times = [f"08:{minute}" for minute in range(20, 30)]
    if not values:
        return None
    points = []
    assert len(values) == len(times) and all(-24 <= n <= 0 for n in values)
    for i, (when, value) in enumerate(zip(times, values)):
        points.append(dict(Time=when, Value=number(value), X=i * 60, Y=round(-6 * value, 2)))
    return dict(Title="Peak history", Unit="dBFS", Values=points,
                Top="0", Middle="−12", Bottom="−24", Start=times[0], End=times[-1],
                Table="Exact values")


class Studio(Exhibits):
    def __init__(self):
        super().__init__("helm")
        self.rows = {"83": ("Lead vocal", "Centre stage"), "86": ("Lead vocal", "Stage right"),
                     "90": ("Acoustic guitar", "DI box"), "92": ("Piano", "Stereo pair"),
                     "94": ("Bass", "Cabinet"), "96": ("Audience", "Rear balcony")}
        self.history = {
            "83": [-16, -15.5, -18, -16.1, -16, -11, -12.5, -13, -13, -12.2],
            "86": [-17, -13, -14, -7.8, -11, -15.5, -13.8, -10.2, -11.5, -8.4],
            "90": [-20, -20, -18, -18, -18.4, -17, -16.1, -12, -13, -12],
            "92": [-14, -16, -18.5, -13.6, -14.9, -12.8, -13, -11, -10.5, 0],
            "94": [-12.5, -13, -14, -11.8, -10, -15, -8, -9, -12.1, -12.4],
            "96": [],
        }
        self.values = {"83": dict(peak="-12.0", gain="Keep"), "94": dict(peak="-11.8", gain="Keep")}
        self.versions = {"83": 1, "94": 1}

    def fields(self, values, errors):
        def field(name, label, **extra):
            return dict(Name=name, Label=label, Value=values.get(name, ""),
                        Error=errors.get(name), First=name in errors, **extra)
        return dict(Peak=field("peak", "New peak (dBFS)"),
                    Gain=field("gain", "Input gain", Options=[dict(Label=v, Value=v) for v in ("Keep", "Adjust")]))

    def validate(self, values):
        try:
            level = float(values["peak"])
        except (ValueError, KeyError):
            return {"peak": "Enter the peak level from the meter."}
        if not math.isfinite(level) or not -60 <= level <= 0:
            return {"peak": "Enter a peak between −60 and 0 dBFS."}
        if values.get("gain") not in ("Keep", "Adjust"):
            return {"gain": "Choose whether to keep or adjust the gain."}
        return {}

    def outcome(self, key):
        return number(float(self.values[key]["peak"])) + " dBFS" if key in self.values else "Unchecked"

    def facts(self, key):
        return [dict(Label="New peak", Value=self.outcome(key)), dict(Label="Input gain", Value=self.values[key]["gain"])]

    def response(self, params, post):
        if not params and not post:
            params = dict(id="86")
        if params.get("id") not in self.rows:
            if post:
                raise ValueError("Unknown channel")
            params.pop("id", None)
        if params.get("mode") != "edit":
            params.pop("mode", None)
        page = super().response(params, post)
        key = params.get("id")
        group = params.get("filter", "")
        count = len(page["Rows"])
        label = "Channels" if count == len(self.rows) else ("1 channel" if count == 1 else f"{count} channels")
        page.update(Organisation="Northline Audio", Mark="/northline.svg", Title="Sound check",
                    Session="Studio A", Edition="Morning session", Date="17 Dec 2026 · 08:30",
                    Purpose="", Create=None, BackLabel="Back to channels", Empty="No matching channels.",
                    ResultLabel=label,
                    Share=dict(Have=len(self.values), Blocks=list(self.rows)),
                    Progress=f"{len(self.values)} of {len(self.rows)} checked",
                    Overview=dict(Title="Gain decisions", Values=[dict(Label=title + " · " + place, Value=self.values[k]["gain"])
                                                                 for k, (title, place) in self.rows.items() if k in self.values]))
        page["Finder"].update(SearchLabel="Search channels", FilterLabel="Show channels",
                              Filters=[dict(Value=v, Label=v or "All", Selected=v == group)
                                       for v in ("", "Unchecked")])
        marks = {k: f"{i:02}" for i, k in enumerate(self.rows, 1)}
        for row in page["Rows"]:
            record_id = row["Marker"]
            adjust = self.values.get(record_id, {}).get("gain") == "Adjust"
            row.update(Marker=marks[record_id], Checked=record_id in self.values, Action="Adjust gain" if adjust else "")
        if d := page["Detail"]:
            series = self.history[key]
            previous = number(series[-1]) + " dBFS" if series else "No reading"
            d.update(Remove=None, Marker=marks[key], History=plot(series), SubmitLabel="Save check",
                     Confirmation="Check saved" if d["Confirmation"] else "",
                     Evidence=[dict(Label="Last peak", Value=previous),
                               dict(Label="Target peak", Value="−12.0 dBFS")])
            if key not in self.values:
                d["Cancel"] = None
            d["Edit"]["Label"] = "Edit check"
            after = int(marks[key])
            remaining = [r for r in page["Rows"] if not r["Checked"] and not r["Current"]]
            following = next((r for r in remaining if int(r["Marker"]) > after), next(iter(remaining), None))
            if following:
                d["Next"] = dict(URL=following["URL"], Label="Next channel")
        return page


@contextmanager
def studio(vendor, model, port=0):
    with TemporaryDirectory() as tmp:
        page = Path(tmp)
        for name in ("page.html", "controls.html", "records.js"):
            shutil.copy(RECORDS / name, page / name)
        shutil.copy(HERE / "fields.html", page / "fields.html")
        styles = [RECORDS / "records.css", HERE / "readings.css"]
        (page / "records.css").write_bytes(b"\n".join(p.read_bytes() for p in styles))
        with fixture(vendor, model, page, port, extra_assets={"/northline.svg": HERE / "testdata/northline.svg"},
                     templates=[HERE / "readings.html"]) as url:
            yield url


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("gas", type=Path)
    parser.add_argument("--port", type=int, default=0)
    args = parser.parse_args()
    with studio(args.gas.resolve() / "internal/web/static/js/vendor", Studio(), args.port) as address:
        print(address, flush=True)
        try:
            while True:
                time.sleep(3600)
        except KeyboardInterrupt:
            pass
