"""Check the handover outside the source tree, without a running app."""
import json
import os
import sys
import unittest
from pathlib import Path
from subprocess import run
from tempfile import TemporaryDirectory

from fixture import hanging_plan
from prepare import prepare


def check(folder):
    return run(["sh", folder / "check.sh"], cwd=folder.parent, env=dict(os.environ, PYTHON=sys.executable),
               capture_output=True, text=True)


class PrepareTest(unittest.TestCase):
    def test_form_in_a_separate_folder(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "one edit"
            prepare(folder)
            result = check(folder)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), ["decision radio", "note textarea"])
            fields = folder / "fields.html"
            fields.write_text('{{define "record-fields"}}{{template "record-notes" .Note}}{{end}}')
            with self.assertRaises(FileExistsError):
                prepare(folder)
            result = check(folder)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("Missing ['decision']", result.stderr)

    def test_same_controls_different_data(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "new form"
            data = hanging_plan("chartroom").response({"id": "86"}, False)
            page = data["Detail"]
            choice = page["Fields"]["Decision"]
            notes = page["Fields"]["Note"]
            choice["Name"] = "way"
            notes["Name"] = "notes"
            page["Fields"] = {"Route": choice, "handling-notes": notes}
            sample = Path(tmp) / "sample.json"
            sample.write_text(json.dumps(data))
            run([sys.executable, "-B", Path(__file__).with_name("prepare.py"), folder, "--data", sample],
                check=True, cwd=tmp)
            fields = folder / "fields.html"
            stub = fields.read_text()
            self.assertNotIn(".Decision", stub)
            self.assertNotIn(".Note", stub)
            result = check(folder)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("Missing ['notes', 'way']", result.stderr)
            fields.write_text(stub.replace('{{/* .Route */}}', '{{template "record-choice" .Route}}')
                              .replace('{{/* (index . "handling-notes") */}}',
                                       '{{template "record-notes" (index . "handling-notes")}}'))
            result = check(folder)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), ["way radio", "notes textarea"])

    def test_reading_order_is_independent_of_the_map(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "ordered"
            data = hanging_plan("chartroom").response({"id": "86"}, False)
            sample = Path(tmp) / "sample.json"
            sample.write_text(json.dumps(data))
            run([sys.executable, "-B", Path(__file__).with_name("prepare.py"), folder,
                 "--data", sample, "--order", "Note", "Decision"], cwd=tmp, check=True)
            fields = folder / "fields.html"
            stub = fields.read_text()
            self.assertLess(stub.index(".Note"), stub.index(".Decision"))
            self.assertEqual(json.loads((folder / "data.json").read_text()), data)
            fields.write_text(stub.replace('{{/* .Note */}}', '{{template "record-notes" .Note}}')
                              .replace('{{/* .Decision */}}', '{{template "record-choice" .Decision}}'))
            result = check(folder)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), ["note textarea", "decision radio"])
            fields.write_text(Path(__file__).parents[1].joinpath("fields.html").read_text())
            result = check(folder)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("Expected ['Note', 'Decision'], found ['Decision', 'Note']", result.stderr)

    def test_bad_order_leaves_no_folder(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "ordered"
            data = hanging_plan("chartroom").response({"id": "86"}, False)
            for order in (["Decision"], ["Decision", "Decision"], ["Note", "Unknown"]):
                with self.subTest(order=order), self.assertRaisesRegex(ValueError, "exactly once"):
                    prepare(folder, data, order=order)
            with self.assertRaisesRegex(ValueError, "with --data"):
                prepare(folder, order=["Note", "Decision"])
            self.assertFalse(folder.exists())

    def test_key_cannot_end_a_comment(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "new form"
            data = hanging_plan("chartroom").response({"id": "86"}, False)
            data["Detail"]["Fields"] = {'*/}}unexpected{{/*': {"Name": "id-note"}}
            prepare(folder, data)
            result = check(folder)
            self.assertIn("Missing ['id-note']", result.stderr)
            self.assertNotIn("unexpected", (folder / "rendered.html").read_text())

    def test_missing_fields_leave_no_folder(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "new form"
            for data in ({}, {"Detail": {"Fields": {}}}):
                with self.assertRaisesRegex(ValueError, "Detail.Fields"):
                    prepare(folder, data)
                self.assertFalse(folder.exists())
