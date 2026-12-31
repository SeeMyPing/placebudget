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
step go tool staticcheck ./...
step go tool actionlint
step go build ./...
step go test -race ./...
# Licenses that code under AGPL-3.0 can include. The tools are not distributed
# with the application, but the same list keeps the rule simple.
licenses=AGPL-3.0,Apache-2.0,BSD-2-Clause,BSD-3-Clause,BSL-1.0,CC0-1.0,GPL-3.0,ISC,LGPL-3.0,MIT,MPL-2.0,Unlicense,Zlib
step go tool go-licenses check --include_tests --allowed_licenses="$licenses" ./...
step go tool go-licenses check --allowed_licenses="$licenses" tool
echo "ALL CHECKS PASSED"
