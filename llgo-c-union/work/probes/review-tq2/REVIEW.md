# Test Quality review: llgo-c-union, hidden tests (round tq2)

This review comes from reading only. I did not run anything and did not open `solution.patch` or any non-test change.
Inputs: `description.md`, `test.patch`, the tests as applied under `work/sol/test/cunion_4f7a` and `work/sol/test.sh`, and the repo at 03fc93dd (`llgo/`), which I read to judge which wrong implementations are realistic.

Line references are per file. Unless noted, paths are relative to `test/cunion_4f7a/`.

## 1. Member kind x context table

Legend: `Y` = covered (where), `-` = not covered, `n/a` = does not apply.
"Pkg lit" means a package-level composite literal, i.e. llgo's static folding in `cl/static_init.go`. Where a pkg literal takes the runtime-init path instead, the cell says so.

| Member kind \ context | Layout vs clang (size/align/offset) | Offsetof = 0 | Inside struct / array | Write one, read other (clang oracle) | Pkg lit (static init) | Local lit | Through pointer | `==` | Map key | Interface / generic | C by value (linkname) | Reflect | GC liveness |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| int8 / uint8 | Y Mixed, Odd, Rec (layout:41-56) | Y Mixed.B | Y Rec, [4]Mixed, [3]Odd | Y Mixed (access:53-58), Odd (60-64), Nested S.A (89-91) | Y pkgRec M.B, pkgNested S.A (literal:17,22) | Y Nested{In} read S.A (literal:122-128) | Y recs[] (access:149-154) | partial: only via Nested/Q bytes | - | - | - (Mixed/Odd never passed) | - | n/a |
| int16 / uint16 | Y Odd, Mixed, Nested | Y Mixed.H, Nested.Q | Y [3]Odd, box[Odd] (generic:48) | Y Odd.S, Mixed.H, Nested.Q→S.B (access:97-100) | Y pkgNested Q[2], pkgRec H | Y Nested Q (literal:126) | Y recs[1].M.H | Y Nested In vs Q (equal:42-50) | - | Y box[Odd] size | - | Y Nested Q[1] (reflect:68-71) | n/a |
| int32 | Y Value, IntF, Twelve | Y | Y Item, Pair, MixBox | Y Value, Nested In.I, Emb | Y pkgItem, pkgTable, pkgTwelves | Y Twelve{I}, Item, [4]Value, Emb | Y setValueI, Pair | Y Value a/b/c | Y Value, Twelve (equal:53-99) | Y | Y IntF, Value, Twelve, Outer | Y | n/a |
| int64 / uint64 / uintptr | Y Wide, Big, FloatBits | Y Wide.I | Y | Y FloatBits.Bits, Wide.I | Y pkgWide[1] I=-1 | - | - | indirect | - | Y Big type switch | Y Wide, Big (memory class) | Y Wide.Field(1) | Y GCRef.N/A |
| float32 | Y FloatBits, IntF, Twelve, SSE8 | Y | Y Pair, SSEBox, MixBox | Y FloatBits.F, Wide.F, Outer T.F[2], Emb.F | Y pkgFloat, pkgTwelves[1].F[2] (offset 8), pkgWide[0].F | Y Twelve via literal reads | Y Pair T.F, `x.F[0] *= 2` | Y SSE8 with NaN in F (equal:28-32) | Y Twelve keys via F (equal:86-99) | Y SSE8 in any | Y SSE8, IntF, Twelve, SSEBox, MixBox | Y reflcall | n/a |
| float64 | Y | Y | Y Item | Y Value.D both ways | Y pkgValue, pkgTable, pkgOuter V[1].D | Y | Y | Y NaN, ±0 (equal:16-24) | Y NaN key (equal:71-76) | Y | Y Value, SSE8, Wide, Big, Item, SSEBox, Outer, 9 SSE8 args | Y SetFloat | n/a |
| bool | Y Flag | Y Flag.B | - | Y B=true→N (access:75-79) | Y pkgFlag (literal:21,67) | - | - | - | - | - | - | - | n/a |
| pointer | Y Value | Y Value.P | Y Item (layout) | Y P→D (pkgPtr), P→A/N (gc:100) | **runtime-init path only**: pkgPtr uses `&pkgByte`, which is not a static-foldable leaf | - | Y pv.P (cabi:12-16) | indirect | - | - | Y abi_value_ptr (cabi:29-33) | Y Field(2).Set | Y GCRef.P (2nd member) in heap struct, map value, slice elem |
| array (scalar elem) | Y Mixed, Odd, Wide, SSE8, Big, Twelve | Y | Y [3]Value, [2]Twelve | Y | Y | Y | Y | Y | Y | Y | Y | Y Index() | n/a |
| struct member (padding, field at nonzero offset) | Y Nested (+ Nested.S.B = 4, layout:99) | Y | - (Nested not inside a struct) | Y In→S.A, Q→S.B | Y pkgNested S.B at offset 4 | - | - | partial: no pair differing only in bytes 1-3 | - | - | - | - | n/a |
| nested union / array of union | Y Nested, Outer, OuterBox | Y Outer.T/V | Y OuterBox | Y Outer V[1].D→T.F[2], Nested In | Y pkgOuter V[1] | Y Nested{In} | - | Y Nested | - | - | Y abi_outer_sum | Y Outer offsets | - (pointer in Outer.V[i].P) |
| embedded member | Y Emb (layout:52) | Y Emb.IntF/D/I (layout:102) | - | Y Emb D→I, F→D (access:175-187) | - | Y Emb{IntF:..} (access:189-192) | - | - | - | - | - | - | n/a |
| several names in one field list (`A, B int32`) | - | - | - | - | - | - | - | - | - | - | - | - | - |
| blank `_` member | - | - | - | - | - | - | - | - | - | - | - | - | - |
| union declared in a function / generic function | Y Sizeof/Offsetof (local:24-36) | Y | - | Y F→I/B | n/a | Y pun{W} | - | Y p == q | Y map[local]bool | Y generic instances | - | - | - |
| plain struct with the same field list as a union (negative) | - | - | - | - | - | - | - | - | - | - | - | - | - |
| name shadowing (local `type Value`, no directive) | Y local:48-55 | | | | | | | | | | | | |

The table yields the uncovered cells that matter (judged in section 2):
- **Pkg lit x pointer, on the static-folding path.** This is a real gap (F1).
- **The directive is keyed to the declaration, not to an identical struct type.** This is a real gap (F2).
- The remaining empty cells are judged non-blocking in section 3.

## 2. Findings

### F1. BLOCKING (candidate). Uncovered requirement: a package-level literal whose pointer member goes through llgo's static folding

- **Gap.** The only package-level literal with a pointer member is `pkgPtr = Value{P: &pkgByte}` (literal_b81c2e_test.go:16, checked at 49-51).
- **Why that case doesn't reach the folder.** In this repo the store value `&pkgByte` is an `*ssa.Global`. `collectStaticInitLeaf` (llgo/cl/static_init.go:516-555) only folds `*ssa.Const`, functions, slices and `&T{...}` allocs (`staticPointerInitOfVisited` requires an `*ssa.Alloc`, static_init.go:557-563). So `pkgPtr` is initialised at run time. It never exercises the static-initialiser code that a union solution must change: `buildStaticInitExprNamed` builds a `ConstStruct` per field, static_init.go:1176-1192.
- **Realistic solution that gets through.** The solution folds union literals into a byte image of the union (the natural fix for the per-field `ConstStruct`). It encodes `Const` leaves and does not handle (or zero-fills) `node.pointer` leaves, or it handles a pointer only when it sits at offset 0 of the union.
  - Then `var r = GCRef{P: &gcPayload{id: 7}}` gets a nil `P` (or loses the pointer's relocation), and a pointer inside a nested member lands at the wrong place.
  - Every current test passes: `pkgPtr` takes the runtime path, and no other package-level literal carries a pointer.
- **Why it matters.** This cell belongs to the same cross-product as the two folding gaps the platform flagged last round (bool folded as 0, fields folded to offset 0). It is the remaining leaf kind of the static folder that union literals can reach.
- **Suggested change.** Add package-level literals that take the folded pointer path, for example:
  - `var pkgRef = GCRef{P: &gcPayload{id: 7}}` (pointer member that is not the first member).
  - `var pkgHolder = gcHolder{tag: 1, ref: GCRef{P: &gcPayload{id: 8}}}` (union at offset 8 of a struct).
  - Optionally, a union whose struct member holds a pointer at nonzero offset.
  
  For each, assert that `P` is non-nil, that `P.id` is right, and that `A == uintptr(unsafe.Pointer(P))`. First confirm that the reference solution passes it.
- **Confidence: medium** that the platform would raise it. High that the gap is real.

### F2. BLOCKING (candidate). Uncovered requirement: the directive applies to the declaration, not to every struct type identical to it

- **Gap.** No test declares a plain struct, without the directive, whose field list is identical to a union's (same names, types and order), such as `type pairIntF struct { F float32; I int32 }` or an anonymous `struct{ F float32; I int32 }`.
- **What the existing negative test does and doesn't catch.** The local `type Value struct { I int32; D float64 }` (local_b81c2e_test.go:48-55) only catches name-based keying. Its fields differ from `cunion.Value` (no `P`), so it is not `types.Identical` to the union's underlying struct.
- **Realistic solution that gets through.** This repo keys its type caches by structural identity: `typs typeutil.Map // rawType -> Type` and `structLayouts typeutil.Map` (llgo/ssa/package.go:124,146). Two variants slip through:
  - A solution that records union-ness, or the union layout, on the underlying `*types.Struct` in one of these caches, or looks it up with `types.Identical`. Every structurally identical plain struct (named or anonymous) then becomes a union of size 8 with all offsets 0.
  - A solution that marks only the named type but lets the cached LLVM body of the identical underlying struct be shared. Then whichever type is lowered first wins.
  
  All current tests pass under either variant, because no test has an identical twin.
- **Why it matters.** The prompt says the directive is added to *the* type declaration ("Add the directive `//llgo:union` to the structure type declaration"). A struct without it must keep Go layout; that is the base contract.
- **Suggested change.**
  - Add `type plainIntF struct { F float32; I int32 }` (no directive) next to `IntF`. Assert `Sizeof == 8`, `Offsetof(I) == 4`, and that writing `F` leaves `I` unchanged.
  - Do the same for an anonymous `struct{ F float32; I int32 }` value used in the same function as an `IntF`.
  - Optionally, put the twin in a different package (e.g. `cabi`) so that lowering order differs.
  - Verify the reference passes before adding it.
- **Confidence: medium.**

### F3. NOT BLOCKING. Unfair-assertion risk: unions declared inside functions and generic functions are required, but the prompt doesn't say so

- **Where.** `TestUnionsDeclaredInFunctions` (local_b81c2e_test.go:24-66) requires the directive to work on a local type and on a local type inside a generic function.
- **Why a correct-looking solution could fail it.** The repo's existing type directives (`//llgo:cdecl`, `//llgo:type C`) are collected only from top-level `file.Decls` (llgo/cl/import.go:1049-1116, `handleTypeDecl` at 1142). A solution that follows that convention fails this test.
- **Why the test still stands.** The prompt says "the structure type declaration" and treats a union as an ordinary named type, so local declarations are inside the contract. The platform did not flag it in earlier rounds.
- **Suggestion (prompt side, not tests).** If the description is touched again, say explicitly that the directive works on any type declaration, including those inside functions.
- **Confidence: low** that it gets flagged.

### F4. NOT BLOCKING. Weak test of the GC requirement: detection is probabilistic and the realistic failure mode is narrow

- **What the test checks.** `TestPointerInUnionKeepsObjectAlive` (gc_b81c2e_test.go:82-112) checks a finalizer counter and payload integrity.
- **Why detection is weak.**
  - In this repo, heap allocations choose scanned vs atomic memory from the *Go* type (`HasPointers(elem.raw.Type)`, llgo/ssa/memory.go:250-258). Map buckets choose by `PtrBytes`.
  - Boehm is conservative on stacks and data. A wrong implementation must therefore explicitly mark the union pointer-free for this test to catch it. When it does, detection depends on the finalizer worker running before line 91, or on memory being reused by `churn()`. Both are likely but not certain.
- **Correct implementations are safe.** They cannot fail it: reachable objects are never finalized.
- **Not covered.** A pointer inside a nested union (`Outer.V[i].P`) and a union used as a map key holding a pointer.
- **Suggestion.** Optional: also assert `reflect.TypeOf(GCRef{})`'s pointer-ness indirectly, e.g. through a `[]GCRef` grown by `append` after the GC.
- **Confidence: high** that it is non-blocking.

### F5. NOT BLOCKING. Code quality: small clutter

- **Tautological size check.** literal_b81c2e_test.go:77. `unsafe.Sizeof(pkgTable) != 48*unsafe.Sizeof(Item{})` can't fail for a Go array type. Remove it.
- **Unexplained table size.** The 48-element table (literal_b81c2e_test.go:25-36) has no stated reason. If 48 was chosen to cross a lowering threshold, say so in the comment; otherwise a shorter table would do.
- **Name-based special case.** layout_b81c2e_test.go:104-108 special-cases `"Nested.S.B"` by name inside the loop. Put the expected offset in the table row instead.
- **Overloaded test.** `TestAccessThroughPointers` (access_b81c2e_test.go:112-173) also covers slices, arrays, compound assignment and float views. Fine, but the name undersells it.
- **Helpers file is fine.**
  - `helpers_b81c2e.go` imports `testing` from a non-test file. That causes no problem: since Go 1.13 the testing flags are registered in `testing.Init`, and the package is only built under `llgo && amd64 && linux` from test binaries.
  - `defer cu.FailOnPanic(t)` still recovers: `FailOnPanic` is the deferred function itself and calls `recover()` directly. llgo's `Recover` checks a per-frame token, which is valid here regardless of package (llgo/runtime/internal/runtime/z_rt.go:70-80).
- **Confidence: high.**

## 3. Uncovered cells judged non-blocking (with reason)

- **bool: `==`, map key, C ABI, local literal, write-N-read-B.**
  - Reading `_Bool` from a byte other than 0/1 is UB in clang, so N→B can't be asserted fairly.
  - For `==`, map keys and C ABI, the realistic wrong strategies (compare or classify by the first or largest member) are already caught by Value, IntF and Twelve.
- **Struct member with padding: `==` on a pair differing only in bytes 1-3 of `Nested`.**
  - Only an implementation that compares the *largest member* with Go struct equality would miss it.
  - That strategy is already caught by the Value NaN test (equal_b81c2e_test.go:16-24): the largest-first member there is a `float64`.
  - Member-wise equality is caught too: `Q` covers bytes 1-3, and Value.D NaN.
- **Embedded member in package-level literal, C ABI, reflect, `==`.**
  - The static folder, the ABI classifier and reflect all walk the `types.Struct` field list, where an embedded field is an ordinary `*types.Var`. A solution that drops embedded fields is caught by the Emb layout row.
- **C ABI: Mixed/Odd (6-byte), Flag, Nested, Emb by value.**
  - Classification merges per eightbyte. The representative cases cover:
    - IntF: int beats float in one eightbyte.
    - Twelve: INTEGER+SSE.
    - SSE8: pure SSE.
    - Wide/Big: memory, plus sret return.
    - Outer: nested union.
    - Item/SSEBox/MixBox: struct holding a union.
    - Register exhaustion: 9 SSE8 args, 8 IntF args.
  - 6-byte coercion goes through llgo's existing struct path.
- **Several names in one field list (`A, B int32`).**
  - go/types flattens them into separate `*types.Var`. A solution would have to work on `ast.FieldList` lengths to break it, which is unrealistic.
- **Blank `_` member.**
  - The prompt doesn't define it. Go ignores blank fields in `==`, which conflicts with "equal iff memory equal". Testing it would be unfair.
- **Grouped declaration `type ( //llgo:union A struct{...} )`.**
  - The prompt's example and wording describe a directive "directly above `type Value struct`". A grouped form isn't promised.
- **Package-level `&Value{...}` (`staticPointerInit` with a union elem).**
  - It reuses the same union folding as the plain global, which is already covered for the non-pointer leaves. F1 covers the pointer leaf.
- **Defer/go/closure capture/channels of unions.**
  - These are argument packing in ordinary Go structs, already exercised through function calls and reflect.
- **GC: global root, stack root, pointer in a nested union, union map key with a pointer.**
  - Boehm scans data and stacks conservatively. For heap objects pointer-ness comes from the Go type. See F4.

## 4. Assertion audit (prompt sentence or oracle for each group)

- **Layout, Offsetof, write→read.** Oracle is clang through `_wrap/ref.c`.
  - "equivalent to a C program constructed using clang, including size, alignment, internal offset".
  - Bytes that are not written are always either `memset`-zero in C or Go-zero-initialized. No assertion reads padding or unspecified bytes. I checked Nested: reads touch only bytes 0 and 2-5, and the `Q[2]` read at literal:126 is zero-initialized storage.
- **"Other bytes are preserved after writing a smaller member".** Covered by:
  - `refValueDFromI` (`before`), Mixed H[0]→0xab12, and Emb F→D (access_b81c2e_test.go:186: `&^` binds tighter than `|`, so the expected value is right).
  - The oracle is clang's behaviour, which the prompt names.
  - Strict C11 leaves those bytes unspecified, but the prompt's oracle is clang, so this is fair.
- **Composite literals zero the union and then store only the named member** (`Twelve{I:9}.F[1..2] == 0`, `Emb{IntF:..}.D` upper half 0, `Big{L:-1}.D[1] == 0`). This matches the Go zero-value rule and C designated initializers. No test uses a literal that sets two members of one union, which is ambiguous and correctly left out.
- **`==` and map keys:**
  - "equal ... if and only if their memory contents are equal", including the NaN and ±0 cases.
  - Map-order dependence appears only in failure messages.
- **Interface, generic, reflect, reflect.Call:**
  - "its value should not change regardless of where that data type is used".
  - reflect.Call in this repo goes through libffi with C-ABI descriptions (llgo/runtime/internal/lib/reflect/ffi_abi_llgo.go). It is therefore a second check of the ABI classification, which is fair.
- **GC:** "A Go pointer stored within a union must keep the object it points to existing".
- **Floating-point arithmetic in assertions** (sums of halves and quarters, denormal ×2) is exact. No timing dependence, and addresses are compared only for equality.

## 5. test.sh

- **base:** runs the repo's own unit tests (ssa, internal/cabi, internal/directive, the selected cl directive tests). The wasm cases that need the network are skipped. Fine.
- **new:**
  - Builds llgo from the checkout.
  - Runs the 3 packages separately with `-count=1 -v -timeout=15m`.
  - When a package fails (compile error, crash), each top-level `Test*` with no result is added as a failure carrying the last 200 lines of output.
  - The `<testcase name=... classname=...>` attribute order matches go-junit-report v2.1.0, which the Dockerfile installs (Dockerfile:122).
  - The llgo cache starts empty, so the `llgo` actually under test compiles everything.
- **Flakiness:** none found.
  - No goroutines, sleeps or timing.
  - The GC test can't fail for a correct implementation.
  - `-count=1` defeats test caching.
- **Minor:** `"${FAILED_PACKAGES[@]}"` under `set -u` on an empty array needs bash ≥ 4.4. The image evidently has it, since verify passed.

## 6. Not checked

- Nothing was run. In particular I did not confirm that the reference solution would pass the tests suggested in F1 and F2. That must be verified before adding them.
- The reference solution (`solution.patch`) was not read, by design.
- I did not recompute the clang reference values by hand. I relied on the stated fact that the suite passes with the reference.
- `llgo test` flag handling and go-junit-report parsing of llgo's `-v` output were not re-checked (verify runs pass).
- The Dockerfile was not reviewed beyond the go-junit-report version.
- The prompt was not reviewed for wording quality, only as the contract for the tests.
