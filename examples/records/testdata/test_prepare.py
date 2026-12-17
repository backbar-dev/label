"""Check the handover outside the source tree, without a running app."""
import os
import sys
import unittest
from pathlib import Path
from subprocess import run
from tempfile import TemporaryDirectory

from fixture import hanging_plan
from prepare import prepare


class PrepareTest(unittest.TestCase):
    def test_form_in_a_separate_folder(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "one edit"
            data = hanging_plan("chartroom").response({"id": "86"}, False)
            prepare(folder, data)

            def check():
                return run(["sh", folder / "check.sh"], cwd=tmp, env=dict(os.environ, PYTHON=sys.executable),
                           capture_output=True, text=True)

            result = check()
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), ["decision radio", "note textarea"])
            fields = folder / "fields.html"
            fields.write_text('{{define "record-fields"}}{{template "record-notes" .Note}}{{end}}')
            with self.assertRaises(FileExistsError):
                prepare(folder, data)
            result = check()
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("Missing ['decision']", result.stderr)
