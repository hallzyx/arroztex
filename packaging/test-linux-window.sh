#!/bin/sh
set -eu
/usr/bin/arroztex &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
for attempt in $(seq 1 30); do
  kill -0 "$pid"
  if xwininfo -root -tree | grep -q '"ArrozTex"'; then
    echo 'Native desktop window detected'
    exit 0
  fi
  sleep 1
done
echo 'Window did not appear' >&2
exit 1
