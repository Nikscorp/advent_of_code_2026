#!/usr/bin/env bash
# Store the adventofcode.com session cookie from the clipboard in 1Password.
#
#   1. Log in at https://adventofcode.com, open Web Inspector → Storage → Cookies
#      (Safari: Develop menu; Firefox/Chrome: DevTools → Application/Storage),
#      copy the value of the `session` cookie.
#   2. scripts/save-session.sh            # vault: $AOC_OP_VAULT or nivoynov-infra
#
# The value never appears in argv, the terminal or shell history: it goes from
# pbpaste into a 0600 JSON template that is deleted right after.
set -euo pipefail

vault="${AOC_OP_VAULT:-nivoynov-infra}"
title="${AOC_OP_ITEM:-advent-of-code}"

session="$(pbpaste | tr -d '[:space:]')"
session="${session#session=}"
if [[ ! "$session" =~ ^[0-9a-f]{64,}$ ]]; then
  echo "The clipboard does not look like an AoC session cookie (long hex string)." >&2
  exit 1
fi

tmp="$(mktemp -t aoc-op)"
chmod 600 "$tmp"
trap 'rm -f "$tmp"' EXIT

SESSION="$session" TITLE="$title" python3 -I - >"$tmp" <<'PY'
import json, os
print(json.dumps({
    "title": os.environ["TITLE"],
    "category": "API_CREDENTIAL",
    "urls": [{"href": "https://adventofcode.com", "primary": True}],
    "fields": [
        {"id": "credential", "label": "session", "type": "CONCEALED", "value": os.environ["SESSION"]},
        {"id": "notesPlain", "label": "notesPlain", "type": "STRING", "purpose": "NOTES",
         "value": "adventofcode.com `session` cookie, used by cmd/aoc. Expires after about a month."},
    ],
}))
PY

if op item get "$title" --vault "$vault" >/dev/null 2>&1; then
  op item edit "$title" --vault "$vault" --template "$tmp" >/dev/null
  echo "Updated op://$vault/$title/session"
else
  op item create --vault "$vault" --template "$tmp" >/dev/null
  echo "Created op://$vault/$title/session"
fi

printf 'Clear the clipboard? [Y/n] '
read -r ans
[[ "$ans" =~ ^[Nn] ]] || pbcopy </dev/null
