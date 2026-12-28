#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-mmacosx-version-min=13.0"
export CGO_LDFLAGS="-mmacosx-version-min=13.0"
export PATH="$PWD/build/darwin:$PATH"
bundle="bin/Even Glasses MyGo.app/Contents"
mkdir -p "$bundle/MacOS" "$bundle/Resources"
go build -tags mygo -trimpath -ldflags="-s -w -extld=even-link" -o "$bundle/MacOS/even-mygo" .
cp build/darwin/icons.icns "$bundle/Resources/"
mkdir -p "$bundle/Resources/mediaremote"
cp -R build/darwin/mediaremote/. "$bundle/Resources/mediaremote/"

# The standalone vendor simulator uses its own SDK bridge. Never bundle the
# React entry point or run a frontend build for the native desktop client.
bridge="$bundle/Resources/simulator/frontend/dist"
sim="frontend/node_modules/@evenrealities/sim-darwin-$(uname -m)/bin/evenhub-simulator"
if [[ -f frontend/dist/simulator.html && -x "$sim" ]]; then
  mkdir -p "$bridge/assets"
  cp "$sim" "$bundle/MacOS/evenhub-simulator"
  cp frontend/dist/simulator.html "$bridge/"
  # Only copy the SDK bundles referenced by this simulator entry.
  grep -Eo 'assets/[A-Za-z0-9_-]+\.js' frontend/dist/simulator.html | while read -r file; do
    cp "frontend/dist/$file" "$bridge/assets/"
  done
fi
cp build/darwin/Info.plist "$bundle/Info.plist"
plutil -replace CFBundleExecutable -string even-mygo "$bundle/Info.plist"
plutil -replace CFBundleIdentifier -string com.wangyuche.evencontrol.mygo "$bundle/Info.plist"
plutil -replace CFBundleName -string "Even Glasses MyGo" "$bundle/Info.plist"
plutil -replace LSMinimumSystemVersion -string 13.0 "$bundle/Info.plist"
codesign --force --deep --sign - "$bundle/.."
