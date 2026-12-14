# Task: Run-time panics in GopherJS programs don't match the errors gc produces (gopherjs/gopherjs)

- Repo: https://github.com/gopherjs/gopherjs (BSD-2-Clause, Go, 13.2K stars, last commit 2026-12-01; `repo_check.sh gopherjs/gopherjs` OK on 2026-12-10)
- Commit: c60e599cb24a9b47c5a11ada704aa1e573a869f2 (2026-12-01, "Merge pull request #1466"). `git ls-remote` on 2026-12-10: `HEAD` and `refs/heads/master` = this SHA (latest).
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all_used 4/50, mine 0/12, checked 2026-12-10 (`slots.sh usable` row `gopherjs/gopherjs,2026-12-10,yes,BSD-2-Clause,4,50,0,12,`; `slots.sh need gopherjs/gopherjs` prints nothing)
- Title: Run-time panics in GopherJS programs don't match the errors gc produces
- Language: go — Category: bugfix
- Status: PILOT (stage 1 only). No test.patch / solution.patch. Next: trial rollout (`local-rollout`); write tests/solution only if ≥ 250K.

## Description (English, `description.md`)

Vietnamese source `description_vi.md` (= `desc-vi/description.vi.md`), raw gtx `desc-vi/description.gtx-raw.md`. 275 words (`wc -w`), 15 requirement clauses (below). Model: int128 (`platform-trajectories/llgo/content/description.md`) and `llgo-c-union/description.md` v2: request + one syntax example; one broad invariant + list of contexts; external oracle (gc / `go run`); no out-of-scope paragraph (rule "Không loại trừ sớm"). No exact error strings in the description (G15).

`make_description.py` run with system Python (no `uv`). First pass (one long list of verbless fragments) was rewritten in Vietnamese as full sentences; second pass translated completely (no truncation). Hand fixes on the gtx output (meaning/grammar only):
- "so that the run-time panic of the program is the same as when building with" → "so that run-time panics behave the same as when the program is built with"
- "When an operation causes an error when running according to Go spec" → "When an operation causes a run-time error under the Go spec"
- "Bit shifts with negative shifts are the same" → "The same goes for shifts by a negative count"
- "an unhashed value as the key of a map with an interface key" → "an unhashable value as the key of a map whose key type is an interface"
- zero-width spaces removed in "method values ​​from"
- "All of the above errors must also occur within a generic function." (wrong meaning) → "All of the above must also hold when the error happens inside a generic function."
- "should print exactly as it did when run with" → "must print exactly what it prints when run with"

## Verified facts at the pinned commit (read in `gopherjs/`; nothing executed — Windows Application Control blocks go test binaries, Docker not allowed in this stage)

| Context | Code | State at c60e599 | gc 1.21 (from Go runtime source knowledge, to be confirmed in the image) |
|---|---|---|---|
| string index `s[i]` | `compiler/expressions.go:548-549` `%e.charCodeAt(%f)` | **no bounds check** → NaN | `index out of range [5] with length 3` (boundsError) |
| array/slice/ptr-to-array index read, write, `&a[i]` | `compiler/utils.go:895-907` `rangeCheck` used at `expressions.go:284,287,523,526`, `statements.go:761,767` | panics, text `runtime error: index out of range` only | `index out of range [i] with length n`; negative index: `index out of range [-1]` (no length) |
| slice expressions (2- and 3-index) on slices/arrays | `compiler/prelude/prelude.js:268-283` `$subslice` | one text `slice bounds out of range` for every failing bound | per bound: `[:h] with capacity c`, `[l:h]`, `[::m] with capacity c`, `[:h:m]`, `[l:h:]`, negative forms |
| string slicing | `prelude.js:286-291` `$substring` | same single text | `[:h] with length n`, `[l:h]` |
| slice → `*[N]T` | `prelude.js:306-310` `$sliceToGoArray` | `cannot convert slice with length X to pointer to array with length N` | `cannot convert slice with length X to array or pointer to array with length N` (the other path, `types.js:156`, already uses gc's text; `tests/arrays_test.go:178,195` assert it) |
| shifts with signed count | `expressions.go:428-445` (32-bit: `y < 32 ? x << y : 0`, `x >> $min(y,31)`), `expressions.go:358-361` → `numeric.js:45-90` `$shiftLeft64/$shiftRight*64` | **no panic** for negative count (gorepo known fail `fixedbugs/issue19113.go`, category lowLevelRuntimeDifference) | `negative shift amount` |
| close of nil channel | `goroutines.js:287-291` `$close`, `types.js:594-595` shared `$chanNil` | **no panic**; sets `$chanNil.$closed = true`, so later sends on any nil channel panic "send on closed channel" and receives return zero (state corrupted) | `close of nil channel` (plainError: no `runtime error: ` prefix) |
| close of closed / send on closed (incl. select) | `goroutines.js:236,259,289,324,378` via `$throwRuntimeError` | text has `runtime error: ` prefix (runtime `errorString`, `natives/src/runtime/runtime.go:479-489`) | plainError, **no prefix** |
| assignment to nil map | `compiler/statements.go:710` via `$throwRuntimeError` | `runtime error: assignment to entry in nil map` | plainError `assignment to entry in nil map` (no prefix); `tests/map_test.go:55` uses `strings.Contains`, still passes after a fix |
| unhashable dynamic key in interface-keyed map (lookup, assign, delete, literal, struct/array keys with interface fields) | `types.js:41-46` `$ifaceKeyFor` → `c.keyFor` undefined for slice/map/func types; struct/array keyFor `types.js:147,263` | JS TypeError → recovered as `*js.Error` (not runtime.Error); issue #323 open | `hash of unhashable type []int` (inner type) |
| failed type assertion | `expressions.go:825-827` → `types.js:806-814` `$assertType` passes `_interface = nil`; `runtime.go:32-66` | text `interface conversion: interface is string, not int` (static type always "interface"); `pkgpath()` stub returns "" | `interface conversion: interface {} is string, not int` / `main.I is nil, not ...` |
| method value from nil interface | `prelude.js:218-231` `$methodVal` binds `$ifaceNil.M` (`types.js:197`) | no panic at evaluation (panics later when called) — **not executed** | panics at evaluation, nil pointer dereference |
| nil-interface method via type parameter | generic call emission | gorepo known fail `typeparam/issue51521.go` "different panic message" — exact base behaviour **not executed** | nil pointer dereference |
| already gc-compatible (kept inside the invariant, not claimed as gaps) | divide by zero (`expressions.go:420,427`, `numeric.js:129`), nil pointer deref incl. PR #1435's field/array cases (`prelude.js:76`, `types.js:165,224,286`), nil func call (zero func = `$throwNilPointerError`, `types.js:367`), nil-interface direct method call (`types.js:197`), comparing uncomparable (`prelude.js:666`), `makeslice`/`makechan` | — | — |

Uncaught panics: `goroutines.js:44-58` throws a JS `Error(msg)` (node prints a JS stack, not gc's `panic: ...` + goroutine dump). Not in the description; tests use `recover()` and printed output only.

PR #1435 (merged 2026-05-12, "[go1.21] Adding more nil-aware checks"): nil checks for `&p.f`, `*p` of struct/array pointers, `PanicNilError`, nil cast (#843). None of the gaps above; all nil-pointer-deref cases it fixed are excluded from the claimed gaps.

## Duplicate checks (2026-12-10)

| # | Check | Keywords / paths | Result | Evidence |
|---|---|---|---|---|
| 1 | code in repo | `code_check.sh` "charCodeAt", "index out of range", "negative shift", "close of nil channel", "keyFor", "plainError", "boundsError", "hash of unhashable" (`dup/code_check.txt`) | not implemented | no `boundsError`/`plainError`/"negative shift"/"close of nil channel" anywhere; "index out of range" only the bare text in `utils.go:907` and reflect natives |
| 2 | removed on purpose | same (`dup/code_check.txt`) | no | "hash of unhashable type" added in bcbefcb9 (2014, for `test/recover2.go`) and removed in e06b5507 (2014, "fixed maps with struct keys (fixes #102)") because struct keys became hashable — not a decision against the panic |
| 3 | PRs by keyword | `dup_search.sh` 10 phrases (`dup/dup_search.txt`) | none | PR hits are unrelated (GOPATH message, Go 1.9/1.17/1.20 bumps, Swapper, internalize). Commits: f616de5a "fixed index out of range check" (2015), cfdc9b47 "3-index and runtime errors" (2013) — the current single-text design |
| 4 | code of other PRs | `pr_code_check.sh --limit 400` on `compiler/utils.go compiler/prelude compiler/natives/src/runtime compiler/expressions.go`, grep `index out of range \[`, `negative shift`, `unhashable`, `close of nil channel`, `with length`, `plainError`, `boundsError` (`dup/pr_code_check.txt`); `gh pr diff 1435`, `gh pr diff 1462` (`dup/pr1462.diff`) | none | only `with length` hits: #1451/#1424 (`unsafe.Slice` tests), #1398 (Go 1.20 slice→array conversion text). Open PRs touching these files: #1469 (globalThis), #1468 (nil array-pointer conversion, #1241), #1462 (WIP go1.22 scratch pad: no runtime-error lines) |
| 5 | similar issues | `issue_check.sh show` #543, #732, #563, #323, #856, #1415 (`dup/issue_check.txt`) | open, not declined | #563 open, label bug, dmitshur: "not correct behavior according to the Go spec"; #323 open (unhashable keys), PR #324 closed unmerged (2015, about JS funcs as keys); #543 (substring bounds) and #732 (negative len) closed completed — older, narrower, already fixed |
| 6 | design decisions | gorepo `knownFails` categories (`tests/gorepo/run.go:106,110,143`) | RISK, not DROP | issue19113 (negative shift) and issue51521 are tagged `lowLevelRuntimeDifference` ("difficult to work around"), issue30116 is plain known fail. No doc/roadmap says "won't fix" |
| 7 | ecosystem / forks | 30 newest forks (`dup/forks.txt`), compare of 9 recently pushed forks vs master, branches of 5 | none | 8 forks 0 ahead; mkke 12 ahead (parallel build/perf); akzarma `fix/nil-array-pointer-conversion` (= #1468). No fork branch for runtime errors. `gh search code` not used for forks (not indexed) |
| 8 | this project | `ls -d *gopherjs*`; `gopherjs-evaluation-order/solution.patch`, `gopherjs-pointer-conversions/solution.patch` | different behaviour | evaluation-order: evaluation order of assignments/calls (touches `statements.go:710` only to reorder evaluation, 2 lines); pointer-conversions: pointer conversion identity. Neither changes error values/texts. Derivative risk low but same repo (see risks) |

## Layers to change (files read)

1. Compiler emission: `compiler/expressions.go` (string index check; index/slice sites pass index, length/capacity and signedness; shift count check for 32-bit; type assertion passes the static interface type; method value on interface checks nil), `compiler/statements.go` (index assignment sites, nil-map assignment), `compiler/utils.go` (`rangeCheck`).
2. Prelude JS: `prelude.js` (`$subslice`, `$substring`, `$sliceToGoArray`, `$methodVal`), `numeric.js` (64-bit shifts), `goroutines.js` (`$close`, `$send`, select), `types.js` (`$chanNil`, `$ifaceKeyFor` + keyFor for unhashable kinds, struct/array keys, `$assertType`).
3. Runtime natives: `compiler/natives/src/runtime/runtime.go` (a bounds error type with gc's formatting incl. negative/unsigned forms, a plain (unprefixed) error type, hooks exported to the prelude, `TypeAssertionError` `_interface`/`pkgpath`).
4. Generic instances: same emission through `compiler/internal/typeparams` instances; method calls through type parameters.
5. Test harness: `tests/gorepo/run.go` known-fail list (issue30116, issue30116u, issue19113, issue51521 would become "unok" when fixed).

Copyable template: gc's `runtime/error.go` (`boundsError`, `boundsErrorFmt`, `plainError`) is in the image's GOROOT and can be ported for the *message formatting* (G2 RISK); the emission sites, the nil channel object, hashing in the prelude and the interface name in assertions have no template.

## Gates G1–G15

| # | Verdict | Evidence |
|---|---|---|
| G1 template in repo | PASS | no neighbouring feature with these semantics; `types.js:156` conversion text is a one-line hint only |
| G2 port from reference | RISK | message table and formatting portable from GOROOT `runtime/error.go` (~100 lines). Everything else (where to check, which value/length/capacity reaches the helper, signed vs unsigned, nil channel, keyFor) is GopherJS-specific |
| G3 fork PR/branch | PASS | dup check 7 |
| G4 all_used > 0 | RISK | 4/50 hidden submissions (mine 0/12); the gorepo known-fail list is an obvious source of ideas, a hidden submission may target some of these |
| G5 obvious gap | RISK | known fails listed in `tests/gorepo/run.go`; the Go test suite (`test/recover2.go`, `fixedbugs/issue30116*.go`) exists as reference expectations |
| G6 ≥ 3 layers | PASS | compiler emission, prelude JS (4 files), runtime natives, generic instances; each needed (e.g. without emission changes the helper never gets index/length; without runtime types the prefix is wrong) |
| G7 behaviour scope | PASS | one invariant (panic at the operation, `runtime.Error`, same `Error()` as gc, same output after recover) + closed list of contexts; 15 clauses, 275 words |
| G8 famous repo | RISK (low) | 13.2K stars but only 4/50 used |
| G9 dependency does the heavy part | PASS | node/JS has no Go error semantics; GOROOT runtime is not compiled by GopherJS (natives replace it) |
| G10 first attempt fails at run time | PASS (to be measured) | Plausible first version: change `rangeCheck` to call a new `$throwIndexError(i, len)`, make `$subslice` print `[low:high]`, add a string bounds check, add `y < 0` checks to shifts, add nil check to `$close`, add keyFor for slices. Runtime-only failures vs `go run`: (a) negative index prints `[-1] with length 3` but gc omits the length; 64-bit indices arrive as `$Int64` objects or flattened numbers → wrong value or `[object Object]`; (b) `$subslice` has no idea whether the operand was an array (length) or slice (capacity), and which bound gc reports first (max, then high, then low) — wrong form in 3-index and `[l:]` cases; strings say "length"; (c) prefix: nil-map assignment and channel errors must *not* have `runtime error: `, but they go through the same helper — only visible when comparing output; (d) `close(nil)` fix leaves `$chanNil.$closed` behaviour/select paths, receive-on-closed state; (e) type assertion: compiler must pass the static interface type; its `string` for `any`/named/generic instance interfaces differs (`interface {}`, `main.I`, `main.I[int]`); missingMethod form; (f) unhashable: struct/array keys containing interface fields, map literals (`$makeMap`), `delete`, lookup all hash; inner type in the message; (g) shifts: `x <<= n`, 64-bit count types, unsigned counts must not panic; (h) generics: index/shift/assert inside generic instances and nil-interface method through type parameter; (i) stale build cache: `build/build.go:1194` invalidates by gopherjs binary mtime, so forgetting `go install` shows old behaviour. Each only appears when the program is built with gopherjs, run with node and compared with `go run` |
| G11 one-way vs coordination | PASS | compiler emission must pass the right operands to new runtime helpers; prelude must call runtime-defined Go error types; channel/map state must stay consistent after recover |
| G12 prechecks prediction | n/a | not pushed (pilot) |
| G13 ≥ 6 contexts, no common hook | PASS | (1) string index → `expressions.go` IndexExpr `*types.Basic`; (2) array/slice index read/write/address → `utils.go` rangeCheck + `statements.go:761,767` + `expressions.go:284,287`; (3) slicing → `prelude.js` `$subslice`/`$substring` + `expressions.go` SliceExpr; (4) slice→array conversions → `prelude.js:306`, `types.js:156`; (5) shifts → `expressions.go:428-445` and `numeric.js` 64-bit; (6) channels → `goroutines.js` `$close/$send/$select`, `types.js` `$chanNil`; (7) maps → `statements.go:710`, `types.js` keyFor family, `$makeMap`; (8) type assertions → `expressions.go:825`, `types.js:$assertType`, `runtime.go` TypeAssertionError; (9) nil interface method value / type-param calls → `prelude.js:$methodVal`, generic call emission. `$throwRuntimeError` is shared, but it only carries a string: index/length/bound/type/prefix information must be produced at each site, and 4 contexts (string index, shift, close nil, unhashable) have no `$throwRuntimeError` call to grep for |
| G14 expensive loop | PASS (estimate) | each fix: `go install .` of gopherjs (~20–40 s), then `gopherjs run prog.go` recompiles the stdlib dependencies (runtime, fmt, …) to JS because the build cache is invalidated by the gopherjs binary mtime (`build/build.go:1159-1196`) (~30–90 s), node run, plus `go run` for the oracle; running `gopherjs test ./tests` takes minutes. ≈ 1–2 min per loop, not measured. Same repo as `gopherjs-pointer-conversions` (platform long-horizon 1.26M–1.33M) |
| G15 external oracle | PASS | gc (`go run`, Go 1.21.13 in the image). Description gives one example without the expected text, no error strings; the exact texts come only from running gc (or reading GOROOT `runtime/error.go`, see G2) |

## Behaviours the tests should cover (one per line, each compared with gc output)

- `s[i]` read on string, out of range positive and negative, `int64`/`uint64`/`uint8` index types
- index read/write/`&a[i]` on array, `*[N]T`, slice; constant-array + variable index; compound `a[i] += 1`
- slicing: `s[l:]`, `s[:h]`, `s[l:h]`, `s[l:h:m]`, low > high, high > cap, max > cap, negative bounds, on array (length), slice (capacity), string (length), `*[N]T`
- `(*[4]int)(s)`, `[4]int(s)` with short slices (same text both ways)
- `x << n`, `x >> n`, `x <<= n` with `n := -1` for int32, int, uint, int64, uint64 values and int8/int64 counts; unsigned counts ≥ 32/64 do not panic
- `m[k] = v`, `m[k]++` on nil map (text without prefix); delete and lookup on nil map do not panic
- `map[any]int` with `[]int`, `map[int]int`, `func()` keys: assign, lookup, delete, literal; struct key with `any` field holding a slice; array of `any`
- `close(nilChan)` then later `select { case nilChan <- 1: default: }` and other nil-channel use; `close` twice; send on closed (plain and in `select`) — texts without prefix
- type assertions: `any` → int, `error` → `*T`, nil interface, missing method, named generic interface
- `f := e.Error` with nil `e`; generic `func F[T interface{ M() }](t T) { t.M() }` with `F[I](nil)`
- every case also inside a generic function instance
- all values recovered satisfy `runtime.Error`; program output after recovery identical to `go run`
- regression: existing `tests/` (gopherjs test), gorepo known-fail list updated

## Requirement clauses (15)

1 panic at the failing operation (example `s[i]`); 2 recovered value satisfies `runtime.Error`; 3 `Error()` identical to `go run`; 4 index read/write/address on string, array, pointer to array, slice, incl. negative and 64-bit indices; 5 slicing strings/arrays/slices incl. three-index; 6 slice → array / pointer to array; 7 negative shift count, 32- and 64-bit; 8 write to nil map; 9 unhashable value as key of interface-keyed map; 10 close of nil or closed channel; 11 send on closed channel incl. `select`; 12 failed type assertion; 13 method call / method value on nil interface; 14 all of the above inside generic functions; 15 output after `recover()` identical to `go run`.

## Risks

- Run length unknown (prediction wrong 12/12); trial rollout decides (< 250K → Mode A). Danger: agent ports gc's `runtime/error.go` formatting in one go, then fixes sites found by grepping `$throwRuntimeError`; the four contexts without that call are the ones that need running.
- Scope Gate: 4/50 hidden submissions on gopherjs; earlier gopherjs evaluation-order task was flagged "derivative 0.81". This task touches different behaviour, but `statements.go`/`utils.go` overlap.
- Breadth: 9 contexts; a reviewer may call it "too many requirements" (15 clauses, at the limit). If descriptionQuality fails, drop type assertions and nil-interface method values first (smallest P1 loss).
- Fairness: gc texts are exact; tests must only use cases where gc's output is deterministic (no addresses). Negative/large index formatting and plainError prefix are part of "identical to go run", so they are fair but strict.
- `lowLevelRuntimeDifference` category for negative shift may be read as "maintainers consider it hard", not as rejection.
- Base behaviour not executed in this stage (host blocks go test binaries); every "no panic" claim above is read from code and must be confirmed in the image before writing tests.
