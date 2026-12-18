#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
catalog="$root/app/Resources/Localizable.xcstrings"
extracted="$(mktemp -d)"
trap 'rm -rf "$extracted"' EXIT

(cd "$root/app" && swift build -Xswiftc -emit-localized-strings -Xswiftc -emit-localized-strings-path -Xswiftc "$extracted" >/dev/null)
xcrun xcstringstool sync "$catalog" --stringsdata "$extracted"/*.stringsdata

python3 - "$catalog" <<'PY'
import json, sys

path = sys.argv[1]
with open(path, encoding="utf-8") as source:
    catalog = json.load(source)
catalog["strings"] = {key: entry for key, entry in catalog["strings"].items() if entry.get("extractionState") != "stale"}
with open(path, "w", encoding="utf-8") as target:
    target.write(json.dumps(catalog, ensure_ascii=False, indent=2, sort_keys=True) + "\n")
PY
