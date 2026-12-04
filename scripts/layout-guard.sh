#!/bin/sh
# Layout guard: a fixed Width must never share a line with Fill().
# Fill spans across the main axis and silently overrides Width, which
# collapsed the three-pane layout twice.
set -e
cd "$(dirname "$0")/.."
hits=$(grep -rn 'Width([0-9][0-9]*)' app/*.xgo | grep '\.Fill()' || true)
if [ -n "$hits" ]; then
	echo "layout guard: fixed Width combined with Fill() on the same element:"
	echo "$hits"
	exit 1
fi
echo "layout guard: ok"
