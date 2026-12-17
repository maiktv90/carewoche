#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
catalog="$root/app/Resources/Localizable.xcstrings"
extracted="$(mktemp -d)"
trap 'rm -rf "$extracted"' EXIT

(cd "$root/app" && swift build -Xswiftc -emit-localized-strings -Xswiftc -emit-localized-strings-path -Xswiftc "$extracted" >/dev/null)
xcrun xcstringstool sync "$catalog" --stringsdata "$extracted"/*.stringsdata
