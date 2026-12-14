# Contract table (solution.patch @ e466e0d, image olympus-task-gopy-func-values:c0e75b5e2b11)

Legend: OK = matches equivalent Go; FAIL = differs; n/a = not applicable; (pre) = same failure for non-func handle types / on base.
Sources: probe_main.py (out-probe_main.txt, out-probe_main_skipconc.txt), probe_ctors.py, probe_fvx.py,
probe_conc.py, probe_addr_reuse.py, probe_leak.py, probe_exit.py, probe_fvid*.py, bench_cb.py.

## Go func value -> Python

| construct | pybindgen | capi | cffi | pybind11 | nanobind |
|---|---|---|---|---|---|
| result `func() int` closure, 2nd call == 2 | OK | OK | OK | OK | OK |
| result `(func, error)` ok / err -> exception | OK / OK (RuntimeError, same as other funcs) | OK | OK | OK | OK |
| method result (`h.Get()`) | OK | OK | OK | OK | OK |
| struct field get/set (named + unnamed, closure state) | OK | OK | OK | OK | OK |
| struct kwargs / positional init with func | OK | OK | OK | OK | OK |
| package var get/set, None | OK | OK | OK | OK | OK |
| slice elem get / iterate / ctor from list / Set_Slice | OK | OK | OK | OK | OK |
| array elem (nil) | OK | OK | OK | OK | OK |
| map value get / map arg | OK | OK | OK | OK | OK |
| map ctor from dict | FAIL (pre: also fails for `*T` values) | FAIL (pre) | FAIL (pre) | FAIL (pre) | FAIL (pre) |
| arg Go passes to python callback (Visitor) | OK | OK | OK | OK | OK |
| named func type methods (`Twice`) incl. -rename snake case | OK | n/c | OK | OK | OK |
| nil -> None (named, unnamed) | OK | OK | OK | OK | OK |
| named<->unnamed assignment, named->other named rejected | OK | OK | OK | OK | OK |
| explicit conversion `OtherFn(IntFn value)` | TypeError (assignability, not convertibility; not promised) | same | same | same | same |
| back to Go is the original func (closure address equal) | OK | n/c | OK | n/c | n/c |
| func types from another package of the same build | OK | OK | OK | OK | OK |
| string/bool/float/uint/variadic/hof/err/ptr-result func values | OK | OK | OK | OK | OK |
| reflect.MakeFunc-built func value returned right after Go dropped a py-made func | OK 0/12000 | OK 0/12000 | OK 0/12000 | FAIL 1/12000 (stale py callable returned) | FAIL 5/12000 |
| Go closure released when python drops wrapper (NumHandles back to 0) | OK | OK | OK | OK | OK |

## Python callable -> Go

| construct | pybindgen | capi | cffi | pybind11 | nanobind |
|---|---|---|---|---|---|
| argument (named / unnamed) | OK | OK | OK | OK | OK |
| field / var / slice elem / map value | OK | OK | OK | OK | OK |
| argument of a Go func value's call (Hof) | OK | OK | OK | OK | OK |
| identity back to python (1 hop, multi-hop, cross-package, converted type) | OK | OK | OK | OK | OK |
| kept, called later from one goroutine | OK (by luck, see below) | OK (luck) | OK | OK | OK |
| kept, called from many goroutines (16x200) | FAIL SIGSEGV 3/3 | FAIL SIGSEGV 3/3 | OK | OK | OK |
| many goroutines + python threads calling Go | FAIL SIGSEGV | FAIL SIGSEGV | OK | OK | OK |
| kept while python drops all refs | OK | OK | OK | OK | OK |
| released after Go drops it (with a later registration) | OK | OK | OK | OK | OK |
| released after Go drops it (no later registration) | FAIL (kept forever) | FAIL | FAIL | FAIL | FAIL |
| failed call after func_handle (bad later arg): registry/heap leak | FAIL (py_funcs +2000) | FAIL | FAIL | FAIL | FAIL |
| interpreter exit, kept callables live | OK 20/20 | OK | OK | OK | OK |
| interpreter exit, goroutine calling kept callable | OK 20/20 | OK | OK | OK | FAIL abort 20/20 |
| interpreter exit, finalizers releasing 500 callables | OK 20/20 | OK | OK | OK | FAIL abort 14/20 |
| StrFn (string result) / VarFn python callable | accepted | accepted | rejected (unsupported callback type, out of scope) | n/c | n/c |

n/c = not checked.
