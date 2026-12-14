#!/usr/bin/env bash
# Grade agent runs on the current tests. usage: grade_run.sh <task-dir> <run-dir>... [--modes "base new"] [--drop-regex RE]
# --modes new skips the (slow) existing-suite run; base shows regressions in existing tests.
# A run dir holds the run's workspace diff (first *.patch or *.diff found). Needs docker, a cloned repo dir in the
# submission (see its Makefile 'clone'), Dockerfile, test.patch (adds test.sh <base|new>).
set -uo pipefail
# Git Bash: docker gets C:/... paths and no MSYS path conversion (it mangles "-v /c/x:/out" into "C:\x;C")
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
wpwd() { pwd -W 2>/dev/null || pwd; }
D="${1:?usage: grade_run.sh <task-dir> <run-dir>... [--drop-regex RE]}"; shift
RUNS=(); EXTRA=(); MODES="base new"
while [ $# -gt 0 ]; do case "$1" in --modes) MODES="$2"; shift 2;; --drop-regex) EXTRA+=(--drop-regex "$2"); shift 2;; *) RUNS+=("$(cd "$1" && wpwd)"); shift;; esac; done
D="$(cd "$D" && wpwd)"; HERE="$(cd "$(dirname "$0")" && wpwd)"
. "$HERE/../../_shared/task_files.sh"; S="$(task_files_dir "$D")"   # test.patch: <task>/submission
repo=$(cd "$D" && ls -d */.git 2>/dev/null | head -1 | xargs -r dirname)
[ -n "$repo" ] || { echo "no cloned repo in $D"; exit 2; }
OUT="$D/fp-grade-$(date +%F-%H%M)"; mkdir -p "$OUT"
# the task's single image (shared with task-generator self-check and local-rollout; rebuilt only when Dockerfile/commit/base change)
TAG=$(bash "$HERE/../../_shared/task_image.sh" "$D" --repo "$D/$repo" 2>"$OUT/build.log") \
  || { echo "FAIL docker build, see $OUT/build.log and $D/image-build.log"; cat "$OUT/build.log"; exit 1; }
cp "$D/image.json" "$OUT/image.json"; echo "image $TAG"

summ() { python3 -I - "$1" <<'PY'
import sys, xml.etree.ElementTree as ET
try: root = ET.parse(sys.argv[1]).getroot()
except Exception as e: print("    no junit:", e); sys.exit(0)
tot = bad = 0; names = []
for tc in root.iter("testcase"):
    tot += 1
    if tc.find("failure") is not None or tc.find("error") is not None or tc.find("skipped") is not None:
        bad += 1; names.append(tc.get("classname", "") + "::" + tc.get("name", ""))
print(f"    {tot - bad}/{tot} pass")
for n in names[:15]: print("      not passing:", n)
if len(names) > 15: print(f"      ... {len(names) - 15} more")
PY
}
for R in "${RUNS[@]}"; do
  name=$(basename "$R"); P=$(ls "$R"/*.patch "$R"/*.diff 2>/dev/null | head -1)
  [ -n "$P" ] || { echo "== $name: no patch found"; continue; }
  mkdir -p "$OUT/$name"
  python3 -I "$HERE/strip_diff.py" "$P" "$OUT/$name/run.patch" --drop-from "$S/test.patch" "${EXTRA[@]}"
  echo "== $name"
  for mode in $MODES; do
    cat >"$OUT/$name/inner-$mode.sh" <<INNER
cd /app && git config --global --add safe.directory /app
if git apply /out/run.patch >/out/apply.log 2>&1; then echo 'applied cleanly' >>/out/apply.log; else echo 'clean apply failed, retrying with --reject (rejected hunks are NOT applied)' >>/out/apply.log; git apply --reject /out/run.patch >>/out/apply.log 2>&1; fi
git apply /in/test.patch || exit 97
ulimit -s unlimited; chmod +x test.sh; ./test.sh --output_path /out/$mode.xml $mode
INNER
    docker run --rm --network none --user root -v "$S/test.patch:/in/test.patch:ro" -v "$OUT/$name:/out" "$TAG" bash -c "
      id model >/dev/null 2>&1 || useradd -m model; chown -R model /app /out 2>/dev/null
      su model -s /bin/bash -c 'bash /out/inner-$mode.sh'" >"$OUT/$name/$mode.log" 2>&1
    echo "  $mode (exit $?)"; summ "$OUT/$name/$mode.xml"
  done
done
echo "results in $OUT"
