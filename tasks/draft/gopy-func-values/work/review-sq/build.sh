#!/bin/bash
# usage: build.sh <pkgdir-under-/rv> <backend...>
set -e
export GOFLAGS=-mod=mod
pkg=$1; shift
rm -rf /app/_examples/$pkg; cp -r /rv/$pkg /app/_examples/$pkg
for be in "$@"; do
  d=/tmp/out-$pkg-$be; rm -rf $d; mkdir -p $d
  printf "module dummy\nrequire github.com/go-python/gopy v0.0.0\nreplace github.com/go-python/gopy => /app\n" > $d/go.mod
  (cd /app && GOPY_BACKEND=$be /tmp/gopy build -vm=python3 -output=$d -package-prefix "" ./_examples/$pkg > /rv/build-$pkg-$be.log 2>&1) && echo "built $be" || { echo "BUILD FAIL $be"; tail -30 /rv/build-$pkg-$be.log; }
done
