# Test Quality review: llgo-c-union, tq9 version (equal_runtime_b81c2e_test.go added)

## Scope
- **Read:** description.md; the whole new `test/cunion_4f7a/equal_runtime_b81c2e_test.go`; `equal_b81c2e_test.go`, `types_b81c2e.go`, `helpers_b81c2e.go`, `reflect_b81c2e_test.go`, the equality lines of iface/generic/literal/local tests; the two clutter fixes (`cabi/cabi_b81c2e_test.go:293-343`, `layout_b81c2e_test.go:102-143`); the start of test.sh. To design mutants I also read the parts of the solution that deal with equality and hashing: `ssa/abi/type.go` IsRegularMemory, `ssa/abitype.go` (equal, hasher, scalar-struct algorithm), `ssa/expr.go` StructBinOp/ArrayBinOp, and `runtime/internal/runtime/alg.go` (typehash, efaceeq, structequal, typeHasCheapMismatch).
- **Ran:** everything in container `cunion-dev`, on copies of /src that I deleted afterwards. /src and /tmp/bin were not touched.
  - **M2:** remove the solution's `typeHasCheapMismatch` hunk in `alg.go`. The runtime structequal pre-pass then compares union members one by one, which is the platform's last finding. **KILLED, and only by the new test**: every case of TestStructsHoldingUnionsCompareUnionsAsBytes fails, and nothing else fails. Files: `m2.diff`, `m2-output.txt`.
  - **M1:** treat any struct that holds a union, at any depth, as regular memory, so its runtime equality and hash use its raw bytes. KILLED, but only by accident: the padding bytes of Item break TestUnionMapKeys and deepKey. Files: `m1.diff`, `m1-output.txt`.
  - **M1b:** like M1, but a padded struct stays field-wise. KILLED, again by accident (deepKey's map lookup). Files: `m1b.diff`, `m1b-output.txt`.
  - **M1c:** a struct with no padding whose direct field is a union or an array of unions is compared and hashed at run time as raw bytes, including its string, float, interface and complex fields. Compiled `==` stays field-wise. **SURVIVES**: `./test/cunion_4f7a`, `./cabi` and `./reflcall` all pass. A probe test (`probe_m1c_test.go`) passes on the reference solution and fails on M1c. Files: `m1c.diff`, `m1c-output.txt`, `probe-output.txt`.
  - **Reference:** 3 runs of the equality tests on the reference solution, all pass, so the new test is not flaky.
- **Not checked:** the full test.sh (base/new) run; the platform's build; cabi/reflcall tests apart from running them on M1c; hash quality; generic instantiation internals; wasm.
- **Time:** about 75 minutes, mostly mutant builds.

## Findings

### BLOCKING-candidate 1: no test checks that the non-union fields of a struct holding a union keep Go equality at run time (mutant M1c, run, survives)
- **Where:** `equal_runtime_b81c2e_test.go:101-120`. In every case, `diff` differs from `k` only inside the union. The outer string, float, interface and complex fields always hold identical bits (`"k"` literals, `1.5`, `"x"`, `2i`, `0.5`). So an implementation that applies the union rule to the whole containing struct passes every test.
- **Mutant M1c** (`m1c.diff`): in `ssa/abi/type.go` IsRegularMemory, a field of a struct that directly holds a union counts as regular memory even when it is a float, string, interface or complex. The equality-function choice in `ssa/abitype.go` uses memequal for those structs. Result: maps, `any ==`, `map[any]` and runtime arrayequal compare `floatKey`/`strKey`/`ifaceKey`/`complexKey`/`arrayKey` as raw bytes. Compiled `==` stays correct, because CanInlineStructEqual keeps it field-wise. That is the same "second context" pattern as the earlier rounds.
- **Why it is wrong under the prompt:** the prompt makes only *union* values compare by memory contents. The other fields follow Go: `NaN != NaN`, `+0 == -0`, and strings and interfaces compare by value. Probe results on M1c (reference passes all of these):
  - `any(floatKey{NaN, u}) == any(floatKey{NaN, u})` is true (want false).
  - Storing that key twice in a map gives len 1 (want 2).
  - `any(floatKey{+0, u}) != any(floatKey{-0, u})`, and the map lookup misses (want equal and found).
  - My strKey probe did not show the bug, because `strings.Repeat("k", 1)` returns its argument, so both strings share the same backing array. With a real heap-built string the bytes compare would differ.
- **Class (whole row and column):**
  - Contexts: map[K], `any ==`, `map[any]`, `[1]K` in `map[any]`, non-empty-interface `==`.
  - Outer field kinds: float32/float64 (NaN and ±0), complex (NaN and ±0 parts), string (same contents, different backing), interface (equal values in different boxes, e.g. `any(+0.0)` vs `any(-0.0)`, or two heap strings).
  - Today none of these cells is exercised: the union side is covered, the outer-field side is not.
- **Suggested test change:** add a second helper, or extend checkKeyEquality's call sites, with cases where the outer field is what decides:
  - `floatKey{NaN, u}`: not equal to itself through `any`; storing it twice in a map makes 2 entries.
  - `floatKey{+0, u}` with `same = floatKey{-0, u}`.
  - `strKey{"k", u}` with `same = strKey{string([]byte{'k'}) /* heap */, u}`.
  - `ifaceKey{any(OpaqueF64(0)), u}` with `same = ifaceKey{any(-0.0), u}`.
  - `complexKey{u, complex(-0, 0)}` with `same = complexKey{u, 0}`.
  - The same for `[2]floatKey` in `map[any]`.
  - A ready-to-adapt version is `probe_m1c_test.go`.
- **Severity note:** I rate this below the previous round's finding. The prompt never states the converse in words, and M1c requires deliberately widening the regular-memory shortcut. But it is a concrete wrong implementation of Go semantics that passes every test, and it is exactly the kind of "union rule leaks or doesn't leak" cell the platform has flagged one cell at a time. Closing it costs about 10 lines.

### No other blocking gap found in the class the new test targets
These cells are each covered by at least one failing case under a plausible mutant:
- Runtime structequal: the cheap-mismatch pre-pass (M2, killed) and the full pass.
- typehash's field walk: a NaN union member would hash randomly, and the NaN map cases catch that.
- Compiled `==` on a non-regular outer struct: StructBinOp delegates the union field to the union path, which TestEqualityComparesBytes covers.
- Compiled `[N]K ==`: for non-regular elements ArrayBinOp calls the runtime arrayequal, the same path as `[1]K` in `map[any]`.
- The scalar-struct algorithm cannot apply, because it refuses struct-typed fields.
- efaceeq/ifaceeq share `t.Equal`.

### Fairness of the new test: OK
- Every expectation follows from "union equal iff bytes equal" plus Go field-wise equality.
- `s2.D = s1.D` moves 8 bytes through a float64 load and store, which preserves bits. The float64 is a normal number, not a NaN.
- `s3.F[0] = s1.F[0]` copies a float32 NaN; SSE moves keep its bits.
- Padding: deepKey and Item have padding, but only field-wise comparison reaches it, which ignores it.
- Stable on the reference solution in 3 runs.

### NON-BLOCKING (test code quality)
1. `equal_runtime_b81c2e_test.go:44,83-87`: the doc comment says "in a type switch", but the code is an expression `switch` on an interface value. It runs exactly the same interface `==` as line 51, so it is duplicate work under a wrong label. Either drop it or make it a real compiled switch on K (`switch same { case k: }`), which at least is a different statement form.
2. `:44` "and in an array": `[1]K` is only used as a `map[any]` key. No array is compared directly. Reword it, or add `[2]K{k, k} == [2]K{same, same}`.
3. `:103` "strKey zeros": `k` and `same` are the same expression (`strKey{"k", zero}`), so the k==same half adds nothing. Only `diff` (-0) carries information.
4. `:99,108,110`: OpaqueF64/OpaqueF32 is used inconsistently. `zero` and `s1.F[1]` go through Opaque, while `negZero` (`math.Copysign`) and `s3.F[1] = 2` are constants. Either make all of them opaque or none, and state why in the comment.
5. Under llgo every failure is reported at `equal_runtime_b81c2e_test.go:91` (the `defer FailOnPanic` line), not at the call site (seen in m2-output.txt). `t.Helper()` does not resolve to the caller here, so the `name` label is the only locator. Fine as it stands; just keep the labels unique, which they are.
6. Each case varies only the union between `k` and `diff` (see Blocking-candidate 1). That is good for isolating the union rule, but a short comment should say that the outer fields are deliberately identical, or the suite should add the converse cases.

## Verdict
- **New test (TestStructsHoldingUnionsCompareUnionsAsBytes):** correct, fair and stable. It closes the platform's last finding: mutant M2 (union members compared one by one inside runtime struct equality) is killed, only by this test, in every case. For its own column (union bytes inside non-regular structs, across ==, any, map, map[any], [1]K) I found no surviving mutant.
- **Remaining gap in the same row:** the converse is untested. Non-union fields of such structs keep Go semantics at run time, and mutant M1c (run) survives every test. I recommend adding the outer-field cases above before resubmitting, since the platform has blocked one such cell per round.
- **Clutter fixes:** both are good.
  - `cabi_b81c2e_test.go:298-310` and `layout_b81c2e_test.go:112-130` now have explicit `want` columns, and labels no longer drive the expectations.
  - Tiny nit: `cabi_b81c2e_test.go:339-340` checks `r.Y != -1`, but the error message does not print Y.
  - Tiny nit: `layout_b81c2e_test.go:140` derives its expected value from `unsafe.Sizeof(arr[0])` itself. That is acceptable only because Odd's size is checked against clang elsewhere.
