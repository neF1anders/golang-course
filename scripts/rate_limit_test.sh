#!/bin/sh
set -eu

URL="${1:-http://localhost:28080/subscriptions/info}"
REQUESTS="${2:-150}"

codes=$(seq "$REQUESTS" | xargs -P "$REQUESTS" -I{} \
	curl -s -o /dev/null -w '%{http_code}\n' "$URL")

echo "status codes for $REQUESTS parallel requests to $URL:"
echo "$codes" | sort | uniq -c

echo "response right after the burst:"
curl -s -i "$URL" | grep -E '^HTTP|^\{'

if ! echo "$codes" | grep -q '^429$'; then
	echo "FAIL: no 429 responses" >&2
	exit 1
fi
echo "OK: rate limiter returned 429"
