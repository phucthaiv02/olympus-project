#!/bin/bash
# usage: build.sh <gopy-binary> <tag> <pkgdir-under-/rv2> <backend...>   (binds pkg and pkg/sub if present)
set -e
export GOFLAGS=-mod=mod
gp=$1; tag=$2; pkg=$3; shift 3
root=/app; [ "$gp" = /tmp/gopy-base ] && root=/base
rm -rf $root/_examples/$pkg; cp -r /rv2/$pkg $root/_examples/$pkg
pkgs="./_examples/$pkg"; [ -d /rv2/$pkg/sub ] && pkgs="$pkgs ./_examples/$pkg/sub"
for be in "$@"; do
  d=/tmp/out-$tag-$pkg-$be; rm -rf $d; mkdir -p $d
  printf "module dummy\nrequire github.com/go-python/gopy v0.0.0\nreplace github.com/go-python/gopy => $root\n" > $d/go.mod
  (cd $root && GOPY_BACKEND=$be $gp build -vm=python3 -output=$d -package-prefix "" $pkgs > /rv2/logs/build-$tag-$pkg-$be.log 2>&1) && echo "built $tag $be" || { echo "BUILD FAIL $tag $be"; tail -30 /rv2/logs/build-$tag-$pkg-$be.log; }
done
