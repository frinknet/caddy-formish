#!/bin/sh
# unit test runner — runs gofmt, go vet, and the Go test suite inside the
# builder image produced by the Dockerfile. It never builds the image itself.
#
#   ./build.sh && sh test/unit.sh
set -eu

timeout 400 docker run --rm \
  -v caddy-sf-mod:/mod \
  -v "$PWD":/src \
  -w /src \
  -e GOMODCACHE=/mod \
  -e GOCACHE=/mod/gocache \
  -e CGO_ENABLED=0 caddy:2.11.9-builder-alpine \
  sh -c 'out=$(gofmt -l .); test -z "$out" || { echo "$out"; exit 1; }; go vet -buildvcs=false ./... && go test -buildvcs=false ./... -count=1'
