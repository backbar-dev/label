#!/bin/sh
# Run in the local folder made by prepare.py. Extra arguments are project templates.
set -eu
cd "$(dirname "$0")"
./render page "$@" < data.json > rendered.html
"${PYTHON:-python3}" -B rendered.py data.json < rendered.html
