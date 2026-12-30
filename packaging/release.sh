#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export VERSION="${VERSION:-$(cat VERSION)}"
VERSION=${VERSION#v}
rm -rf dist
mkdir dist
flags="-s -w -X localops/internal/update.Version=$VERSION"

terminal() {
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "$flags" -o "$3" ./cmd/localops
}

notices() {
  mkdir -p dist/notices
  {
    echo "LocalOps includes the work below. Each part keeps its own licence."
    printf '\n==== Go ====\n\n'
    cat "$(go env GOROOT)/LICENSE"
    for file in internal/desktop/assets/vendor/LICENSE-*; do
      printf '\n==== %s ====\n\n' "$(basename "$file" .txt | sed 's/LICENSE-//')"
      cat "$file"
    done
    go list -deps -tags desktop,production,webkit2_41 -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/localops ./cmd/localops-app | sort -u | while read -r name version dir; do
      files=$(ls "$dir" | grep -i -E '^(licen[sc]e|copying|unlicense|notice)') || { echo "No licence found for $name" >&2; exit 1; }
      printf '\n==== %s %s ====\n\n' "$name" "$version"
      for file in $files; do cat "$dir/$file"; done
    done
  } > dist/notices/THIRD-PARTY.txt
}

case ${1:-} in
  linux)
    notices
    export GOARCH="${GOARCH:-$(go env GOARCH)}"
    terminal linux "$GOARCH" dist/linux/localops
    go build -trimpath -ldflags "$flags" -tags desktop,production,webkit2_41 -o dist/linux/localops-app ./cmd/localops-app
    for kind in deb archlinux; do
      go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2 package --config packaging/linux/nfpm.yaml --packager $kind --target dist
    done
    ;;
  windows)
    notices
    for arch in amd64 arm64; do
      out=dist/windows-$arch
      terminal windows $arch $out/localops.exe
      CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build -trimpath -tags desktop,production -ldflags "$flags -H windowsgui" -o $out/localops-app.exe ./cmd/localops-app
      cp LICENSE $out/LICENSE.txt
      cp dist/notices/THIRD-PARTY.txt $out/
      (cd $out && 7z a -bso0 "../localops_${VERSION}_windows_$arch.zip" localops.exe localops-app.exe LICENSE.txt THIRD-PARTY.txt)
    done
    ;;
  mac)
    notices
    ARCHS="arm64 amd64" ./packaging/mac.sh
    ditto -c -k --keepParent LocalOps.app "dist/localops_${VERSION}_mac.zip"
    ;;
  *)
    echo "Usage: packaging/release.sh linux|windows|mac" >&2
    exit 2
    ;;
esac
ls -l dist
