#!/bin/bash
# Every check a pull request must pass. Same command locally and in CI: scripts/check.sh
# One group only: scripts/check.sh lint|test|dev
# Tests that need a database read DATABASE_URL.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f go.mod ] || { echo "no Go code yet"; exit 0; }

step() { echo "== $*"; "$@"; }

lint() {
  echo "== gofmt"
  unformatted=$(gofmt -l .)
  [ -z "$unformatted" ] || { echo "run gofmt -w on:"; echo "$unformatted"; exit 1; }
  step go mod tidy -diff
  step go vet ./...
  step go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
  step go build ./...
}

tests() {
  step go test -race ./...
}

dev() {
  # The CI always has Docker: there, a missing Docker is a failure, not a reason to skip.
  if [ -z "${CI:-}" ] && ! docker compose version > /dev/null 2>&1; then
    echo "== SKIPPED scripts/check-dev.sh: it needs Docker Compose"
    return
  fi
  step scripts/check-dev.sh
}

case "${1:-all}" in
  lint) lint ;;
  test) tests ;;
  dev) dev ;;
  all) lint; tests; dev ;;
  *) echo "usage: scripts/check.sh [lint|test|dev]" >&2; exit 2 ;;
esac
echo "ALL CHECKS PASSED"
