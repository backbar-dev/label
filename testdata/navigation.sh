#!/bin/sh
# Force the dark media query, then test each pack with and without data-brand-dark.
set -eu
result=$("${CHROME:-google-chrome}" --headless --disable-gpu --force-dark-mode \
    --virtual-time-budget=5000 --dump-dom "file://$PWD/testdata/navigation.html" |
    grep -o '<output>[^<]*</output>')
echo "$result"
test "$result" = "<output>PASS light and dark</output>"
