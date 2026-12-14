#!/usr/bin/env bash
# Review probes for the Test Quality review: determinism (3 runs of new mode)
# and mutants of the reference solution's python glue.
# Run: docker run --rm --network none -v task:/task:ro -v out:/out IMAGE bash /out/run_review.sh
set -u
cd /app
git apply /task/test.patch && git apply /task/solution.patch || { echo "apply failed"; exit 1; }
export GOFLAGS=-mod=mod
git add -A >/dev/null && git -c user.email=x@x -c user.name=x commit -qm ref >/dev/null

for i in 1 2 3; do
  start=$(date +%s)
  ./test.sh --output_path /out/junit-new-$i.xml new > /out/new-run-$i.log 2>&1
  echo "new run $i: exit $? in $(( $(date +%s) - start ))s" | tee -a /out/summary.txt
  grep -E '^\s*--- (FAIL|PASS|SKIP)' /out/new-run-$i.log | sort > /out/new-run-$i.results
done

mutate() { # name, python edit program
  git checkout -q -- .
  python3 - <<PY
import re
p = "bind/gen.go"
s = open(p).read()
$2
open(p, "w").write(s)
PY
  if git diff --quiet; then echo "mutant $1: EDIT DID NOT APPLY" | tee -a /out/summary.txt; return; fi
  go test -count=1 -v -timeout=60m -run '^TestFuncValues3fa2c9$' ./_examples/funcvals_3fa2c9/ > /out/mutant-$1.log 2>&1
  echo "mutant $1: exit $?; failing subtests: $(grep -E '^\s*--- FAIL: TestFuncValues3fa2c9/[^/]+/' /out/mutant-$1.log | sed -E 's/.*TestFuncValues3fa2c9\///; s/ .*//' | tr '\n' ' ')" | tee -a /out/summary.txt
}

# M1: a python callable that comes back from Go is a new wrapper, not the same object
mutate identity 's = s.replace("return e.fn if isinstance(e, _PyFunc) else e", "_x = e.fn if isinstance(e, _PyFunc) else e\n\t\treturn (lambda *a: _x(*a)) if _x is not None else None")'
# M2: a Go func value of another named type is taken as a python callable instead of rejected
mutate foreign_named_as_callable 's = s.replace("raise TypeError(\"cannot use Go func value of type \" + f._gotype + \" as type \" + cls._gotype)", "pass")'
# M3: a Go func value passed back to Go becomes a python callback (when the backend supports it)
mutate gofunc_as_callback 's = s.replace("\tif isinstance(f, GoFunc):\n\t\tif func_assignable(cls, f):", "\tif isinstance(f, GoFunc) and cls._from_callable is None:\n\t\tif func_assignable(cls, f):")'
# M4: only identical func types are assignable (no named <-> unnamed)
mutate strict_types 's = s.replace("return type(f) is cls or (f._gosig == cls._gosig and not (f._gonamed and cls._gonamed))", "return type(f) is cls")'
git checkout -q -- .
echo done | tee -a /out/summary.txt
