"""Make an isolated first edit with fictional data and the actual Go templates."""
import argparse
import json
from pathlib import Path
from shutil import copyfile
from subprocess import run

from fixture import HERE, LABEL, hanging_plan


def field_reference(key):
    if key.isascii() and key.isidentifier():
        return "." + key
    # Quote a map key for Go, including slashes that could end a template comment.
    quoted = json.dumps(key, ensure_ascii=False).replace("/", r"\u002f")
    return f"(index . {quoted})"


def starter(data):
    detail = data.get("Detail")
    fields = detail.get("Fields") if isinstance(detail, dict) else None
    if not isinstance(fields, dict) or not fields:
        raise ValueError("Supply Detail.Fields for an open editor")
    lines = [
        '{{/* Replace each comment below with a control call from README.md. */}}',
        '{{define "record-fields"}}',
    ]
    for key in fields:
        lines.append("  {{/* " + field_reference(key) + " */}}")
    return "\n".join([*lines, "{{end}}", ""])


def prepare(folder, data=None):
    if data is None:
        data = hanging_plan("chartroom").response({"id": "86"}, False)
        fields = (HERE / "fields.html").read_text(encoding="utf-8")
    else:
        fields = starter(data)
    folder.mkdir(mode=0o700)  # Refuse to replace another author's work.
    for name in ("README.md", "page.html", "controls.html", "records.js", "records.css"):
        copyfile(HERE / name, folder / name)
    (folder / "fields.html").write_text(fields, encoding="utf-8")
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
    if args.folder.exists():
        parser.error("Choose a new folder")
    try:
        if args.data:
            sample = json.loads(args.data.read_text(encoding="utf-8"))
            if not isinstance(sample, dict):
                parser.error("Supply a page object")
            prepare(args.folder, sample)
        else:
            prepare(args.folder)
    except ValueError as exc:
        parser.error(str(exc))
