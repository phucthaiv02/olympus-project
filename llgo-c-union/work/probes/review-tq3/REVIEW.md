# Test Quality review, round 3 (llgo-c-union)

**Method:** this review comes from reading only. Nothing was run, and `solution.patch` was not opened. It covers the prompt (`description.md`), the hidden tests (`work/sol/test/cunion_4f7a/**`, `work/sol/test.sh`) and the repo at 03fc93dd (`llgo/`).

All paths below are relative to `work/sol/test/cunion_4f7a/`. They are abbreviated as follows:

| Short | File |
|---|---|
| L | `layout_b81c2e_test.go` |
| A | `access_b81c2e_test.go` |
| LIT | `literal_b81c2e_test.go` |
| EQ | `equal_b81c2e_test.go` |
| GC | `gc_b81c2e_test.go` |
| GEN | `generic_b81c2e_test.go` |
| IF | `iface_b81c2e_test.go` |
| LOC | `local_b81c2e_test.go` |
| R | `reflect_b81c2e_test.go` |
| CABI | `cabi/cabi_b81c2e_test.go` |
| RC | `reflcall/reflcall_b81c2e_test.go` |

## 1. Coverage table (member kind × place that handles the union)

Each cell shows the covering test as file:line, or ✗ when nothing covers it. "same path" means the code path is shared with a covered cell, so a bug there would already be caught.

| member kind \ place | type-check Size/Align/Offsetof | read/write (value, pointer, slice/array element) | pkg-level literal (static fold) | local literal | `==` / map key | iface box | C by value | reflect | GC |
|---|---|---|---|---|---|---|---|---|---|
| int8 / uint8 | L:243 (Mixed, Nested) | A:53-58 (Mixed.B), A:89 (S.A) | LIT:210 Mixed{B}, LIT:215 NestedPair.A | ✗ (same path as A) | EQ:217 Nested | — | ✗ | — | — |
| int16 / uint16 | L:246 Odd | A:54 H[0] (uint16 write), A:62 S read; int16 *write* ✗ | LIT:217 Odd{S:-2}, LIT:216 Mixed{H} | LIT:335 Nested.Q | EQ:219 Q | — | ✗ | R:267 | — |
| int32 / uint32 | L:243 | A:37, A:24, A:157, LOC:174 (uint32) | LIT:208, LIT:225 int32; **uint32 ✗** | LIT:327/331 | EQ:171, EQ:263 | IF:106 | CABI:116,129 | R:242, RC:65 | — |
| int64 / uint64 / uintptr | L:247 | A:71 int64, A:45 uint64, GC:128 uintptr | LIT:213 int64; **uint64 ✗, uintptr ✗** | IF:124 Big{L} | — | IF:124 | CABI:159,170 | R:257 | GC:128 (read) |
| float32 | L:245 | A:44, A:169, A:185 | LIT:207, LIT:218, LIT:212 (array) | IF:111 | EQ:204, EQ:270 | IF:111 | CABI:137 SSE8, CABI:120 IntF | RC:55 | — |
| float64 | L:243 | A:30, A:103 | LIT:206, LIT:211, LIT:225; **[N]float64 ✗** | LIT:323, LIT:342 | EQ:192-200 (NaN, ±0) | IF:88 | CABI:101, CABI:142 | R:235 | — |
| bool | L:253 | A:76 | LIT:214 | ✗ (same path as A:76) | ✗ | ✗ | ✗ | ✗ | — |
| `*T` | L:243 | A:247-249 (R), CABI:111 | LIT:209 (&global), LIT:219/220 (&T{}) | ✗ | EQ via Value | IF via Value | CABI:112 | R:247 | GC:73-104 |
| `unsafe.Pointer` | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | **✗** |
| `[N]byte` | L:246 Odd | A:61 (Odd.C), LOC:162 | **✗** (static_init.go:1247 has a dedicated `staticInitByteArray` path) | ✗ | ✗ | — | ✗ | — | — |
| struct member, nonzero-offset fields, padding | L:252, L:302 (S.B = 4) | A:98 (read S.B) | LIT:215 | ✗ (writes go through the same FieldAddr chain) | EQ:217 | — | via MixBox/Item | R:266 | — |
| nested union | L:254-255 | A:85, A:103, A:177 | LIT:211, LIT:218 | LIT:335, A:189 | EQ:217 | — | CABI:188 (Outer arg) | R:266 | ✗ |
| embedded member | L:255, L:305 | A:175-192 | LIT:218 | A:189 | ✗ | ✗ | ✗ | ✗ | ✗ |
| several names in one field list | ✗ (go/types flattens these) | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |
| blank `_` member (sizing member) | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |
| union declared in a function or generic function | LOC:158-198 | LOC | — | LOC:151 | LOC:172, LOC:153 | — | — | — | — |

### Containers and contexts

| Context | Coverage |
|---|---|
| Union in a struct, array or slice (storage, stride, offsets) | L:256-271, A:125-165, LIT:225 |
| Generic code | GEN:36-72 |
| Cross-package use (layout and ABI of an imported union) | CABI, RC |

### Equality and map paths

| Path | Coverage |
|---|---|
| `==` on a union directly (compiled `StructBinOp`) | EQ:178-207 |
| Arrays of unions (`callArrayEqual` → elem Equal) | EQ:214 |
| Structs holding unions, compiled inline field-wise | EQ:211, without a NaN |
| map[union] | EQ:232-256, with a NaN |
| map[struct-holding-union] | EQ:258, **without a NaN** |
| map[any] holding unions | IF:106, **without a NaN** |
| Generic `comparable` | GEN:61-66 |

### C ABI classes (amd64 SysV)

| Class | Coverage |
|---|---|
| INTEGER 8 bytes (Value) | arg and ret |
| INTEGER 4 bytes, float and int mixed (IntF) | arg and ret, including stack spill |
| SSE 8 bytes (SSE8) | arg and ret, including stack spill |
| {INTEGER, SSE} (Twelve, SSEBox) | arg and ret |
| {INTEGER, INTEGER} | Item arg and ret; Outer arg only |
| MEMORY (Wide, Big) | arg and ret |
| Merged eightbyte (MixBox) | arg |
| {SSE, INTEGER} | ✗ |
| {SSE, SSE} | ✗ |
| 4-byte SSE-only union | ✗ |
| Non-power-of-two size (Mixed or Odd, 6 bytes) by value | ✗ |
| Union with a bool member by value | ✗ |

### Reflect

| API | Coverage |
|---|---|
| Field, Set, SetFloat, SetInt, Interface, Index, FieldByName, Offset, Size, Align, Call | Covered (R, RC) |
| New, MakeSlice, Append, MakeMap / MapOf (union as **elem**) | Covered by GC:88-104 |
| MapOf with a union **key** | ✗ |
| Convert, ArrayOf, StructOf, MakeFunc | ✗ |
| DeepEqual, Value.Equal | ✗ — the prompt limits equality to `==` and map keys, so this is out of scope |

## 2. Runtime paths that consult union type metadata

### Pointer and GC metadata (`Pointers()`, `PtrBytes`, `GCData`)

On linux/amd64 the GC is bdwgc (`runtime/internal/runtime/z_gc.go`, `//go:build !nogc && !baremetal && !wasm`). It scans conservatively. The only metadata decision that affects liveness is whether a block is scanned or noscan (`allocZTyped`, `aligned_alloc.go:50`). `GCData` bitmaps are never read by this GC.

| # | Path | Consults | Reached by a test? |
|---|---|---|---|
| 1 | `newobject` (stubs.go:75), used by `reflect.New`/`unsafe_New`, packEface for `Value.Interface()`, and map overflow buckets | `typ.Pointers()` | ✓ GC:94, GC:140 |
| 2 | `newarray` (stubs.go:96-105), used by `reflect.MakeSlice`/`unsafe_NewArray` and map bucket arrays | `typ.Pointers()` | ✓ GC:90 (MakeSlice), GC:92 (MakeMap bucket) |
| 3 | `New` (z_rt.go:300) | `t.Pointers()` | ✓ same path as 1 |
| 4 | `ReflectGrowSlice` (z_slice.go:190) for `reflect.Append` | `elem.Pointers()` | ✓ GC:91/100 (cap 1, so the slice grows) |
| 5 | `reflect.MapOf` bucket ptrdata (reflect/type.go:1713-1748), built from `ktyp.PtrBytes` / `etyp.PtrBytes` | elem | elem ✓ GC:92; **key ✗** (same code shape) |
| 6 | `reflect.ArrayOf` (type.go:1823-1857) and `StructOf` / `typeptrdata` (type.go:2284-2302, 2429-2485) | `Pointers()`, `PtrBytes`, `GCData` | ✗ |
| 7 | map.go:274/378/843/1276 (overflow keep-alive when `Bucket.PtrBytes == 0`) | `Bucket.PtrBytes` | Indirectly. Compiled bucket ptrdata comes from `ab.PtrBytes(bucket)`, which uses Go types (abitype.go:368). |
| 8 | map_fast32/64/str | `Key.Pointers()` | Unreachable: the fast paths are chosen only for basic key types (datastruct.go:928-960) |
| 9 | Compiled allocations: `HasPointers(Go type)` at compile time (memory.go:251; datastruct.go:631/663/673/1469) | Go types, not metadata | ✓ `&gcHolder` GC:73, `make([]GCRef)` GC:71, compiled map GC:70, `any(r)` GC:104. Compiled `append([]GCRef, …)` growth ✗, but it uses the same `HasPointers`. |
| 10 | Swapper, DeepEqual, `Value.Pointer`/`UnsafePointer`, `header_copy` (wasm wide headers) | `Pointers()` | ✗. These do not affect liveness on this target. |

### Equality and hash

| # | Path | Reached by a test? |
|---|---|---|
| a | The union's own `Equal` in metadata: map key compare (map.go:452+), `efaceeq` (alg.go:262), `arrayequal` element compare (alg.go:380) | ✓ EQ:232-256, IF:98-105, EQ:214 |
| b | `typehashImpl` on the union (alg.go:151). On amd64 the compiled hasher of a union holding a float member is `typehash` (abitype.go:313-347: not wasm and not scalar-struct), so map[Value] reaches it. | ✓ including NaN, EQ:246-252. map[any] reaches it too, but only without a NaN (IF:106). |
| c | `TFlagRegularMemory` of the union, which drives (b) and `callArrayEqual` → memequal (expr.go:1017) | ✓ indirectly |
| d | **`typeHasCheapMismatch` / `structFieldsHaveCheapMismatch` (alg.go:293-330), called first by runtime `structequal` (alg.go:351-376)** | Partly. It is reached by map[Item] (EQ:258), but no NaN case is ever compared through it. Details in F1. |
| e | `scalarStructEqual`/`scalarStructHash` (abitype.go:236-310), for a union whose members are all int or pointer when used as a map key or inside a container | ✗. A per-member compare/hash is still byte-exact when the largest member covers every byte, so this is not a realistic bug. |
| f | Compiled `StructBinOp` (expr.go:880) recursing from a container struct into a union field | Partly. EQ:211 reaches it, but with values whose field-wise compare matches the byte compare (no NaN), so it cannot tell field-wise from byte-wise. |

## 3. Findings

### F1 — BLOCKING (most likely to be written): a struct holding a union is never compared at run time when a member of the union reads as a NaN

**Type:** a requirement that no test checks (cross-product cell: equality/hash × *container* of a union × NaN view).

**Requirement.** The prompt says "two union values are considered equal (both with == and as map keys) if and only if their memory contents are equal". Under the Go spec, struct equality is field-wise. So `Item{1, u} == Item{1, u'}` exactly when `u` and `u'` have the same bytes. The same holds for `map[Item]` keys and for `any(Item)` comparison.

**Realistic wrong implementation.** It gives the union metadata a byte-wise `Equal` (memequal) and a byte-wise hash (for example via `IsRegularMemory`/`TFlagRegularMemory`, or a special case in `EqualName`/`abiMapHasher`), and it special-cases `StructBinOp` for the union type. Every existing test passes. The bug: the runtime `structequal` of a **container** (Item, MixBox) first calls `structFieldsHaveCheapMismatch` (alg.go:293), and `typeHasCheapMismatch` (alg.go:307):

- switches on `Kind() == Struct` and walks the **union's** `Fields`;
- calls `f64equal`/`f32equal` on each float view.

Two unions with identical bytes whose float view is a NaN therefore report a "cheap mismatch", and the container compares unequal.

The reflect tests force the union metadata to keep Kind Struct and its 3 fields (R:211-221). That means this walk always happens unless `typeHasCheapMismatch` is patched. Nothing about the union's own `Equal`/`TFlag` changes this.

**Concrete failure.** An int member written with an ordinary value is enough:

- `var a, b MixBox; a.U.I, b.U.I = -1, -1` gives `IntF.F` the bits 0xffffffff, which is a NaN. Then:
  - `map[MixBox]int{a: 1}[b]` returns 0;
  - `any(a) == any(b)` is false.
- The same happens for `Item` whose `V.D` holds NaN bits.

The same blind spot hides two more variants:

- a solver that puts the union special case at the cl expression level instead of in ssa `StructBinOp`, so compiled `Item == Item` recurses field-wise;
- a solver that special-cases `abiMapHasher` but leaves the container's `typehash` walking the union's fields, which uses `f64hash`, and that is random for a NaN (alg.go:81-88).

**Why the tests miss it:**

- EQ:211 and EQ:258-261 use `a` and `b` from `valuePair()`. Their `D` view is the denormal 5, not a NaN.
- The NaN cases (EQ:192-196, 246-252) use a bare `Value` or `[2]Value`. Neither goes through `structequal`: `arrayequal` calls the elem's `Equal` directly (alg.go:380-391).
- IF:106 (map[any]) also has no NaN.

**Suggested test.** Add it to `equal_b81c2e_test.go`, with every value built at run time through `Opaque*`:

```go
func TestStructsHoldingUnionsCompareBytes(t *testing.T) {
	defer FailOnPanic(t)
	var a, b MixBox            // IntF.F view of I = -1 is a NaN
	a.F, b.F = 1, 1
	a.U.I = OpaqueI32(-1)
	b.U.I = -1
	if a != b { t.Error("MixBox == with a NaN view in the union") }
	if any(a) != any(b) { t.Error("interface == of MixBox") }
	if m := map[MixBox]int{a: 1}; m[b] != 1 { t.Error("map[MixBox]") }
	var x Item
	x.Kind = 1
	x.V.D = math.Float64frombits(0x7ff8_0000_0000_0123)
	y := x
	if x != y || any(x) != any(y) { t.Error("Item holding a NaN union") }
	if m := map[Item]int{x: 1}; m[y] != 1 { t.Error("map[Item] with NaN union") }
	if m := map[any]int{IntF{I: OpaqueI32(-1)}: 1}; m[any(IntF{I: -1})] != 1 { t.Error("map[any] with NaN view") }
	if m := map[[1]MixBox]int{{a}: 1}; m[[1]MixBox{b}] != 1 { t.Error("map[[1]MixBox]") }
}
```

**Run this against the reference solution first.** If it fails there, the reference has the bug too, and the fix belongs in `runtime/internal/runtime/alg.go` (`typeHasCheapMismatch` must not walk into a union) and, if needed, in the container hash.

**Confidence:**

- High that the cell is uncovered.
- Medium-high that a strong solver writes this bug, because `typeHasCheapMismatch` is not keyed on `TFlag` or `Equal` and is easy to miss.
- Unknown whether the reference handles it.

### F2 — NOT BLOCKING (but a likely platform pick): package-level literals for some leaf kinds that `static_init.go` folds

These are uncovered:

- `[N]byte` member: a dedicated path, `staticInitByteArray` / `ConstByteArray`, at static_init.go:1197, 1247.
- `uint32`, `uint64`, `uintptr` members: the `Uint64Val` branch at static_init.go:1294.
- An `[N]float64` member.

**Realistic wrong implementation.** A union constant builder that serializes the member's node tree to bytes and handles only certain widths or signednesses, or that mishandles the byte-array short-cut.

**Why not blocking.** LLVM already canonicalizes `[3 x i16]` and `[3 x float]` constants (LIT:212/213/216) into the same ConstantDataArray form as `[5 x i8]`. The signed and unsigned leaves differ only in how the value is extracted from the constant, and the bytes are identical. The round-1/2 platform findings show the reviewer flags exactly these missing cells, though.

**Cheap suggestion.** Add these to the `var (...)` block in LIT, and check each against bytes:

- `pkgOddC = Odd{C: [5]byte{1, 2, 3, 4, 5}}` (expect `S == 0x0201`);
- `pkgFlagN = Flag{N: 0x8000_0001}` (expect `B` byte 1, `N` exact);
- `pkgBits = FloatBits{Bits: 0xfedc_ba98_7654_3210}` (expect `F` bits 0x76543210);
- `pkgWideD = Wide{D: [2]float64{0.5, -1}}` (expect `I` = bits of 0.5).

**Confidence:** low that this is a real bug; medium that the platform flags it.

### F3 — NOT BLOCKING: `unsafe.Pointer` member

No union in the suite has an `unsafe.Pointer` member. The prompt lists "pointers".

**Realistic wrong implementation.** Hand-written union pointer detection (`_, ok := t.(*types.Pointer)`) that forgets `types.UnsafePointer`. The union metadata would then be noscan, and the object would be freed.

**Why not blocking.** The existing `ssa/abi` `HasPointers`/`PtrBytes` (type.go:371-440) already treat `UnsafePointer` as a pointer. Any solution that reuses them, as the current GC test effectively forces, is correct.

**Suggestion.** Add a `U unsafe.Pointer` member to `GCRef` (or a second GC union whose only pointer is an `unsafe.Pointer`) and include it in one root kind, for example `reflect.New`.

**Confidence:** low.

### F4 — NOT BLOCKING: C ABI classes that are never passed

Not covered:

- {SSE, INTEGER}, {SSE, SSE}, and a 4-byte SSE-only union;
- 6-byte unions (Mixed, Odd) by value, which clang lowers to `i48`;
- a union with a `bool` member by value;
- returning MixBox or Outer.

**Why not blocking.** The covered combinations already rule out the plausible shortcuts:

- whole-union class merge: Twelve needs {INTEGER, SSE};
- a "representative member" storage type: IntF must be INTEGER even though its first member is float;
- SSE8 must be SSE.

With per-eightbyte merging forced, the missing orders are symmetric. A 6-byte return still goes through llgo's existing aggregate coercion.

**Suggestion, if you want to pre-empt the platform:** `typedef union { double d[2]; float f[4]; } SSE16;` and `typedef union { double d; struct { double a; int64_t b; } s; } SseInt;`, each passed and returned.

**Confidence:** low.

### F5 — NOT BLOCKING: other uncovered cells with no realistic bug

- `reflect.MapOf` with a union key: the same `typehashImpl`/`Equal` as map[Value], which is covered.
- `ArrayOf`, `StructOf`, `MakeFunc`, `Convert`: they reuse the elem/field `Equal`, `PtrBytes`, and `toFFIType` already exercised by R and RC.
- Methods on union types, channels of unions, compiled `append` growth of `[]GCRef`.
- Several names in one field list: go/types flattens them.
- Embedding a union in an ordinary struct.
- Union int-only map keys (scalar-struct path e): correct by construction, as explained above.

### F6 — NOT BLOCKING, observations about assertions

All assertions trace to the prompt or to clang:

- every layout value and member reinterpretation comes from `ref.c`;
- the equality, NaN and ±0 cases come from prompt paragraph 3;
- GC liveness comes from "a Go pointer stored within a union must keep the object … existing".

Points to know:

1. **Zero bytes after a member in composite literals.** LIT:328 (`Twelve{I: 9}.F[1..2] == 0`), LIT:332, LIT:343, LIT:256, LIT:262, LIT:274, A:190 and others assert this. The prompt does not say it in words. It follows from Go composite-literal zero-value semantics (unnamed fields are zero), and C static initialization agrees. An implementation that leaves those bytes `undef` would fail. That is defensible. LOW.
2. **The local union inside a generic function** (LOC:143-154) needs the directive to survive go/ssa's substitution of local types in instantiated bodies. It is fair under "regardless of where that data type is used", but it is the hardest edge in the suite. Because the whole package compiles as one unit, failing it (a compile error) fails every test in `cunion_4f7a` (test.sh run_pkg → FAILED_PACKAGES). That coupling is harsh but does not reject correct code. LOW.
3. **No assertion depends on:** padding bytes (Odd's tail byte 5 is never compared; NestedPair's padding is covered by other members), map iteration order, addresses beyond identity, or GC timing.
   - GC: a correct implementation never finalizes anything, because all 512 payloads stay reachable until after the checks: KeepAlive at GC:153-157, and `made`/`appended`/`m` are used after the GCs at GC:140-147.
   - Under a mutant, either the finalizer counter or `payloadIntact` (memory reused by `churn`) catches the bug.
   - Denormal arithmetic (A:169-171) is compared against the same compiled operation, so FTZ would not matter.
4. **test.sh:**
   - Each package fails independently.
   - Compile failures are reported per test name.
   - `${SILENT_FAILURES[-1]}` is only read after `go build` failed, and that failure always appends to the array, so `set -u` is safe.
   - The fresh `XDG_CACHE_HOME` means the first package builds the runtime. The per-package `-timeout=15m` covers test execution only.
   - No flakiness found.

## 4. Not checked

- **Nothing was run:** not the suite, not the proposed test against the reference or the base, and not clang to confirm the ABI classes.
- **The reference solution was not read**, so I cannot tell whether it handles F1.
- `internal/cabi` lowering code. `reflect.MakeFunc` internals (`makefunc.go`). How go/ssa substitutes local types in generic instantiation.
- Whether `ConstArray` for `[5]uint8` really yields a ConstantDataArray identical in shape to the other arrays. That comes from LLVM behaviour as I recall it, not verified here.
- Non-linux/amd64 targets. The tests are tagged `llgo && amd64 && linux`, and the wasm-only paths (`regularMemoryEqual`, `gcroot_globals`, noscan sections) are out of scope.
- That `go-junit-report` is present in the image.
