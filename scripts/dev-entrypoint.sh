#!/bin/bash
# Entrypoint of the development container, see compose.yaml.
# Without argument: prepares data/, then builds and runs the application.
# With arguments: runs that command instead.
set -euo pipefail

# Act as the owner of the clone, so that no file ends up belonging to root on the host.
owner=$(stat --format=%u:%g .)
if [ "$(id -u):$(id -g)" != "$owner" ]; then
  chown "$owner" "$HOME"
  exec setpriv --reuid="${owner%:*}" --regid="${owner#*:}" --clear-groups "$0" "$@"
fi

[ $# -eq 0 ] || exec "$@"

# Only the owner may read the uploaded files and the root key.
umask 077
mkdir -p data/files
if [ ! -e data/root.key ]; then
  # Moved into place once complete: an interrupted startup must not leave half a key.
  head -c 32 /dev/urandom | base64 > data/root.key.tmp
  mv data/root.key.tmp data/root.key
  echo "created the development root key: data/root.key"
fi

go build -o /tmp/placebudget ./cmd/placebudget
exec /tmp/placebudget
