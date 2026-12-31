#!/bin/bash
# Checks that a fresh clone starts with Docker alone, using the documented commands.
# Works on a copy, with its own containers, volumes and ports: a running
# development environment is left untouched.
set -euo pipefail
cd "$(dirname "$0")/.."
repository=$PWD

# Under the repository rather than /tmp, which some Docker setups cannot mount.
mkdir -p data
work=$(mktemp -d "$PWD/data/check-dev.XXXXXX")
clone=$work/clone
export COMPOSE_PROJECT_NAME="placebudget-check-$$"
unset COMPOSE_FILE COMPOSE_PROFILES

cleanup() {
  code=$?
  if [ -f "$clone/compose.yaml" ]; then
    cd "$clone"
    [ "$code" -eq 0 ] || tail -n 50 "$work"/*.log 2> /dev/null || true
    docker compose down --volumes --remove-orphans > "$work/down.log" 2>&1 || cat "$work/down.log"
  fi
  cd / && rm -rf "$work"
}
trap cleanup EXIT

fail() { echo "FAILED: $*" >&2; exit 1; }

# url SERVICE PORT: address of a published port, which Docker chose.
url() { echo "http://$(docker compose port "$1" "$2")"; }

# wait_for SERVICE PORT PATH: the first startup downloads images and compiles.
wait_for() {
  local deadline=$((SECONDS + 300))
  until curl --silent --fail --output /dev/null "$(url "$1" "$2" 2> /dev/null)$3"; do
    [ "$SECONDS" -lt "$deadline" ] || fail "$1 does not answer on $3"
    sleep 1
  done
}

start() { make up > "$work/up.log" 2>&1 & }

# What a clone of the working tree would contain, uncommitted changes included.
mkdir "$clone"
git ls-files --cached --others --exclude-standard |
  while IFS= read -r file; do [ ! -e "$file" ] || echo "$file"; done |
  tar -cf - -T - | tar -xf - -C "$clone"
cd "$clone"
cat > compose.override.yaml <<'YAML'
services:
  app:
    ports: !override ["127.0.0.1::8080"]
  mailpit:
    ports: !override ["127.0.0.1::8025"]
YAML
find . -type f | sort > "$work/before"

echo "-- make up starts the application, PostgreSQL and Mailpit"
start
wait_for app 8080 /healthz
wait_for mailpit 8025 /readyz
docker compose logs app | grep '"msg":"starting","role":"all"' > /dev/null || fail "the role is not all"
docker compose exec -T postgres psql -U placebudget -c 'SELECT 1' placebudget > /dev/null || fail "no database"

echo "-- the first startup creates the data and the root key, out of Git"
[ -d data/files ] || fail "data/files is missing"
[ "$(base64 -d < data/root.key | wc -c)" -eq 32 ] || fail "data/root.key is not a 32-byte key"
[ -z "$(find data -perm -040 -o -perm -004)" ] || fail "other users can read data/"
[ -z "$(find . ! -user "$(id -u)")" ] || fail "some files do not belong to the owner of the clone"
find . -type f | sort | comm -13 "$work/before" - > "$work/created"
while IFS= read -r file; do
  git -C "$repository" check-ignore --quiet "$file" || fail "Git does not ignore $file"
done < "$work/created"

echo "-- the next startup keeps the root key"
key=$(cat data/root.key)
docker compose down > /dev/null 2>&1
wait
start
wait_for app 8080 /healthz
[ "$key" = "$(cat data/root.key)" ] || fail "the root key was replaced"

for target in migrate lint test; do
  echo "-- make $target"
  make "$target" > "$work/$target.log" 2>&1 || fail "make $target"
done
docker compose exec -T postgres psql -U placebudget -c 'SELECT 1' placebudget_test > /dev/null || fail "no test database"
grep -q '"role":"migrate"' "$work/migrate.log" || fail "make migrate did not run the migrate role"
