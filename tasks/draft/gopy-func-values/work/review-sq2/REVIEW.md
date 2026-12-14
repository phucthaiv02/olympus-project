# Independent review of solution.patch (gopy func values), round sq2

Inputs: description.md and solution.patch only (test.patch was not read). Repo go-python/gopy @ e466e0d, image
olympus-task-gopy-func-values:c0e75b5e2b11 (Python 3.12, Go 1.26.10).

solution.patch changed on disk at 16:38 while this review ran (current sha256 9716525a...). The only change was the
pybind11/nanobind exit handling (`GopyInflight` / `gopy_at_exit`). /app was switched to the new version and the pybind11/nanobind
modules were rebuilt. All exit and thread results for those two backends below come from the new version. The generated code for
pybindgen/capi/cffi and all Go/Python shim code is the same in both versions. Old-version exit results:
out-probe_exit-patch-before-1638.txt (nanobind bg 20/20 abort, pybind11 bg 4/20 SIGSEGV; the new version fixes that case).

Probe packages: fvr2/ (+ fvr2/sub, a func type from another package), fvx/ (func types without callback support),
fvbase/ (only what the base commit can bind, for base-vs-patched runs), fvdbg/ (sync callbacks + watchdog).
Scripts: probe_*.py, bench_cb.py. Raw outputs: out-*.txt. Contract table: table.md. Helpers: build.sh, run.sh, exit_loop.sh,
dbg_loop.sh, suite.sh. Build logs: logs/.

## Findings

### F1 HIGH: `runtime.KeepAlive(ref)` runs before the Python callable is called (use-after-free, wrong callable, crashes even for plain synchronous callbacks)
- Code: solution.patch:578-582 (genFuncFromCallable) generates
  `var f T = func(_a0 int) int { runtime.KeepAlive(ref); return _call(_a0) }`. While `_call` runs (waiting for the GIL,
  or inside Python), nothing keeps `ref` alive once the caller has stopped using `f`. A Go GC then runs `ref`'s finalizer,
  which reports the id. The next `go.func_handle`/`go.func_wrap`, from any thread, pops `_py_funcs[id]`. The call then
  reaches a freed object: the `_PyFunc` behind the raw `_fun_arg` on pybindgen/capi, or the freed `ffi.callback` on cffi.
  On pybind11/nanobind, `release` has removed the registry entry and Go gets 0.
- Evidence A (only the pre-existing feature, nothing kept): 8 Python threads x 3000 `Apply(lambda x: x, i)`:
  - pybindgen: SIGSEGV in 15/15 runs (out-dbg-pybindgen.txt).
  - Same generated module with only `runtime.KeepAlive(ref)` changed to `defer runtime.KeepAlive(ref)`: 0/15
    (out-experiment-keepalive-defer.txt).
  - cffi: SIGSEGV or `PyTuple_GET_SIZE` assertion on a freed object in 4/15 runs (out-dbg-cffi.txt).
  - probe_threads_apply.py (4 threads x 20000): pybindgen 3/3 SIGSEGV, capi 3/3 SIGSEGV (`AttributeError: '_PyFunc' object
    has no attribute 'wraps'` printed first), cffi 2/3 abort (out-probe_threads_apply.txt).
  - Base vs patched build of the same base-compatible package (fvbase): base pybindgen/capi/cffi 3/3 OK; patched pybindgen
    3/3 SIGSEGV, cffi 3/3 hung until the 300 s timeout (out-probe_threads_apply_base.txt).
- Evidence B (Go keeps a callable, drops it, a call already under way; probe_keepalive.py, expected 6 every round):
  - pybindgen/capi: SIGSEGV in `_Cfunc_PyCallable_Check` from `fvr2_IntFn_FromCallable.func1`.
  - cffi: SIGSEGV in `_Cfunc_gopy_cb_2`.
  - pybind11: 0 in 3/10 rounds; nanobind: 0 in 2/10 (out-probe_keepalive-*.txt).
  - Public-API variant (probe_keepalive_public.py): pybindgen returned 5 in 10/10 rounds. That means the newly registered
    `lambda x: x` was called instead of the kept `lambda x: x + 1`.
- Fix: keep `ref` alive until the call returns (`defer runtime.KeepAlive(ref)`, or `r := _call(..); runtime.KeepAlive(ref)`).

### F2 HIGH: a Python callable that Go returns can come back as `None`
- Code: solution.patch:159-165 `func_wrap`: for `h <= -2` it calls `_func_take_released()` first and only then
  `_py_funcs.get(-2 - h)`. When Go returns a callable it does not keep (`func Identity(f IntFn) IntFn { return f }`), the
  closure is unreachable as soon as the exported function returns. If a GC finalizes it before the lookup, the drain pops
  exactly that id, and a non-nil func becomes `None`.
- Evidence: probe_identity_gc.py (one Python thread, Go GC every 1 ms, 20000 x `Identity(f) is f`) returned None
  7/11/8/11/10 times on pybindgen/capi/cffi/pybind11/nanobind (out-probe_identity_gc.txt). With 8 threads and no churn:
  cffi 93/16000 None, pybind11 6/16000 (out-probe_idrace.txt). Expected: `same` every time. The description says "when it
  returns to Python, it's still the same callable", and only nil is None.
- Fix: look the id up before draining (or don't drain in func_wrap). Also make sure the id cannot be reported before Python
  has wrapped the handle: Python acknowledges, or go2py keeps a strong reference until then.

### F3 HIGH: on cffi/pybind11/nanobind, Go func values of types that have no callback support can't be passed to Go functions or methods, or called when they take such a func
- Code: bind/plainc.go:85-88 (`plainCShim.funcSupported`, which the patch leaves unchanged) still skips any function or
  method that has a func-typed parameter whose type `callbackSig` rejects. That check is stale: the patch now passes every
  func-typed parameter as a handle (gen_func.go `case sarg.isSignature()`), which works for any func type.
- Evidence: probe_fvx.py; out-probe_fvx.txt; build logs `ignoring function not supported by GOPY_BACKEND=cffi:
  fvx.ApplyErr: func(f ...ErrFn, x int) (int, error)` (also ApplyStr, ApplyVar, ApplyPtRet, Holder.Set, Meta.__call__) on
  cffi and nanobind; fvr2.ApplyStr is likewise missing on pybind11 (out-probe_main.txt).

  | call | pybindgen | cffi / nanobind |
  |---|---|---|
  | `ApplyErr(GetErr(), 3)` | 6 | AttributeError (no ApplyErr) |
  | `GetMeta()(GetStr())` | '<m>' | `TypeError: 'Meta' object is not callable` |

  The same values work as a struct field or var on every backend. The description says a func value "should pass through
  everywhere a value of the same type passes" and asks for the same result on every backend; it also names `(…, error)`
  results explicitly.
- Fix: in funcSupported, stop rejecting func-typed arguments whose type `callbackSig` doesn't support. Only `_from_callable`
  is unavailable for such types, and genFuncType already handles that.

### F4 HIGH: nanobind aborts at exit after threads used callbacks (regression; base never does)
- Evidence: 8 threads x 3000 synchronous `fvbase.Apply(lambda)` calls, then normal exit: the patched nanobind build prints
  `done thr nanobind` and then `terminate called without an active exception`, rc 134, in 3/30 runs. The base build of the
  same package: 0/30 (out-probe_thr_base-nanobind-patched.txt vs out-probe_thr_base-nanobind-base.txt). This is on the 16:38
  version with GopyInflight.
- Likely cause: a `gil_scoped_acquire` (gopy_cb_release run by the finalizer goroutine, or a trampoline) is still waiting for the
  GIL when finalization starts. GopyInflight's wait is capped at 1 s and is only entered by code that has already passed the
  `ok` check. Not confirmed: ptrace is not permitted in the container.
- Fix: never block on the GIL from the finalizer goroutine. Queue the ids instead and unregister them from Python (as
  pybindgen/capi do), or use `Py_AddPendingCall`.

### F5 MEDIUM: intermittent hangs with several Python threads (cause not identified)
- Evidence:
  - exit_loop `thr` mode (8 threads x 3000 `Discard(lambda)`): pybindgen 3/20 and nanobind 3/20 hit the 60 s timeout with no
    output (out-probe_exit.txt).
  - probe_thr_fh.py on nanobind: 2/30 hung. The faulthandler dump after 20 s shows every worker inside a Go call that had
    released the GIL (`GopyTakeReleasedPyFunc`, `fvr2_IntFn_FromCallable`, `fvr2_Discard`) and one in `RequestGC`, called from
    the pre-existing `gc.callbacks` hook (out-probe_thr_fh-nanobind-30.txt).
  - cffi: patched fvbase threads probe hung until the 300 s timeout in 2/3 runs (out-probe_threads_apply_base.txt).
  - Base build, same nanobind probe: 0/30.
  - Go stacks could not be captured (no ptrace; a Go-side watchdog never fired in the runs that crashed instead). Some of these
    hangs may be F1's use-after-free.
- Fix: re-test once F1 is fixed. If hangs remain, check the GC/finalizer/GIL interplay (RequestGC → runtime.GC, finalizer
  goroutine → GIL).

### F6 MEDIUM: callables leak when a call fails before Go takes them
- Code: gen_func.go (solution.patch:273-285) emits every `_h_<arg> = go.func_handle(...)` before the `try:`. If a later func
  argument's `func_handle` raises, the earlier registrations are never dropped. Map, slice, field and var setters call
  `func_handle` with no drop at all.
- Evidence: probe_leak.py, all 5 backends (out-probe_leak.txt):
  - 1000 x `Two(lambda, 5)` leave `py_funcs=1000`, and the first callable is still alive after GC.
  - 1000 x `mp[i] = lambda` on a `map[string]IntFn` (TypeError for the int key) add 1000 more.
  - The Go `pending` entry also stays, so its finalizer never runs.
  - Bad non-func args (`Apply(lambda, 'notint')`) and struct ctor errors are dropped correctly.
- Fix: compute the func handles inside the `try` and drop the ones already made. Wrap the setters' C call in the same
  try/except with `go.func_drop`.

### F7 MEDIUM: passing a Python callable got 10-50x slower
- Evidence: bench_cb.py on fvbase (base vs patched, best of 5, 3 rounds, noisy host; out-bench_cb.txt):

  | | base | patched |
  |---|---|---|
  | `Apply(f, i)` pybindgen | 4-6 µs | 47-92 µs |
  | `Apply(f, i)` cffi | 9-14 µs | 36-198 µs |
  | `Apply(f, i)` nanobind | 2-4 µs | 52-171 µs |
  | per invocation inside one call | — | about 1-2x base |
  | `Plain(i)` (no callbacks) | — | unchanged |

  With `gc.callbacks` cleared, patched nanobind drops to 14.75 µs. Most of the cost comes from the extra gc-tracked objects
  per registration (`_PyFunc._gopy_keep` list, `_wraps()` list). They trigger Python gen-0 collections, and each one runs the
  pre-existing `_gopy_gc_cb`, which calls `RequestGC`, a synchronous full Go `runtime.GC()`. On top of that: one more cgo
  call for the drain, `_from_callable`, `SetFinalizer`, and the mutex and map work.
- Fix: avoid per-registration gc-tracked allocations (a tuple or None instead of the lists; cache `_wraps()` per class).
  Drain only when a cheap counter says there is something to drain.

### F8 LOW: Go releases a callable, but Python only drops it at the next func_handle/func_wrap
- Evidence: probe_main.py "py callable released w/o further registration": the weakref is still alive after 50 x (Go GC +
  gc.collect) on all 5 backends; one more `Apply(lambda)` frees it.
- Fix: also drain from GoFunc `__del__`/other wrappers, or schedule the drain with `Py_AddPendingCall`.

### F9 LOW: pointer parameters of a callback still reach the callable as raw int handles (pre-existing, now inconsistent)
- Evidence: probe_main.py "callable gets struct ptr": the callable gets an `int`, `.X` raises AttributeError, and Go gets 0,
  on all 5 backends. The base commit behaves the same (out-probe_base.txt). The patch wraps func-typed callback parameters
  (`_PyFunc.wraps`) but not `*Struct` ones.
- Fix: extend `_wraps` to handle-typed parameters (`cls(handle=h)`).

### F10 LOW (note): the patch changes behavior that an existing repo test checks
- Evidence: suite.sh: `TestBindCallbacks/py3` fails on cffi, pybind11 and nanobind with `kept check: ... zero value if refused:
  False` (want True) (out-suite.txt). That test checks the old contract that kept callbacks are refused, which the patch removes
  on purpose. It only matters if test.patch doesn't update `_examples/callbacks`, which this review did not check.

## Checked and fine
- Every construct in table.md on all 5 backends. probe_main scores 78/81 per backend; the 3 failures are F3, F8, F9, plus a
  pre-existing pybindgen bug where a string callback result comes back as '' (same on base, out-probe_base.txt). Covered:
  - results and (func, error) results; methods
  - struct fields, including ctor kwargs; vars
  - slices, arrays and maps, including built from a list or dict
  - func values Go passes to callbacks; named-type methods; another package's func type
  - nil ↔ None
  - named↔unnamed assignment; named↔named and different-signature rejections; explicit conversion
  - several func args; string/bool/float/uint params; variadic and (int, error) func values
  - identity through several hops
  - keeping a func and calling it later from 1 or 8 goroutines
- Handle accounting: GoFunc handles go back to 0, and 5000 callables kept and then cleared are all released (probe_leak).
- Id counter: no duplicate ids in 24000 concurrent registrations (probe_idcounter). `_py_func_ids[0] += 1` is not formally
  atomic, but it did not race on 3.12.
- Exit, 20 runs per mode, 0 failures on all 5 backends with the current patch: kept callable idle, goroutines still calling it,
  5000 pending finalizers, live GoFuncs (out-probe_exit.txt).
- `-rename=true` (pybindgen): `mk(5).twice(1)`, `apply(...)`, field set/get and other-package methods are all OK.
- Repo suites: TestBindCallbacks|TestBindFuncs|TestCallbackRvalGIL pass on pybindgen and capi (cffi/pybind11/nanobind: F10);
  `go test ./bind/` ok (out-suite.txt).
- Code reading: the closure-address identity (`gopyPyFuncID`) is guarded by the code-pointer set and the `ids[addr]==id` check in
  the finalizer. I found no stale-address case, and the earlier reflect.MakeFunc reuse issue is gone.

## Not checked
- exe mode (`gopy exe`). pybind11/capi builds of fvx: pybind11 shares funcSupported with cffi and nanobind, and capi shares
  pybindgen's shim.
- Go goroutine stacks for the hangs in F5 (ptrace is not permitted, and SIGQUIT/SIGSEGV went to Python's handlers).
- Whether test.patch covers or updates any of the above.
