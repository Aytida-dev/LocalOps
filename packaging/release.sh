#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export VERSION="${VERSION:-v0.0.0}"
VERSION=${VERSION#v}
rm -rf dist
mkdir dist
flags="-s -w -X localops/internal/update.Version=$VERSION"

terminal() {
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "$flags" -o "$3" ./cmd/localops
}

case ${1:-} in
  linux)
    export GOARCH="${GOARCH:-$(go env GOARCH)}"
    terminal linux "$GOARCH" dist/linux/localops
    go build -trimpath -ldflags "$flags" -tags desktop,production,webkit2_41 -o dist/linux/localops-app ./cmd/localops-app
    for kind in deb archlinux; do
      go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2 package --config packaging/linux/nfpm.yaml --packager $kind --target dist
    done
    ;;
  windows)
    for arch in amd64 arm64; do
      out=dist/windows-$arch
      terminal windows $arch $out/localops.exe
      CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build -trimpath -tags desktop,production -ldflags "$flags -H windowsgui" -o $out/localops-app.exe ./cmd/localops-app
      cp LICENSE $out/LICENSE.txt
      (cd $out && 7z a -bso0 "../localops_${VERSION}_windows_$arch.zip" localops.exe localops-app.exe LICENSE.txt)
    done
    ;;
  mac)
    ARCHS="arm64 amd64" ./packaging/mac.sh
    ditto -c -k --keepParent LocalOps.app "dist/localops_${VERSION}_mac.zip"
    terminal darwin arm64 dist/mac/arm64
    terminal darwin amd64 dist/mac/amd64
    lipo -create -output dist/mac/localops dist/mac/arm64 dist/mac/amd64
    cp LICENSE dist/mac/LICENSE
    tar -czf "dist/localops_${VERSION}_mac_terminal.tar.gz" -C dist/mac localops LICENSE
    ;;
  *)
    echo "Usage: packaging/release.sh linux|windows|mac" >&2
    exit 2
    ;;
esac
ls -l dist
