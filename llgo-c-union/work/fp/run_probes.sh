#!/bin/bash
# Inside the task image: build llgo for the reference (sq4) and for the run, then run every probe with both.
# /patches holds test.patch, ref.patch, run.patch; /probes holds the probe tree; /out receives outputs.
set -u
for v in ref run; do
  rm -rf /w/$v && cp -a /app /w/$v
  cd /w/$v && git apply /patches/test.patch && git apply /patches/$v.patch || { echo "apply failed $v"; exit 1; }
  mkdir -p _probe && cp -a /probes/sq1 _probe/sq1 && cp -a /probes/sq4 _probe/sq4 && cp -a /probes/review-sq4 _probe/review4 \
    && cp -a /probes/review-sq6 _probe/review6 && cp -a /probes/fp-rd7561 _probe/fp
  go build -o /w/bin-$v/llgo ./cmd/llgo || { echo "build failed $v"; exit 1; }
done
for p in sq1/abi sq1/conv sq1/eq sq4/assign sq4/order sq4/plat review4/cabi review4/embed review4/eq review4/esc review4/fcache review4/fmtp review4/gc review4/gen review4/ident review4/lit review4/misc review4/refl review4/xpkg review6/misc6 review6/misc7 review6/rcall review6/rcall2 review6/rcall3 review6/rcall4 fp/fpgap; do
  for v in ref run; do
    mkdir -p /out/$v/$(dirname $p)
    (cd /w/$v && LLGO_ROOT=/w/$v XDG_CACHE_HOME=/tmp/cache-$v timeout 600 /w/bin-$v/llgo run ./_probe/$p > /out/$v/$p.txt 2>&1; echo "exit $?" >> /out/$v/$p.txt)
  done
  if cmp -s /out/ref/$p.txt /out/run/$p.txt; then echo "SAME $p"; else echo "DIFF $p"; fi
done
