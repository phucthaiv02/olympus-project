#!/bin/bash
set -u
for v in ref run; do
  rm -rf /w/$v && cp -a /app /w/$v && cd /w/$v && git apply /patches/test.patch && git apply /patches/$v.patch || exit 1
  mkdir -p _probe && cp -a /probes/fp-rd7561 _probe/fp
  go build -o /w/bin-$v/llgo ./cmd/llgo || exit 1
done
for p in fp/nocomplex/cabi fp/nocomplex/refl fp/nocomplex/rcall; do
  for v in ref run; do
    mkdir -p /out/$v/$(dirname $p)
    (cd /w/$v && LLGO_ROOT=/w/$v XDG_CACHE_HOME=/tmp/cache-$v timeout 600 /w/bin-$v/llgo run ./_probe/$p > /out/$v/$p.txt 2>&1; echo "exit $?" >> /out/$v/$p.txt)
  done
  if cmp -s /out/ref/$p.txt /out/run/$p.txt; then echo "SAME $p"; else echo "DIFF $p"; fi
done
