#!/usr/bin/env bash
# usage: run_in_image.sh <tag> <command...>
# copies the working tree's changed/untracked files of pkl/ into a fresh offline container and runs the command
set -u
TAG=$1; shift
NAME=pkl-rta-dev
TD=/c/Users/phuct/Desktop/olympus-project/pkl-recursive-typealias
docker rm -f "$NAME" >/dev/null 2>&1
MSYS_NO_PATHCONV=1 docker run -d --name "$NAME" --network none --memory 2500m --memory-swap 2500m "$TAG" sleep infinity >/dev/null
cd "$TD/pkl"
for f in $(git diff --name-only) $(git ls-files --others --exclude-standard); do
  MSYS_NO_PATHCONV=1 docker exec "$NAME" mkdir -p "/app/$(dirname "$f")"
  MSYS_NO_PATHCONV=1 docker cp "$f" "$NAME:/app/$f" >/dev/null
done
MSYS_NO_PATHCONV=1 docker exec "$NAME" bash -lc "cd /app && $*"
