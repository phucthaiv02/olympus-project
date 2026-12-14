#!/usr/bin/env bash
# usage: run_in_image.sh <name> <command...>   copies the working tree's changed files into a fresh container and runs command
set -u
NAME=$1; shift
TD=/c/Users/Tes/Desktop/ADK/olympus/pkl-codegen-self-types
docker rm -f "$NAME" >/dev/null 2>&1
docker run -d --name "$NAME" --network none pkl-selftypes-dev sleep infinity >/dev/null
cd "$TD/pkl"
for f in $(git diff --name-only) $(git ls-files --others --exclude-standard); do
  docker exec "$NAME" mkdir -p "/app/$(dirname "$f")"
  docker cp "$f" "$NAME:/app/$f" >/dev/null
done
docker exec "$NAME" bash -lc "cd /app && $*"
