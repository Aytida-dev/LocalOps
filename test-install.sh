#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ ! -x ./localops ]; then
    CGO_ENABLED=0 go build -trimpath -buildvcs=false -o localops ./cmd/localops
fi
./localops --version
if ! ./localops doctor; then
    ./localops prepare
fi
./localops test
