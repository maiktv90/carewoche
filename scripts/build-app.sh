#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
app="$root/dist/Carewoche.app"

rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"

(cd "$root" && go build -trimpath -ldflags "-s -w" -o "$app/Contents/Resources/carewoche" ./cmd/carewoche)
(cd "$root/app" && swift build -c release)
cp "$(cd "$root/app" && swift build -c release --show-bin-path)/Carewoche" "$app/Contents/MacOS/Carewoche"
cp "$root/app/Info.plist" "$app/Contents/Info.plist"
xcrun xcstringstool compile "$root/app/Resources/Localizable.xcstrings" --output-directory "$app/Contents/Resources"
mkdir -p "$app/Contents/Resources/en.lproj"

codesign --force --options runtime --sign - "$app/Contents/Resources/carewoche"
codesign --force --options runtime --sign - "$app"
codesign --verify --strict "$app"

echo "$app"
