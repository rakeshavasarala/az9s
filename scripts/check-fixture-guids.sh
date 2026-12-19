#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
bad=0
while IFS= read -r guid; do
  if [[ ! "$guid" =~ ^00000000-0000-0000-0000-0000000000[0-9]{2}$ ]]; then
    echo "fixture GUID is not fictional: $guid"
    bad=1
  fi
done < <(grep -RhoE '[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}' "$root/testdata/fixtures" || true)
if [[ "$bad" -ne 0 ]]; then
  exit 1
fi
echo "fixture GUIDs ok"
