#!/bin/bash
# Every check a pull request must pass. Same command locally and in CI: scripts/check.sh
# Tests that need a database read DATABASE_URL.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f go.mod ] || { echo "no Go code yet"; exit 0; }

step() { echo "== $*"; "$@"; }

echo "== gofmt"
unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || { echo "run gofmt -w on:"; echo "$unformatted"; exit 1; }
step go mod tidy -diff
step go vet ./...
step go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
step go build ./...
step go test -race ./...
echo "ALL CHECKS PASSED"
