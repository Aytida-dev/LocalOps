#!/bin/sh
set -eu
export MACOSX_DEPLOYMENT_TARGET=13.0
cd "$(dirname "$0")/.."
app=LocalOps.app/Contents
rm -rf LocalOps.app
mkdir -p "$app/MacOS" "$app/Resources"
set --
for arch in ${ARCHS:-$(go env GOARCH)}; do
  CGO_ENABLED=1 GOARCH=$arch CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -trimpath -ldflags "-X localops/internal/update.Version=${VERSION:-}" -tags desktop,production -o "$app/MacOS/localops-app-$arch" ./cmd/localops-app
  set -- "$@" "$app/MacOS/localops-app-$arch"
done
lipo -create -output "$app/MacOS/localops-app" "$@"
rm "$@"
cp packaging/icon/localops.icns "$app/Resources/localops.icns"
cp LICENSE "$app/Resources/LICENSE"
sed "s/1\.0\.0/${VERSION:-1.0.0}/" packaging/mac/Info.plist > "$app/Info.plist"
codesign --force --sign - LocalOps.app
echo "Built LocalOps.app"
