#!/bin/sh
set -eu
export MACOSX_DEPLOYMENT_TARGET=13.0
cd "$(dirname "$0")/.."
app=LocalOps.app/Contents
rm -rf LocalOps.app
mkdir -p "$app/MacOS" "$app/Resources"
for name in localops-app localops; do
  set --
  for arch in ${ARCHS:-$(go env GOARCH)}; do
    CGO_ENABLED=1 GOARCH=$arch CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -trimpath -ldflags "-s -w -X localops/internal/update.Version=${VERSION:-}" -tags desktop,production -o "$app/MacOS/$name-$arch" ./cmd/$name
    set -- "$@" "$app/MacOS/$name-$arch"
  done
  lipo -create -output "$app/MacOS/$name" "$@"
  rm "$@"
done
cp packaging/icon/localops.icns "$app/Resources/localops.icns"
cp LICENSE "$app/Resources/LICENSE"
sed "s/1\.0\.0/${VERSION:-1.0.0}/" packaging/mac/Info.plist > "$app/Info.plist"
if [ -f dist/notices/THIRD-PARTY.txt ]; then cp dist/notices/THIRD-PARTY.txt "$app/Resources/"; fi
codesign --force --sign - "$app/MacOS/localops"
codesign --force --sign - LocalOps.app
codesign --verify --deep --strict LocalOps.app
echo "Built LocalOps.app"
