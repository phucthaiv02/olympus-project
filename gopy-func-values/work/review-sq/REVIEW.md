# Independent review of solution.patch (gopy func values)

Scope: description.md and solution.patch only (test.patch was not read). Repo: go-python/gopy @ e466e0d, image
olympus-task-gopy-func-values:c0e75b5e2b11 (Python 3.12.16, Go 1.26.10). All probes are in this directory. Each
`out-*.txt` is the raw output of the probe with the same name. The full contract table is in table.md.

## Findings

### F1 HIGH: pybindgen/capi segfault when a kept Python callable is called from several goroutines
- Evidence: probe_conc.py (16 goroutines x 200 calls of a kept callable) gives `SIGSEGV: segmentation violation`, exit 131, in 3/3 runs on pybindgen and on capi. cffi, pybind11 and nanobind print `CONC OK ... 64000` (out-probe_conc.txt). The trace shows `main._Cfunc_PyTuple_New` in `fvprobe_IntFn_FromCallable.func1` while other goroutines wait in `PyGILState_Ensure`. probe_main.py `concurrent goroutines + py threads` crashes the same way (out-probe_main.txt).
- Cause: the Go closure from `pyCallback` (bind/symbols.go, kept by the patch as `py2go`) calls `PyGILState_Ensure` and then the other C-API calls as separate cgo calls, without `runtime.LockOSThread`. The goroutine can move to another OS thread between two of those calls, so the later calls run on a thread with no Python thread state.
- Experiment: adding `runtime.LockOSThread(); defer runtime.UnlockOSThread()` before `PyGILState_Ensure` in a scratch copy fixes it: 3/3 `CONC OK capi-lock 64000` (out-probe_conc_lockosthread_experiment.txt).
- Base: the same crash already happens on the base commit when a callback is called from goroutines during the call (probe_parbase.py, out-probe_parbase.txt). But the description now promises "Go can hold onto it for later calling, even from another goroutine", and that promise breaks on 2 of 5 backends.
- Suggested fix: lock the OS thread for the whole closure body in `pyCallback`, or move the Ensure/build/call/Release sequence into one C helper.

### F2 HIGH: nanobind aborts at interpreter exit while Go still calls or releases kept callables
- Evidence: probe_exit.py, `background` mode (a goroutine keeps calling a kept callable while the script ends): nanobind gives `terminate called without an active exception`, rc 134, in 20/20 runs. `finalizer` mode (500 kept callables dropped and GC'd just before exit): rc 134 in 14/20 runs. The other 4 backends gave 0/20 for every mode (out-probe_exit.txt).
- Cause: `gopy_cb_release` (solution.patch:889-895) and the trampolines call `nb::gil_scoped_acquire`, and so `PyGILState_Ensure`, while the interpreter is finalizing. The `Py_IsInitialized()` check is racy: it stays true during most of finalization. CPython 3.12 then ends the thread with a forced unwind, which hits the C++ frames and calls terminate.
- Suggested fix: set a flag from an atexit hook (or check `_Py_IsFinalizing()`) and skip both the release and the call when it is set. Once finalization starts, have the trampolines return the zero value without touching the GIL, as cffi's gopyCallbackScope does.

### F3 MEDIUM: a Go func value can come back to Python as a stale, unrelated Python callable
- Evidence: probe_addr_reuse.py runs `Discard(py lambda)`, then `GCThenReflect(5)`, which returns a `reflect.MakeFunc` func value. Over 12000 iterations, pybind11 returned the dropped lambda (`('function', -999)`) 1 time and nanobind 5 times. pybindgen, capi and cffi returned it 0 times (out-probe_addr_reuse.txt).
- Cause: `gopyPyFuncID` (solution.patch:599-608) identifies a func by the raw closure address in `gopyPyFuncs.ids`. The finalizer is set on `ref`, not on the closure `w`. So `w` can be freed, and its address reused by another `reflect.MakeFunc` closure (same code pointer `gopyMakeFuncCode`), before the finalizer removes the entry.
- Suggested fix: store a `weak.Pointer` to the closure together with the id and check that it is still live and equal, or attach the id to the closure itself rather than looking it up by address.

### F4 MEDIUM: big performance regression on the existing callback path
- Evidence: bench_cb.py on `_examples/callbacks` `Sum`, base vs patched (out-bench_cb.txt):

  | backend | pass a callable + 1 call (base → patched) | per invocation (base → patched) |
  |---|---|---|
  | capi | 2.83 → 22.08 µs | 1.55 → 2.76 µs |
  | cffi | 7.34 → 42.73 µs | 0.89 → 2.25 µs |
  | nanobind | 1.03 → 19.75 µs | 0.32 → 1.28 µs |

- Cause: every callable argument now costs an extra cgo call to drain released ids (`_func_take_released`), a `_PyFunc`, a `_FromCallable` cgo call, a `reflect.MakeFunc`, a `SetFinalizer` and map work. Every invocation also goes through `reflect.Value.Call` (gopyKeepPyFunc, solution.patch:560-584).
- Suggested fix: generate a typed wrapper closure per func type instead of using `reflect.MakeFunc`. Drain released ids only when the list is non-empty: keep a counter visible to Python, or drain in batches.

### F5 MEDIUM: leak when the Go call never takes the registered callable
- Evidence: probe_leak.py calls `m.Apply(lambda x: x, "notint")` 2000 times. Each call raises TypeError after `func_handle` has registered the lambda. Afterwards `py_funcs=2000` and Go heap objects grow from about 400 to about 8400–12500 on all 5 backends (out-probe_leak.txt). The Go `pending` entry keeps `w` alive, so its finalizer never runs either. On pybind11/nanobind the C++ registry entry stays too.
- Cause: go.py `func_handle` (solution.patch:130-145) registers eagerly, and nothing removes the entry if Go never calls `funcFromHandle`. The same happens when a later argument's own `func_handle` raises TypeError.
- Suggested fix: when the wrapper call raises, drop pending ids (a `GopyDropPending(id)` export called from a try/except in the wrapper), or register lazily on the Go side.

### F6 LOW: a callable Go has released is only dropped at the next registration
- Evidence: probe_main.py `py callable released w/o further registration`: `got=False` on all 5 backends. The same check with one more `Apply(lambda)` per loop passes (out-probe_main.txt, out-probe_main_skipconc.txt).
- Cause: only `func_handle` calls `_func_take_released`.
- Suggested fix: also drain in `func_wrap`, in GoFunc `__del__`, or through `Py_AddPendingCall` from the finalizer.

### F7 LOW: a func-valued map can't be built from a dict
- Evidence: probe_ctors.py / probe_fvx.py: `Map_string_fvprobe_IntFn({"a": f})` gives `TypeError: 'function' object cannot be interpreted as an integer` on all backends.
- The same constructor already fails for pointer values (`Map_string_Ptr_fvx_Item({"a": it})` gives `'Item' object cannot be interpreted as an integer`), so this is not new.
- Cause: gen_map.go `__init__` calls `_set(self.handle, k, v)` without `pyHandleOf`.
- Suggested fix: use `pyHandleOf(esym, …, "v")` in the dict-init loop. It would fix pointers too.

### F8 LOW: explicit conversion between named func types is refused
- Evidence: probe_main.py `explicit conversion OtherFn(IntFn)` gives `TypeError: cannot use Go func value of type fvprobe.IntFn as type fvprobe.OtherFn`. Go allows `OtherFn(f)` because the underlying types are identical.
- Cause: the class constructor uses `func_handle`, which checks assignability, not convertibility.
- The description only promises assignment rules, so this is low.

## Checked and fine (all 5 backends unless noted)
- Go func values as:
  - results, including `(func, error)` with the error raised as an exception
  - method results
  - struct fields (get/set, kwargs and positional init)
  - package vars, slice/array elements and slice ctor from a list
  - map values
  - arguments Go passes to a Python callback
- Methods of named func types, including snake_case with `-rename`.
- nil ↔ None.
- Named/unnamed assignment, with a different named type rejected.
- Func types from another package of the same build.
- string/bool/float/uint/variadic/higher-order/error/pointer-result signatures.
- A Go func passed back to Go is the original closure (address-equal) on pybindgen and cffi (probe_fvid.py).
- Closure state is kept, and Go handles return to 0 after Python drops the wrappers (probe_leak.py, 20000 loops).
- Python callables:
  - as arguments, fields, vars, slice elements and map values
  - inside a Go func value's call
  - identity back to Python after 1 hop, after several hops and across packages
  - kept while Python drops every reference
  - released after Go drops them once another registration happens
- Many goroutines plus Python threads: fine on cffi, pybind11 and nanobind.
- Interpreter exit with live kept callables: no crash on any backend.
- Packages without func types: the generated code differs only by the added preamble, with no added per-call cost (out-diff-nonfunc-pkg.txt).
- Existing suite (out-existing-suite*.txt):
  - `go test ./bind/` ok.
  - capi: TestBindCallbacks, TestBindFuncs and TestCallbackRvalGIL all pass.
  - cffi/nanobind: TestBindFuncs and TestCallbackRvalGIL pass.
  - cffi/nanobind TestBindCallbacks fails only on the old line `kept check: ... zero value if refused: True` (now `False`). That line asserts the old "refuse kept callbacks" behaviour, which the description reverses. It is an expected behaviour change, and the patch leaves `_examples/callbacks/test.py` unchanged.

## Not checked
- `gopy exe` / `gopy pkg` modes.
- macOS and Windows; free-threaded Python and Python versions other than 3.12.
- Exceptions raised by callables (out of scope).
- Original-closure identity on capi, pybind11 and nanobind (checked on pybindgen and cffi only).
- `-rename` on capi and the C++ backends.
- Unsupported callback types such as a StrFn callable: pybindgen/capi accept it and cffi rejects it. The description puts these out of scope, so they were not counted as findings.
