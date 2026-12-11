# Contract table (description.md -> probes), 5 backends

Patch: solution.patch sha256 9716525a... (the version dated 16:38; the C++ exit handling changed while this review ran, so the
pybind11/nanobind exit probes were re-run on it; nothing else in the patch changed, see REVIEW.md).
Columns: pb = pybindgen, capi, cffi, p11 = pybind11, nb = nanobind. OK = same as the equivalent Go program.
Probe ids refer to out-*.txt in this directory.

## Go func value -> Python

| construct | pb | capi | cffi | p11 | nb | probe |
|---|---|---|---|---|---|---|
| result, closure state (Counter: 1,2,3) | OK | OK | OK | OK | OK | probe_main "Counter closure state" |
| (func, error) result, ok / error -> exception | OK | OK | OK | OK | OK | probe_main "(func,error) ok/err" |
| method result | OK | OK | OK | OK | OK | probe_main "method result" |
| struct field get (value / nil -> None) | OK | OK | OK | OK | OK | probe_main "struct field get", "struct field G nil" |
| package var get (value / nil) | OK | OK | OK | OK | OK | probe_main "package var get/U nil" |
| slice elements, iteration, nil element | OK | OK | OK | OK | OK | probe_main "slice elems/iter" |
| array elements | OK | OK | OK | OK | OK | probe_main "array elems" |
| map values | OK | OK | OK | OK | OK | probe_main "map value" |
| argument Go passes to a Python callback (wrapped as IntFn) | OK | OK | OK | OK | OK | probe_main "Go passes func to Py callback", "GiveFunc arg type" |
| named func type method (IntFn.Twice) | OK | OK | OK | OK | OK | probe_main "named method Twice" |
| func type from another package (call, method, as arg) | OK | OK | OK | OK | OK | probe_main "other pkg ..." |
| string/bool/float/uint params of a Go func value | OK | OK | OK | OK | OK | probe_main "str/bool/float/uint params" |
| variadic Go func value call | OK | OK | OK | OK | OK | probe_main "variadic call" |
| Go func value with (int, error) result, call | OK | OK | OK | OK | OK | probe_main "(int,error) call ok/err" |
| Go func value taking *Pt wrapper | OK | OK | OK | OK | OK | probe_main "PtFn call w/ struct ptr" |
| func returning func | OK | OK | OK | OK | OK | probe_main "func returning func" |
| closure alive while Python holds it (after Go GC) | OK | OK | OK | OK | OK | probe_main "closure alive after Go GC" |
| GoFunc handles freed when Python drops wrappers | OK | OK | OK | OK | OK | probe_leak "5000 GoFunc made+dropped" (handles=0) |
| __call__ of a func type whose param is a func type without callback support (Meta(StrFn)) | OK | n/a | **missing** | n/a | **missing** | probe_fvx "GetMeta()(GetStr())" |
| method of a struct taking such a func type (Holder.Set(StrFn)) | OK | n/a | **missing** | n/a | **missing** | probe_fvx |

## Go func value -> back to Go

| construct | pb | capi | cffi | p11 | nb | probe |
|---|---|---|---|---|---|---|
| argument | OK | OK | OK | OK | OK | probe_main "GoFunc back as arg" |
| Go returns the original closure | OK | OK | OK | OK | OK | probe_main "GoFunc identity" |
| named -> unnamed param, unnamed -> named | OK | OK | OK | OK | OK | probe_main "named->unnamed arg", "unnamed ..." |
| named -> other named refused (TypeError) | OK | OK | OK | OK | OK | probe_main "OtherFn value as IntFn refused" |
| different signature refused | OK | OK | OK | OK | OK | probe_main "IntFn as sub.Op refused" |
| explicit conversion OtherFn(f) | OK | OK | OK | OK | OK | probe_main "explicit conversion" |
| struct field set (value, None, unnamed<-named) | OK | OK | OK | OK | OK | probe_main "struct field set ..." |
| package var set (value, None, unnamed) | OK | OK | OK | OK | OK | probe_main "var set ..." |
| kept by Go, called from goroutines after Python dropped wrapper | OK | OK | OK | OK | OK | probe_main "Kept GoFunc after py drop" |
| function argument whose func type has no callback support (ErrFn, StrFn, VarFn, PtRet) | OK | n/a | **function missing** | n/a | **function missing** | probe_fvx "ApplyErr/ApplyStr/ApplyVar/ApplyPtRet" (build log: "ignoring function not supported") |
| same types as struct field / var (setter) | OK | n/a | OK | n/a | OK | probe_fvx "Holder.S =", "Set_VS" |

(n/a: fvx was built for pybindgen, cffi, nanobind; capi shares pybindgen's shim, pybind11 shares nanobind's/cffi's funcSupported.)

## Python callable -> Go

| construct | pb | capi | cffi | p11 | nb | probe |
|---|---|---|---|---|---|---|
| argument (named, unnamed) | OK | OK | OK | OK | OK | probe_main "callable arg" |
| str/bool/float/uint params, float result | OK | OK | OK | OK | OK | probe_main "callable ... -> float" |
| string result | '' + TypeError printed (pre-existing) | same | function missing | missing | missing | probe_main "-> str", probe_base (same on base) |
| *Pt param arrives as int handle, not a Pt wrapper | int | int | int | int | int | probe_main "callable gets struct ptr", probe_base (same on base) |
| callable for a func type with a func param (HigherFn) gets IntFn | OK | OK | OK | OK | OK | probe_main "callable for HigherFn gets IntFn" |
| argument of a Go func value's call | OK | OK | OK | OK | OK | probe_main "GoFunc call with callable arg" |
| several func args, mixed | OK | OK | OK | OK | OK | probe_main "two/three func args" |
| struct field (setter, ctor kwarg), var | OK | OK | OK | OK | OK | probe_main "struct field set callable", "struct ctor kw", "var set callable" |
| slice append/set, slice from list | OK | OK | OK | OK | OK | probe_main "slice ..." |
| map set, map from dict | OK | OK | OK | OK | OK | probe_main "map ..." |
| returned to Python as the same callable (1 hop, several hops, named<->unnamed) | OK | OK | OK | OK | OK | probe_main "callable identity ..." |
| ... while the Go GC runs | **None 7/20000** | **None 11/20000** | **None 8/20000** | **None 11/20000** | **None 10/20000** | probe_identity_gc |
| kept, called later, from a goroutine, from 8 goroutines | OK | OK | OK | OK | OK | probe_main "kept ..." |
| kept, many goroutines + Python threads | **SIGSEGV** | **SIGSEGV** | OK | OK | OK | probe_conc |
| kept, Go drops it while a call is already under way | **SIGSEGV / wrong callable called** | **SIGSEGV** | **SIGSEGV / abort** | **returns 0 (3/10)** | **returns 0 (2-3/10)** | probe_keepalive, probe_keepalive_public |
| released after Go drops it, no further registration | kept | kept | kept | kept | kept | probe_main "released w/o further registration" |
| released after next registration | OK | OK | OK | OK | OK | probe_main |
| call fails before Go (bad int arg) does not leak | OK | OK | OK | OK | OK | probe_leak "1000 Apply(lambda, 'notint')" |
| 2nd func arg not callable: 1st callable leaks | **leak** | **leak** | **leak** | **leak** | **leak** | probe_leak "1000 Two(lambda, 5)" |
| map[wrong key type] = callable leaks | **leak** | **leak** | **leak** | **leak** | **leak** | probe_leak |
| 5000 kept then cleared: all released | OK | OK | OK | OK | OK | probe_leak |
| process exit, 20 runs each: kept idle / goroutines still calling / 5000 pending finalizers / live GoFuncs | 0/20 | 0/20 | 0/20 | 0/20 | 0/20 | out-probe_exit.txt (C++ rows on the 16:38 patch) |
| 8 threads x 3000 registrations, then exit (thr) | **3/20 hang (60 s timeout)** | 0/20 | 0/20 | 0/20 | **3/20 hang** | out-probe_exit.txt |
| 8 threads x 3000 sync callbacks (fvbase.Apply), then exit; base 0/30 | | | | | **3/30 abort at exit (terminate)** | out-probe_thr_base-nanobind-*.txt |
| 8 threads x 3000 sync callbacks (fvdbg.Apply) | **15/15 SIGSEGV** (0/15 with defer KeepAlive) | | 4/15 SIGSEGV/abort | | | out-dbg-*.txt, out-experiment-keepalive-defer.txt |
