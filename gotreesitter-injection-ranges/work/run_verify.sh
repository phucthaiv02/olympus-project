#!/usr/bin/env bash
# sequential verify: run_verify.sh <task-dir> <out-dir> <tag> <spec>...   spec = lab:sol:mode:n
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
D=$1; OUT=$2; TAG=$3; shift 3
for spec in "$@"; do
  IFS=: read lab sol mode n <<<"$spec"
  cat >"$OUT/inner-$lab-$mode-$n.sh" <<INNER
set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
[ "$sol" = 1 ] && { git apply /patches/solution.patch || exit 98; }
chmod +x test.sh; ./test.sh --output_path /out/$lab-$mode-$n.xml $mode
INNER
  start=$(date +%s)
  docker run --rm --network none --memory 2500m --memory-swap 2500m --cpus 2 -e GOMAXPROCS=2 --user root -v "$D:/patches:ro" -v "$OUT:/out" "$TAG" bash -c "
    id model >/dev/null 2>&1 || useradd -m model; chown -R model /app /out 2>/dev/null
    su model -s /bin/bash -c 'bash /out/inner-$lab-$mode-$n.sh'" >"$OUT/$lab-$mode-$n.log" 2>&1
  rc=$?
  echo "$lab/$mode/run$n exit=$rc secs=$(( $(date +%s)-start )) pass=$(grep -c '^--- PASS' $OUT/$lab-$mode-$n.log) fail=$(grep -c '^--- FAIL' $OUT/$lab-$mode-$n.log) skip=$(grep -c '^--- SKIP' $OUT/$lab-$mode-$n.log)"
done
echo DONE
