#!/bin/sh
set -eu
cd "$(dirname "$0")"
url=http://127.0.0.1:8080
if html=$(curl --noproxy '*' -fs --max-time 3 "$url/") && printf '%s' "$html" | grep -Fq '<title>Reboot 01 · Piscine reviews</title>'; then
  echo "Dashboard already running at $url"
  exit 0
fi
if lsof -nP -iTCP:8080 -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Port 8080 is busy. Check the listener with lsof -nP -iTCP:8080 -sTCP:LISTEN" >&2
  exit 1
fi
cd frontend
npm run build
cd ../backend
exec go run .
