"""A stage manager's rehearsal sheet. Only the current cue accepts a note."""
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[1] / "records/testdata"))
from fixture import fixture


class Sheet:
    drop = False

    def __init__(self, pack):
        self.pack = pack
        self.reads = 0
        self.notes = []

    def response(self, params, post):
        task = dict(ID="add-note", URL="/?cue=17", FormID="cue-note", Label="Add a cue note",
                    Resume="Resume draft", Loading="Opening the form…", Failed="The form didn’t load.",
                    FullPage="Open the full page", Close="Close")
        cues = [dict(Number=n, Department=department, Action=action) for n, department, action in (
            ("16", "Lights", "Dim the house lights"),
            ("17", "Sound", "Ring the station bell"),
            ("18", "Lights", "Bring up the platform lights"))]
        current = cues[1]
        current["Task"] = task
        detail = None
        if post or "cue" in params:
            assert params["cue"] == current["Number"]
            note = params.get("note", "")
            if not post:
                self.reads += 1
            if post and note.strip():
                self.notes.append((params["cue"], note))
            else:
                field = dict(Name="note", Label="Note for the next rehearsal", Value=note,
                             First=post, Error="Enter a note." if post else "")
                detail = dict(**current, Field=field, FormID=task["FormID"], Saved=False, Confirmation="")
        if self.notes:
            current["Note"] = self.notes[-1][1]
        return dict(Pack=self.pack, Cues=cues, Detail=detail)


def rehearsal(vendor, model):
    files = {"/task."+ext: HERE.parent / ("task."+ext) for ext in ("css", "js")}
    files["/sheet.css"] = HERE / "sheet.css"
    return fixture(vendor, model, extra_assets=files, partial="cue-form",
                   templates=[HERE.parent / "task.html", HERE / "sheet.html"])
