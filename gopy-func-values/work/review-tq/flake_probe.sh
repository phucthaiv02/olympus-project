#!/usr/bin/env bash
# Flakiness probe: build funcvals with every backend (reference solution), then
# run the timing/GC/exit-sensitive programs many times each.
# Also mutant M5: the solution's __del__ changes to non-func types reverted.
set -u
cd /app
git apply /task/test.patch && git apply /task/solution.patch || { echo "apply failed"; exit 1; }
export GOFLAGS=-mod=mod
go build -o /tmp/gopy . || exit 1
N=${N:-40}
for be in pybindgen capi cffi pybind11 nanobind; do
  d=/tmp/fv-$be; mkdir -p $d
  printf 'module dummy\n\nrequire github.com/go-python/gopy v0.0.0\nreplace github.com/go-python/gopy => /app\n' > $d/go.mod
  GOPY_BACKEND=$be /tmp/gopy build -vm=python3 -output=$d -package-prefix "" ./_examples/funcvals_3fa2c9 > $d/build.log 2>&1 || { echo "$be build failed"; continue; }
  cp _examples/funcvals_3fa2c9/*.py $d/
  for sc in keep pycallables callbacks containers; do
    (cd $d && PYTHONPATH=$d GOPY_BACKEND=$be python3 ./$sc.py > /tmp/ref.out 2>&1)
    diffs=0
    for i in $(seq $N); do
      (cd $d && PYTHONPATH=$d GOPY_BACKEND=$be timeout 300 python3 ./$sc.py > /tmp/got.out 2>&1)
      if ! cmp -s /tmp/ref.out /tmp/got.out; then diffs=$((diffs+1)); cp /tmp/got.out /out/flake-$be-$sc-$i.out; fi
    done
    echo "$be $sc: $diffs/$N runs differ from the first" | tee -a /out/flake-summary.txt
  done
done

# M5: revert the solution's "_decref bound in __del__" for structs, slices, maps, types
git checkout -q -- bind/gen_struct.go 2>/dev/null
python3 - <<'PY'
import re
for p in ["bind/gen_struct.go", "bind/gen_slice.go", "bind/gen_map.go", "bind/gen_type.go"]:
    s = open(p).read()
    s = s.replace('g.pywrap.Printf("def __del__(self, _decref=_%s.DecRef):\\n", g.pypkgname)', 'g.pywrap.Printf("def __del__(self):\\n")')
    s = s.replace('g.pywrap.Printf("_decref(self.handle)\\n")', 'g.pywrap.Printf("_%s.DecRef(self.handle)\\n", g.pypkgname)')
    open(p, "w").write(s)
PY
git diff --stat | tee -a /out/flake-summary.txt
go test -count=1 -v -timeout=60m -run '^TestFuncValues3fa2c9$' ./_examples/funcvals_3fa2c9/ > /out/mutant-del_unbound.log 2>&1
echo "mutant del_unbound: exit $?; failing: $(grep -E '^\s*--- FAIL: TestFuncValues3fa2c9/[^/]+/' /out/mutant-del_unbound.log | sed -E 's/.*TestFuncValues3fa2c9\///; s/ .*//' | tr '\n' ' ')" | tee -a /out/flake-summary.txt
echo done | tee -a /out/flake-summary.txt
