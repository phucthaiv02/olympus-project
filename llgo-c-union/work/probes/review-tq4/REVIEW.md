# Test Quality review, round 4 (llgo-c-union)

This review comes from reading the files only. I ran nothing and did not open `solution.patch` or any non-test change in `work/sol`.
Sources read: `description.md`, `work/sol/test.sh`, every file under `work/sol/test/cunion_4f7a` (including `_wrap/ref.c`, `cabi/`, `reflcall/`), and these files of the base repo: `cl/static_init.go`, `internal/cabi/arch.go`, `internal/cabi/arch_sysv_registers.go`, `runtime/internal/lib/reflect/call_bridge_ffi.go`, `ssa/abi/type.go` (HasPointers/PtrBytes/IsRegularMemory), `ssa/memory.go`, `ssa/datastruct.go`, `ssa/abitype.go`, `ssa/host_layout.go`, `ssa/native_layout.go`, and `runtime/internal/runtime/aligned_alloc.go`.

Abbreviations: `L`=layout_b81c2e_test.go, `A`=access_b81c2e_test.go, `E`=equal_b81c2e_test.go, `G`=gc_b81c2e_test.go, `Gen`=generic_b81c2e_test.go, `I`=iface_b81c2e_test.go, `Lit`=literal_b81c2e_test.go, `Loc`=local_b81c2e_test.go, `R`=reflect_b81c2e_test.go, `RC`=reflcall/reflcall_b81c2e_test.go, `C`=cabi/cabi_b81c2e_test.go, `T`=types_b81c2e.go. Line numbers are lines in each file.

## 1. Coverage matrix

### 1a. Member kind × context

| Member kind (example) | Layout vs clang | Read/write across members | Pkg-level literal | Local literal | `==` / map key | Interface | C call arg/ret | reflect Field/Set | reflect.Call | GC |
|---|---|---|---|---|---|---|---|---|---|---|
| int8 | Nested.S.A (L:10) | A:89 (S.A) | Lit:22 (NestedPair.A) | Loc no; Lit:142 (via In) | E:59 (Nested) | no | no (Nested not passed) | no | no | n/a |
| uint8 | Mixed (L:10) | A:53-58, A:149-154 | Lit:17 (Rec M.B) | no | no | no | no | no | no | n/a |
| int16 | Odd.S (L:10) | A:60-64 | Lit:24 | no | no | no | no | no | no | n/a |
| uint16 / [3]uint16 | Mixed.H, Nested.Q | A:53, A:96-100 | Lit:23 | Lit:146 | E:59-68 | no | no | R:49 (Q[1]) | no | n/a |
| int32 | Value.I, IntF.I | A:26-41 | Lit:15, Lit:32 | Lit:130-141 | E:18-31 | I:13 | C:18 (Value, IntF arg+ret) | R:33-40 | RC:63 (IntF) | n/a |
| uint32 | Flag.N (L:10) | A:75-79 (read only) | read only (Lit:72) | Loc:30 (local.I) | Loc:41 (map key) | no | no | no | no | n/a |
| int64 | Wide.I, Big.L | A:66-73 | Lit:20 (Wide{I:-1}) | no | no | I:52 (Big) | C:76 (Wide, Big) | R:52 (Field(1).Interface) | RC:71,75 | n/a |
| uint64 | FloatBits.Bits | A:43-51 | read only (Lit:48) | no | no | no | no | no | no | n/a |
| uintptr | GCRef.A (not in C table) | G:128 | read only | no | no | no | no | no | no | G |
| float32 / [N]float32 | IntF.F, SSE8.F, Twelve.F | A:43, A:167-172 | Lit:14, Lit:20, Lit:25 | Lit:134 | E:45-50 (NaN only in f32 half) | I:39 | C:54 (SSE8), C:152 | no | RC:15 (SSE8) | n/a |
| float64 / [N]float64 | Value.D, SSE8.D, Wide.D | A:26-41 | Lit:13, Lit:18, Lit:32 | Lit:130, Lit:149 | E:33-40 (Value NaN, ±0; Value is INTEGER class) | I:13 | C:18, C:54 | R:35 (SetFloat) | RC:15, RC:75 | n/a |
| bool | Flag (L:10) | A:75-79 | Lit:21 | no | no | no | no | no | no | n/a |
| `*T` | Value.P, GCRef.P | A (P via abi only) | Lit:16 (&global), Lit:26-27 (&composite) | no | no | no | C:31 (abi_value_ptr) | R:43-46 | no | G:109 |
| unsafe.Pointer | **not covered anywhere** | - | - | - | - | - | - | - | - | - |
| byte array [N]byte | Odd.C (L:10) | A:60-64 | **no** (separate `staticInitByteArray`/`ConstByteArray` path, `cl/static_init.go:1247`) | no | no | no | no | no | no | n/a |
| struct, int-only / padded (NestedPair) | Nested (L:10) | A:82-100 | Lit:22 (nonzero offset B) | Lit:142 | E:59-68 | no | no | no | no | n/a |
| struct, float-only (Pt, Quad) | Vec, Vec16 (L:10) | **no** | **no** | no | no | no | C:152-170 (arg+ret) | no | **no** | n/a |
| struct, mixed SSE+INT (DI) | SseInt (L:10) | no | no | no | no | no | C:172-178 | no | **no** | n/a |
| nested union, mixed (IntF in Nested, Twelve/Value in Outer) | Nested, Outer | A:82-110 | Lit:18 (Outer V[1]) | Lit:142 | E:59 | no | C:105 (Outer, arg only) | R:47-50 | no | n/a |
| nested union, float-only (SSE8 in InnerU) | InnerU | no | no | no | no | no | C:180-188 | no | **no** | n/a |
| embedded member | Emb (L:10, L:89) | A:175-193 | Lit:25 | A:189 | no | no | no | no | no | n/a |
| several names in one field list | **no union declares one** (only plain struct Pt/Quad) | - | - | - | - | - | - | - | - | - |
| generic union type `type U[T any] struct` | **not covered** (only union declared inside a generic func, Loc:11) | - | - | - | - | - | - | - | - | - |

### 1b. Contexts that do not depend on member kind

| Context | Covered by |
|---|---|
| Sizeof/Alignof/Offsetof (type-check time) vs clang, 63 values | L:10, ref.c:41 |
| Field offsets 0 / nested field offset | L:89 |
| Sizeof in generic code (instantiation-time) | Gen:36 |
| Union in struct at nonzero offset; array of unions; union of union arrays | L:10, A:112-165 |
| Write through pointer, slice element, array element, compound assignment | A:112-172 |
| Pass/return by value between Go funcs | A:10-41, A:107 |
| Map value read | G:131 |
| Struct/array-of-union `==` (inline) | E:52-56 |
| Struct-holding-union as map key (runtime eq/hash) | E:99-103 |
| Interface `==`, map[any] keys | I:24-35 |
| Type assertion, type switch | I:13-58 |
| reflect Type Field.Offset/Size/Align | R:11 |
| reflect Value Field/Set/Interface/Index (addressable and not) | R:33 |
| reflect.Value.Equal | **not covered** |
| reflect.New / MakeSlice / Append / MakeMap / boxing (GC) | G:88-107 |
| Compiler-side heap alloc (`&holder`, map, slice) (GC) | G:68-81 |
| Pointer nested inside a struct/array member of a union (GC) | **not covered** (GCRef.P is a direct member) |
| Local union types, local type shadowing package union | Loc:24-46 |
| Union declared in a generic function, two instances | Loc:11, Loc:38-45 |
| Plain struct structurally identical to a union's underlying struct | **not covered** (Loc:28 shadows the name but has 2 fields, not 3) |

### 1c. SysV classes: C calls and reflect.Call

| Class | C arg | C ret | reflect.Call arg | reflect.Call ret |
|---|---|---|---|---|
| {INTEGER} ≤8, union (Value, IntF) | C:22, C:40, C:47 | C:25, C:36 | RC:63 (IntF) | RC:63 (IntF) |
| {INTEGER}, struct holding union (MixBox) | C:132 | no | RC:92 | - |
| {SSE} union with scalar/array members (SSE8) | C:58, C:62 | C:58 | RC:53 | RC:53 |
| {SSE} union with a float-only struct member (Vec) | C:156 | C:159 | **no** | **no** |
| {SSE} union with a nested float-only union member (InnerU) | C:181 | C:184 | **no** | **no** |
| {SSE} 4-byte (float-only union of 4 bytes) | **no** | **no** | no | no |
| {INT,INT} pure union (Outer) | C:105 | **no** | **no** | **no** |
| {INT,INT} struct holding union (Item) | C:119 | C:115 | RC:87 | RC:87 |
| {INT,SSE} (Wide, Twelve 12 B, SSEBox) | C:79, C:101, C:126 | C:84, C:97, C:122 | RC:71, RC:83, RC:92 | no |
| {SSE,INT} (SseInt) | C:174 | C:177 | **no** | **no** |
| {SSE,SSE} (Vec16) | C:165 | C:168 | **no** | **no** |
| MEMORY >16 B (Big) | C:93 | C:89 | no | RC:75 |
| Odd sizes 3/5/6/7 by value (Odd, Mixed) | **no** | **no** | no | no |
| Register exhaustion, 1 eightbyte (9×SSE8, 8×IntF) | C:65, C:45 | - | no | - |
| Exhaustion with a 2-eightbyte union when one bank has 1 slot left | **no** | - | no | - |
| By pointer, C writes | C:137-150 | - | - | - |

## 2. Findings

### F1. BLOCKING candidate: reflect.Call never passes a union whose member is a struct or a union, nor a {SSE,SSE} or {SSE,INT} union
- **Type:** missing requirement check (cross-product cell). It is the r3 cell moved to the second ABI consumer.
- **Realistic wrong implementation:** reflect.Call goes through libffi. The runtime builds the ffi type from `abi.Type` in `runtime/internal/lib/reflect/call_bridge_ffi.go:47-120`, and that code concatenates fields by offset, so for unions it has to be rewritten. That runtime code is a separate implementation from the compile-time LLVM/cabi lowering. Suppose its union classifier counts float scalars and float arrays as SSE but treats every struct or union member as INTEGER storage, the same shortcut r3 flagged for C calls. Or suppose it hard-codes "the first eightbyte of a 16-byte union is INTEGER". Either version passes every reflcall case. The reflcall unions are SSE8, IntF, Wide, Twelve, Big and Item/SSEBox/MixBox. Their members are all scalars or scalar arrays, and the two-eightbyte unions are all {INT,SSE}. The C tests do not catch it, because `TestCCallsWithFloatOnlyMemberUnions` (C:152) exercises only the compile-time path.
- **Why it matters:** the prompt says "its value should not change regardless of where that data type is used", and reflect.Call with unions is already in scope (RC:51). With the shortcut, `reflect.ValueOf(f).Call` on `f(Vec) float32` puts `Pt` in a GPR, but the llgo-compiled callee reads XMM0, so it gets a wrong value.
- **Where:** RC:15-49 (callees) and RC:51-103.
- **Suggested test:** in `reflcall`, add callees that take and return `cu.Vec`, `cu.Vec16`, `cu.SseInt` and `cu.InnerU`, for example `vecSwap(v Vec) Vec`, `vec16Sum(q Vec16) float32`, `sseIntNext(s SseInt) SseInt` (D+1, I+1), `innerUScale(u InnerU, k float32) InnerU`. Call each through `call(...)` and check the members, plus one bits-level check of the overlapping member. Optionally add `outerSum(o Outer) float64` and an `Outer` return for {INT,INT} on a pure union.
- **Confidence:** medium-high. The shortcut needs no exotic code, and it has the same shape as a finding the platform already ruled blocking.

### F2. BLOCKING candidate: `==` and map keys are never checked on an SSE-class union holding a float64 NaN or a signed zero
- **Type:** missing requirement check.
- **Realistic wrong implementation:** suppose union `==` (and the generated eq/hash) compares the union through its per-eightbyte storage type: i64 for an INTEGER eightbyte, double/float for an SSE eightbyte. That is the natural representation if a solver gives the union an LLVM storage type that the existing LLVM-type-based cabi (`internal/cabi/arch.go:129`) classifies correctly. The same goes for "regular memory iff the storage has no FP element", or "compare a float-only union through its first member". These shortcuts pass every equality test:
  - The NaN and ±0 checks (E:33-40) use `Value`, which is INTEGER class, so its storage is compared as i64.
  - The SSE8 check (E:45-50) puts the NaN only in the float32 half. Seen as a double, `0x3f800000_7fc00000` is an ordinary number, so `fcmp oeq` returns true.
  - The map keys are Value, Item, Twelve (with differences only in its INTEGER eightbyte), local unions, and `any`.
  - With that implementation, `SSE8{D: NaN}` differs from its own copy, `SSE8{D: 0} == SSE8{D: -0}` is true, and a map keyed by such a union loses entries.
- **Why it matters:** the prompt says two unions are equal "if and only if their memory contents are equal".
- **Where:** E:18-69, E:71-117.
- **Suggested test:** set `var s SSE8; s.D = math.Float64frombits(0x7ff8_0000_0000_0123)` and check `s == s2` after `s2 := s`. Check that `SSE8{D: 0} != SSE8{D: math.Copysign(0, -1)}`. Add `map[SSE8]int` insert/lookup with the NaN-holding key, and `Vec`/`InnerU` or `Twelve` with ±0 in F[2] (its SSE eightbyte) as a second key type. Also cover `any(s) == any(s2)`.
- **Confidence:** medium. Whether solvers hit this depends on representation, but nothing currently guards against it.

### F3. NOT BLOCKING (borderline): package-level literal setting a byte-array member
- **Type:** missing cell (static folding).
- **Implementation:** `cl/static_init.go:1194-1200` sends `[N]uint8` through `staticInitByteArray` → `ConstByteArray`, a separate leaf path. If a union constant encoder walks LLVM constants or node values and does not handle that path, it would produce wrong bytes for `Odd{C: [5]byte{...}}`.
- **Why not blocking:** `[3]uint16` and `[3]float32` already go through `ConstArray`. LLVM folds those to `ConstantDataArray` too, so a constant walker that cannot read data arrays already fails Lit:23 and Lit:20. A Go-level node encoder handles byte arrays like any other array. Note, though, that the platform flagged the 16-bit cell in r2 on similar grounds.
- **Where:** Lit:11-28.
- **Suggested test:** `pkgOddC = Odd{C: [5]byte{0x34, 0x92, 0, 0, 0x77}}`, checking `S` against `refOddSFromC`. The same addition could carry `pkgVec = Vec{V: Pt{1.5, -2}}` (float-only struct member), `pkgBits = FloatBits{Bits: 0x8000_0000_0000_0001}` (uint64 above MaxInt64) and `pkgFlagN = Flag{N: 0xdeadbeef}` (uint32).
- **Confidence:** low that it changes the outcome. It is cheap insurance.

### F4. NOT BLOCKING (borderline): plain struct structurally identical to a union's underlying struct
- **Type:** missing cell (union identity).
- **Implementation:** `types.Sizes.Sizeof`/`Offsetsof` often receive only the underlying `*types.Struct` or the field list (`ssa/host_layout.go:76-79` notes this). A solver who keys the union registry by `typeutil.Map` / `types.Identical` on the underlying struct turns every identical unnamed or plain struct into a union, so `type S struct{ I int32; D float64; P *byte }` gets Sizeof 8.
- **Why not blocking:** keying by field `*types.Var` or by `Pos` (the existing llgo pattern, `ssa/native_layout.go:47`) is more likely. Loc:28 checks a different structure.
- **Suggested test:** declare a plain `type plainValue struct{ I int32; D float64; P *byte }` and check that Sizeof is 24, Offsetof(D) is 8, and that writing D leaves I unchanged.
- **Confidence:** low-medium.

### F5. NOT BLOCKING (borderline): generic union type declaration
- **Implementation:** a registry keyed by field `*types.Var` misses `U[int32]`, because instantiation creates new Vars with the same Pos. The union in a generic function (Loc:11) does not depend on T, so its Vars are probably not re-created.
- **Why not blocking:** the prompt never mentions generic union types, so a reviewer could call this out of scope.
- **Suggested test:** `//llgo:union type GU[T any] struct{ A T; B uint64 }`, checking Sizeof/Offsetof and cross-member reads for `GU[int32]` and `GU[float64]`.
- **Confidence:** low.

### F6. NOT BLOCKING: C call cells left uncovered
- **Cells:** a 4-byte float-only union ({SSE} as `float`); a 12-byte all-SSE union; odd-size (6-byte Odd/Mixed) unions by value; a pure-union {INT,INT} return (Outer); a 2-eightbyte union at bank exhaustion.
- **Why not blocking:** each would fail only if the solution bypassed the existing aggregate lowering, `internal/cabi/arch.go:129-206` and `arch_sysv_registers.go:20-51`, which already handles partial eightbytes, iN widths and atomic register allocation for any LLVM aggregate. In practice the odd-size return over-store would rarely be visible even with a test.
- **Cheap additions if wanted:** `//llgo:union type F4 struct{ F float32; G [1]float32 }` (C `union { float f; float g[1]; }`) passed to and returned from C, an `abi_outer_make` return, and `abi_tail(double×8, SSEBox)` for the bank-exhaustion rule.

### F7. NOT BLOCKING: GC with a pointer nested in a struct/array member, or an unsafe.Pointer member
- **Implementation:** a union-specific pointer check that looks only at direct `*types.Pointer` members would make the allocation atomic (`ssa/memory.go:251`, `aligned_alloc.go:50`).
- **Why not blocking:** the base `HasPointers`/`PtrBytes` (`ssa/abi/type.go:371-440`) are already recursive and only need zero union offsets. With bdwgc, only the scan/no-scan bit matters, and GCRef covers that.
- **Suggested test:** `//llgo:union type GCNested struct{ S struct{ N int64; P *gcPayload }; W [2]uint64; U unsafe.Pointer }` added to `makeGCRoots`.

### F8. NOT BLOCKING: reflect.Value.Equal and DeepEqual on unions
- reflect's `Value.Equal` walks struct fields (`value.go:491`), so a union holding a NaN is reported unequal.
- The prompt limits the equality rule to "== and as map keys". Check that the reference handles this before adding a test.

### F9. NOT BLOCKING: union declared with several names in one field list (`A, B int32`)
- Layout code works on `*types.Var`, not AST fields, so it is unlikely to differ. A one-line addition to the layout table would settle it.

## 3. Assertion justification and robustness

- **Layout values:** compared against clang through `ref_layouts`. I checked that the C typedefs match the Go types member for member, in order. The 63 entries line up one-to-one: 17 unions × 2 = 34, then Item 3, Rec 4, Pair 4, SSEBox 3, MixBox 3, OuterBox 4 and arrays 8. `Nested.S.B == 4` and `Emb.I == 0` follow from the Go spec rules for Offsetof on selectors.
- **Cross-member reads:** compared against clang `ref_*` functions. The preservation of unwritten bytes (A:37, A:56, R:39) is backed by clang (`ref_value_d_from_i`, `ref_mixed_h0_after_b`). Emb F-then-D (A:186) and `recs` (A:152) rely on the same rule without an oracle, which is consistent.
- **Zero-fill after a literal that names one member:** assumed in Lit:51, Lit:63, Lit:81, Lit:110, Lit:135-140, A:189 and I:47. The prompt does not state it. C leaves the remaining bytes unspecified for automatic unions. Go semantics (omitted fields are zero, memory is never uninitialized) make zero the only reasonable result. Low risk; earlier rounds did not flag it.
- **C ABI expectations:** I hand-checked them all: abi_many_intf = 204, abi_many_sse8 sums exactly, Twelve 9.75, Outer 6.125, SSEBox 2.25, MixBox 3.5, Vec 3.75, Vec16 15, SseInt −2.5, `F[1]` bits of 1<<40, InnerU −0.75 and `m.F == 3`. All values are exact binary fractions, so FP contraction or evaluation order cannot change them.
- **New r3 types vs C:** Vec, Vec16, SseInt and InnerU match their typedefs (ref.c:22-28). Their classes are Vec {SSE}, Vec16 {SSE,SSE}, SseInt {SSE,INT} and InnerU {SSE}, and the linkname signatures (decls:78-100) match ref.c:261-301.
- **GC test:** it can only miss a bug (finalizers may not run in time). It cannot fail a correct implementation. Each `payloadIntact` check reads reachable objects.
- **Other nondeterminism:** none found. No assertion depends on map iteration order, addresses beyond equality, or timing. `%v` of maps appears only in failure messages. The denormal arithmetic in A:169-170 computes the expected value the same way as the code under test.
- **Twelve map test (E:97-110):** keys differ only in the first 4 bytes. That is fine for correctness, but it is why F2 is not caught.

## 4. Not checked
- I executed nothing (no build, no test run, no clang), so the clang values themselves are taken on trust from ref.c.
- I did not read the reference solution. I therefore do not know whether it handles reflect.Value.Equal (F8), generic union types (F5) or 4-byte SSE unions (F6), so adding those tests could fail the reference.
- Two points come from reading the code rather than from a confirmed llgo build: that llgo-compiled Go functions use the same SysV aggregate lowering that libffi assumes, and that GC on linux/amd64 is bdwgc conservative scanning.
- I did not review `test.sh` beyond the package list and the build tags. Its JUnit handling looks correct, but I did not trace it in full.
- I did not check Windows/arm64 behaviour; the tests are linux/amd64-only by build tag.
