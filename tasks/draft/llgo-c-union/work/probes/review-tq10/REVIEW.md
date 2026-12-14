# Test Quality review: llgo-c-union, tq10 (description now promises reflect.Call with unions)

## Scope
- **Read:**
  - `description.md`, all 3 paragraphs.
  - The whole of `test/cunion_4f7a/reflcall/reflcall_b81c2e_test.go`, plus `types_b81c2e.go`, `cabi/decls_b81c2e.go` and the typedef list in `_wrap/ref.c` (from `work/sol`).
  - From the reference solution, to design mutants:
    - `runtime/internal/lib/reflect/call_bridge_ffi.go`: toFFIType, toFFITypeIn, toFFIStructType, toFFIUnionType, appendUnionLeaves, toFFISig, toFFIRetType, callProvider.
    - `ffi_abi_go.go` and `ffi_abi_llgo.go`.
    - `runtime/abi/union.go` (UnionFloatUnits).
    - `value.go` toFFIArg and valueFromCallResult; `makefunc_ffi.go`.
    - The IsUnion hunks in `ssa/abi`.
  - The previous review: `work/probes/review-tq9/REVIEW.md`.
- **NOT done:** I built and ran nothing, as instructed. Every mutant below was reasoned from the code and **not run**. I did not re-check the non-reflect test files beyond grepping for array-of-union and type coverage. I did not re-verify M1c.
- **Time:** about 35 minutes.

## Coverage map of reflect.Value.Call (reflcall tests)

| Union property | As argument | As result |
|---|---|---|
| 1-aligned, odd size (Tiny 3 B) | tinySum | tinyMake |
| 2-aligned, size 6 (Odd, Mixed) | oddSum, mixedSum | oddMake (not Mixed) |
| 4-aligned, INTEGER (IntF, BoolF, Flag, Nested) | yes | IntF only in a multi-result, BoolF, Flag (not Nested) |
| 4-aligned, mixed eightbytes (Twelve, 12 B) | twelveSum | only inside KTwelve |
| 4-aligned union at offset 4 crossing an eightbyte (KTwelve) | kTwelveSum | kTwelveMake |
| **4-aligned union whose eightbyte is all float32** | **none** | **none** |
| 8-aligned float-only (SSE8, Vec, Vec16, InnerU) | yes | yes |
| 8-aligned mixed (SseInt, FloatBits, PtrD, Emb, Value in Item) | SseInt, PtrD, Item | SseInt, FloatBits, Emb, Item |
| Over 16 B (Wide, Big) | Wide | Big |
| Union as a struct field at offset 8 (SSEBox, Item) or 4 (MixBox, KTwelve) | yes | Item, KTwelve |
| **Two or more union values as direct args** | **none** (boxSum passes two structs) | n/a |
| Union in an array that is passed by value | none (no cabi test either) | none |

Fairness: I checked every expected value in the file by hand (lines 57-104, 143-179, 245-314, 343-358).
- Each one follows from Go arithmetic, the zero value plus overlapping writes, or a C reference (`RefValueIFromD`).
- A direct call of the same function would give the same result. No expectation depends on anything reflection-specific.
- Bytes not written in the callee, such as Odd.C[2..4], Flag.N bits 8-31 and FloatBits.Bits bits 32-63, are guaranteed zero by `var x T` inside the callee. So they are fair.

## Findings

### BLOCKING-candidate 1: no 4-aligned union whose eightbyte is made only of float32s, in any context (layout, cabi or reflect)
- **Where:** `types_b81c2e.go` and `_wrap/ref.c:9-35`.
  - Every 4-aligned union has an integer member in its first eightbyte: IntF, BoolF, Flag, Nested, Twelve (I overlaps F[0]), and the IntF inside Emb/QU/rq.
  - The only float32-only unit is Twelve's tail F[2], which is a single 4-byte unit.
  - Every float-only union (SSE8, Vec, Vec16, InnerU) is 8-aligned.
  - So `union { float f[2]; float g; }` and `union { Pt v; float f; }` (two float32 units in one SSE eightbyte, alignment 4) are never exercised.
- **Mutant R-FF (reflect, not run):** in `call_bridge_ffi.go` toFFIUnionType, describe an SSE eightbyte of a 4-aligned union as one `ffi.TypeFloat64`. INTEGER eightbytes stay as `uint32` units, and a lone 4-byte SSE tail stays `TypeFloat32`. This is what an implementation that classifies per eightbyte rather than per unit naturally writes.
  - It survives all 31 tests. Twelve still gets {u32, u32, float}, and every float-only union in the tests is 8-aligned, so double is right for them.
  - It is wrong for `struct { K int32; U FF }` called through reflect. libffi aligns U to 8, so it describes a 16-byte struct and reads U from the wrong bytes. `struct { U FF; K int32 }` gets size 16 instead of 12.
- **Compiler counterpart (not run):** a union of this kind is stored as `double`, so its LLVM alignment becomes 8. The layout tests would not see this either, because the type does not exist in them.
- **Why it blocks under the prompt:** the prompt states outright that size, alignment, offset and C calls must match clang, and that reflect calls must give the same value. It is the same "alignment × float-class" cell the platform has blocked before. It is also the cell the real run with the offset bug was close to: only KTwelve guards 4-aligned unions at offset 4.
- **Suggested test change:**
  - Add `//llgo:union type FF struct { F [2]float32; G float32 }`, or `{ V Pt; F float32 }`, which also covers a struct member. Add the matching C typedef and `struct { int32_t k; FF u; }`.
  - **layout:** sizeof 8, alignof 4, and offset 4 in `{int32; FF}`.
  - **cabi:** `abi_ff_sum(FF)` and `abi_ff_make(float, float)`, plus the struct `{int32; FF}` both ways.
  - **reflcall:** the same Go functions through `call`, as arg and as result, for FF and for `struct{K int32; U FF}`.
  - A cheap reflect-only alternative: make `rq`/`rp` in TestReflectCallWithEmbeddedQualifiedMembers float-class, e.g. `type rf struct { cu.Pt; F float32 }`, and add a `struct{K int32; U rf}` call.

### BLOCKING-candidate 2 (weaker): no reflect call passes two or more union values directly, and no union argument is pushed to the stack
- **Where:** `reflcall_b81c2e_test.go:23,32,129,230`. Every function takes at most one union value. boxSum (`:40`) passes two *structs* that hold unions.
- **Mutant (not run):** an implementation that repacks union arguments in toFFIArg (`value.go:2682`) into one reusable scratch buffer, so the second union argument overwrites the first. Repacking is a natural step if an implementation's libffi description of a union differs in shape from its Go storage. It survives every test because only one union is ever repacked per call.
- **Stack spill:** a union argument that runs out of registers is covered only for direct C calls (`abiManySSE8` and `abiManyIntF` in cabi). It is never covered through reflect.
- **Suggested test change:**
  - Add `func multi(a cu.SSE8, b cu.IntF, c cu.Twelve, d cu.SSE8) float64` with distinct values per argument.
  - Add a reflect version of the 9-SSE8 and 8-IntF functions: the same Go body, called through `call`.
  - The prompt names "several" nothing explicitly, so this is weaker than candidate 1. But it is about 15 lines and matches what the task's own direct-call tests already do.

### NON-BLOCKING (coverage, low risk, because toFFIType is shared by args, results and fields in the reference)
1. **Result-side holes:** Twelve is never a direct result (only inside KTwelve). Mixed, Nested, Outer, Wide and PtrD are never results. Big is never an argument. The only multi-result union is IntF in intFPlus, and it is INTEGER-class.
   - A float-class union in a multi-result struct goes through toFFIRetType's StructOf path (`call_bridge_ffi.go:223-228`). An example is `func(...) (cu.SSE8, int32)`.
   - Adding `twelveMake` and `(cu.SSE8, int32)` would close the result column.
2. **Other reflection contexts are not tested:**
   - methods called through `Value.Method(i).Call` with a union receiver or union arguments;
   - closures with an env;
   - `reflect.MakeFunc` with union parameters or results (`makefunc_ffi.go:18` and storeMakeFuncFFIResult).
   - The prompt says "called through reflection", which covers methods. MakeFunc is arguably out of scope. The risk is low while the union rule lives in toFFIStructType, but an implementation that adds union handling only inside callProvider's argument loop would fail methods and MakeFunc.
3. **Arrays of unions inside a by-value aggregate** are never passed, in cabi or reflect. Examples are `struct { IntF a[2]; }` and `struct { SSE8 u[2]; }`. In the reference they go through toFFITypeIn's Array case and then toFFIStructType, so they are low risk.

### NON-BLOCKING (test code quality)
1. **`:317-361` TestReflectCallWithEmbeddedQualifiedMembers does not test what its name and placement claim.**
   - Both unions are INTEGER-class. Even an unchanged bridge (sequential fields: `{float, u32, double}` for rq, `{ptr, ptr}` for rp) puts the live eightbyte in RAX/RDI.
   - That matches the 9/9 pass rate, including the 8 runs that never touched `call_bridge_ffi.go`.
   - It really tests cross-package embedded-field promotion. The `sizeof rq` check at `:343` is a layout check.
   - Either move it next to the layout/access tests, or make the union float-class as suggested in candidate 1, so the reflect call matters.
2. **Error messages are incomplete or inconsistent.**
   - `:81` checks `g.L` but prints only `g.D`.
   - `:93` checks `it.V.I` but does not print it.
   - `:59-69` lack the input description that the other two tests include (`scaleSSE8 through reflect` versus `sseIntSum(SseInt{S: DI{0.5, -3}}) through reflect`).
   - `:69` prints `u.I` with `%#x` but never states the expected value.
3. **Each test function chains 8-15 calls.** A misclassified union is most likely to crash or corrupt the callee, which ends the rest of the function. The real runs saw this: whole tests failed rather than single cases.
   - `t.Run` subtests per function, with FailOnPanic inside each, would report every broken cell separately and make platform reports precise.
   - A segfault still kills the process either way.
4. **`:3-4` package comment:** "checks reflect.Value.Call with unions" is fine. A one-line note that expectations equal the direct-call result, never ABI internals, would help a fairness reviewer.

### Still open from the previous round (not reflect, not re-verified)
- Mutant M1c (`review-tq9/REVIEW.md`, BLOCKING-candidate 1) is unaffected by this change: non-union fields of a struct holding a union are compared as raw bytes at run time.

## Verdict
- **Fairness:** the description change creates no new fairness gap. Every reflcall expectation is exactly what a direct call of the same Go function gives, derived from arithmetic, zero-init plus overlapping writes, or a clang reference. No expectation relies on reflection-specific behaviour.
- **Sufficiency:** reflect.Call with unions is now an explicit promise, so its coverage is judged against it. Most cells are covered and have teeth: 8 of 9 runs that did not touch the bridge failed the 3 main reflcall tests, and KTwelve caught the run with the offset bug. The covered cells:
  - alignments 1, 2, 4 and 8;
  - odd sizes 3 and 6;
  - both over-16-byte paths;
  - float-only and mixed 8-aligned unions;
  - nested and embedded unions;
  - a 4-aligned union at offset 4;
  - bool and pointer integer parts.
- **Remaining gaps (not run):**
  1. **(most likely to be blocked)** the class "4-aligned union whose eightbyte is all float32", missing in layout, cabi and reflect alike. Mutant R-FF survives.
  2. More than one union value per reflect call, and union arguments spilled to the stack through reflect.
- Adding FF (plus `struct{int32; FF}`) across the three contexts and one multi-union reflect function closes both. That is about 40 test lines plus 4 C functions.
