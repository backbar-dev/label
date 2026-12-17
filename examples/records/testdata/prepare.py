"""Make an isolated first edit with fictional data and the actual Go templates."""
import argparse
import json
from pathlib import Path
from shutil import copyfile
from subprocess import run

from fixture import HERE, LABEL, hanging_plan


def prepare(folder, data):
    folder.mkdir(mode=0o700)  # Refuse to replace another author's work.
    for name in ("README.md", "page.html", "controls.html", "fields.html", "records.js", "records.css"):
        copyfile(HERE / name, folder / name)
    copyfile(HERE / "testdata/check.sh", folder / "check.sh")
    copyfile(LABEL / "cmd/showcase/review/rendered.py", folder / "rendered.py")
    (folder / "data.json").write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    run(["go", "build", "-trimpath", "-o", folder.resolve() / "render", "./testdata/render.go"],
        cwd=HERE, check=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path, help="New folder for one author")
    parser.add_argument("--data", type=Path, help="Fictional page model for an open editor in JSON")
    args = parser.parse_args()
    data = (json.loads(args.data.read_text(encoding="utf-8")) if args.data else
            hanging_plan("chartroom").response({"id": "86"}, False))
    if args.folder.exists():
        parser.error("Choose a new folder")
    prepare(args.folder, data)
