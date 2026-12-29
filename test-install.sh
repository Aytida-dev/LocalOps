#!/bin/sh
set -eu
cd "$(dirname "$0")"
docker image inspect alpine:3.22 >/dev/null 2>&1 || docker pull alpine:3.22
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o localops ./cmd/localops
LOCALOPS_TEST_DOCKER=1 go test -count=1 -run TestLocalLabs ./internal/docker
