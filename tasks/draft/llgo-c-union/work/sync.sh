#!/bin/sh
# Regenerate the patches and apply them to /src in the dev container.
set -e
cd "$(dirname "$0")"
sh mkpatch.sh
docker cp ../test.patch cunion-dev:/tmp/test.patch >/dev/null
docker cp ../solution.patch cunion-dev:/tmp/solution.patch >/dev/null
docker exec cunion-dev bash -c 'cd /src && git checkout -q -- . && git clean -qfd && git apply /tmp/test.patch && git apply /tmp/solution.patch'
