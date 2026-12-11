# Test Quality review, round 5 (llgo-c-union)

Read-only review. Based only on reading `description.md`, the tests in `work/sol/test/cunion_4f7a` (with `work/sol/test.sh`) and the clean repo at 03fc93dd. Nothing was run, and the reference solution was not read. So "the reference passes the suggested test" is **not known** for any suggestion below. Run a probe before adding a test.

## 1. Paths that need their own union handling, and what the tests reach

Union types used in tests: Value{i32,f64,*byte}, Mixed{u8,[3]u16}, FloatBits{f32,u64}, Odd{[5]u8,i16}, Wide{[2]f64,i64,[3]f32}, SSE8{f64,[2]f32}, IntF{f32,i32}, Big{[3]f64,i64}, Twelve{[3]f32,i32}, Nested{struct-with-padding,IntF,[3]u16}, Flag{bool,u32}, Emb{embedded IntF,f64}, Vec{Pt,f64}, Vec16{Quad,[2]f64}, SseInt{DI,[2]f64}, InnerU{SSE8,f32}, Outer{Twelve,[2]Value}, GCRef{i64,*T,uintptr}, plus a local one {f32,u32,[4]u8} and a generic-local one {f64,[2]u32}.

| Path (repo) | Member kinds / shapes reached (test file:line) | Not reached |
|---|---|---|
| Layout: sizes, alignment, offsets (`ssa/abi/type.go` Size/Offsetsof, `go/types` Sizes) | All of the unions above, structs holding them, arrays of them; checked against clang (layout_b81c2e_test.go:10-87, 89-133; generic_b81c2e_test.go:42-54; local_b81c2e_test.go:24-27) | zero-size members; `_` members |
| LLVM struct body, field access (`ssa/type.go` toLLVMStructBody, FieldAddr) | int/float/bool/ptr/arrays/struct/nested/embedded; by value, through a pointer, in slices and arrays, compound assignment (access_b81c2e_test.go) | — |
| Static init, per leaf kind (`cl/static_init.go:1145-1313`) | f64 (literal:13,18), f32 (14,19,20,25), i32 (15,19,33-40), pointer to a global (16), pointer to a static alloc (26,27), u8 (17), i64 (20), bool (21), struct member with padding (22), [3]u16 (23), i16 (24), nested union embedded (25) and in an array (18), slice of unions (19), [48]Item (32-41) | byte-array member (ConstByteArray path, static_init.go:1197-1199); u32/u64/uintptr members with the high bit set; a pointer at a nonzero offset inside a struct member; package-level `&Union{...}` (buildStaticPointerValue); unsafe.Pointer member |
| Compiler == (`ssa/expr.go` StructBinOp 877-950, arrayBinOp, memequalzero) | Value with int/float/NaN/±0 (equal:18-43), SSE8 with NaN in f32 (45-50), Item inline (53), [2]Value through runtime arrayequal (56), Nested (59-68), comparison with a zero literal (literal:63, 150) | — |
| Type metadata Equal (`ssa/abitype.go:146-179`; runtime structequal/arrayequal, `alg.go:293-392`) | Value as a map key with NaN (equal:88-93), Twelve/local as map keys, Item as a map key **without NaN** (equal:100-103), interface == of Value (iface:97-105) | **runtime `structequal` of a struct that holds a union whose float member holds NaN** (cheap-mismatch prepass, alg.go:293-331) — see F1 |
| Hash (`ssa/abitype.go` abiMapHasher 313-345; runtime typehashImpl alg.go:151-200) | typehash for Value (size 8), Twelve (12), local union (4), Item (struct recursion, no NaN), map[any] with Value/Twelve (no NaN) | typehash of a union holding NaN reached through struct recursion or `map[any]` (part of F1) |
| GC / pointer presence (`ssa/abi/type.go` HasPointers/PtrBytes; runtime allocZTyped by `Pointers()`) | pointer in a non-first member at offset 0: new, compiler map values, make slice, reflect.New/MakeSlice/Append/MakeMap, interface box (gc:186-276) | pointer inside a struct, array or nested-union member (same recursive predicate; non-blocking); union as a map key holding a pointer; chan buffers |
| Interface boxing (`ssa/interface.go` makeInterface, staticIfaceBox) | Value, Twelve, SSE8, Item, *Twelve, Big in a type switch (iface_b81c2e_test.go) | — |
| C ABI lowering (`internal/cabi/arch.go:129-239`) | ≤8 INT (Value, IntF, MixBox), ≤8 SSE (SSE8, Vec, InnerU), INT+SSE (Wide, SSEBox), INT+SSE f32 tail (Twelve), SSE+SSE (Vec16), SSE+INT (SseInt), INT+INT (Item, Outer), MEMORY (Big), stack overflow of args (9×SSE8, 8×IntF), returns of most of these, C writing through pointers (cabi_b81c2e_test.go) | an eightbyte whose only INTEGER member is a **pointer, bool or 8/16-bit int** (F2); a union **straddling an eightbyte boundary** inside a struct (F3); unions of 6 bytes (Mixed/Odd) or with bool (Flag) passed to C |
| reflect metadata, Field/Set (`runtime/internal/lib/reflect`) | Offset 0 for Value/Wide/Nested/Outer, Size/Align, FieldByName, SetFloat/SetInt/Set(ptr), non-addressable Field/Index, Interface (reflect_b81c2e_test.go) | promoted field of an embedded union through reflect (FieldByName("I") on Emb) |
| reflect.Value.Call through libffi (`call_bridge_ffi.go:47-145`) | SSE8, IntF + a multi-result, Wide, Big, Twelve, Item, SSEBox+MixBox, SseInt, Vec, Vec16, InnerU, Outer (reflcall_b81c2e_test.go) | the F2 member kinds; Value passed directly; 6-byte unions; reflect.MakeFunc (`makefunc_ffi.go`, same toFFIType but separate glue) (F4) |
| Generic code, local types | box[T], ident, equal, count, swap (generic); unions declared in a function and in a generic function (local) | — |

## 2. Findings

### F1. BLOCKING candidate (high). Runtime `structequal` of a struct holding a union with a NaN member
- **Type:** requirement no test checks ("two union values are equal iff memory contents are equal, with == and as map keys"; Go compares a struct field by field, so a union field is compared by bytes).
- **Why the path is separate:** on amd64 a struct with padding or a float field gets the runtime `structequal` as its Equal (`ssa/abitype.go:151-169`: the regular-memory helper is wasm-only, and `useScalarStructAlgorithm` rejects struct fields). `structequal` runs `structFieldsHaveCheapMismatch` first (`runtime/internal/runtime/alg.go:351-376`). `typeHasCheapMismatch` (alg.go:307-331) **recurses into any `abi.Struct` field by its fields**, so it does not use the union's own Equal. A union's f64/f32 member holding NaN gives `f64equal(NaN,NaN)=false`, so it is reported as a "mismatch" even when the bytes are equal.
- **Where tests stop:** `Item{Kind int32; V Value}` has padding at bytes 4-7, so `map[Item]` (equal_b81c2e_test.go:100-103) does go through runtime `structequal`, but only with keys a/b (I=5 / D=denormal 5), where the f64 compare agrees with the bytes. NaN is only tested on `map[Value]` (equal:88-93, the union's own Equal) and on `[2]Value` (equal:56, `arrayequal` → elem.Equal, which has no prepass). Interface == is only tested on a bare Value without NaN (iface:97-105). The `Item{1,a}` comparisons at equal:53 are compiled inline field by field (StructBinOp, ≤4 fields and ≤32 bytes), so they never reach the runtime.
- **Realistic wrong implementation that passes everything:** give the union memory equality (memequal through its Equal, plus TFlagRegularMemory for hashing), and fix compiler == by treating unions as memory. Leave `typeHasCheapMismatch` untouched. It still sees the union as `abi.Struct` and compares D with `f64equal`. All 25 tests pass. Then `m := map[Item]string{}; m[ni]="n"; m[ni]="m"` with `ni.V.D = NaN` gives len 2. `any(ni) == any(ni)` and `[2]Item{ni} == [2]Item{ni}` are false. The same happens for MixBox/SSEBox keys, or any `struct{ name string; v Value }` key. This is a natural thing to miss: the NaN map test on a bare Value is passed by fixing Equal and hash alone.
- **Second variant, same cell:** fix the hash for unions only in compiler `abiMapHasher` (special-case unions → `regularMemoryHash`) and leave `typehashImpl` iterating fields. That also passes `map[Value]` NaN, while `map[any]` holding a NaN Value, and `map[Item]` holding NaN, hash with `f64hash` (random for NaN).
- **Suggested test** (equal_b81c2e_test.go, TestUnionMapKeys / TestEqualityComparesBytes):
  ```go
  var ni Item
  ni.Kind = 7
  ni.V.D = math.Float64frombits(0x7ff8_0000_0000_0123)
  items[ni] = "n"; items[ni] = "m"
  if len(items) != 2 || items[ni] != "m" { ... }            // runtime structequal + typehash via struct
  if any(ni) != any(ni) { ... }                               // efaceeq → Item.Equal
  if [2]Item{ni, ni} != [2]Item{ni, ni} { ... }               // arrayequal → Item.Equal
  anyKeys := map[any]int{}; anyKeys[nan] = 1; anyKeys[nan] = 2 // typehash of a bare union via nilinterhash
  if len(anyKeys) != 1 { ... }
  ```
  You could add a MixBox key with `U.F` NaN (its own `F` must not be NaN).
- **Confidence:** high that the gap exists and that a plausible wrong implementation passes. **Unknown whether the reference handles it**: probe first (e.g. `work/probes/…` with the snippet above under the reference build). If the reference fails, this is a solution bug to fix before adding the test.

### F2. BLOCKING candidate (medium). C ABI and reflect.Call: an eightbyte whose only INTEGER member is a pointer, a bool or a small int
- **Type:** requirement no test checks ("calls to C functions … that receive or return a union" must match clang).
- **Cell:** in every union passed to C or through reflect.Call, the INTEGER class of an eightbyte comes from an `int32`/`int64` member (Value has `I int32` beside `P`; IntF, Twelve, MixBox int32; Wide, SseInt, DI int64). No union where the only INTEGER-class member next to floats is `*T`/`unsafe.Pointer`, `bool`, or an 8/16-bit int reaches C or libffi. Flag {bool,u32} and Mixed/Odd are never passed.
- **Realistic wrong implementation:** an eightbyte classifier over Go types written as `case *types.Basic: if IsFloat → SSE else if Info()&types.IsInteger != 0 → INTEGER` plus struct/array recursion. `types.IsInteger` excludes bool, and with no `*types.Pointer` case, `union{ D float64; P *byte }` and `union{ F float32; B bool }` come out as SSE. Clang gives INTEGER. In the runtime libffi classifier the same slip is listing `Int..Uintptr` but not `Bool`/`Pointer`/`UnsafePointer`. All current tests pass.
- **Suggested test:** add `//llgo:union type PtrD struct{ D float64; P *byte }` and `type BoolF struct{ F float32; B bool }` (and optionally `struct{ F [2]float32; H [4]uint16 }`) with C `double abi_ptrd_d(PtrD)`, `PtrD abi_ptrd_make(char*)`, `int abi_boolf_b(BoolF)`, plus the same signatures through `reflect.Value.Call`. Add them to `ref_layouts`.
- **Confidence:** medium. It depends on whether the solver classifies by Go types or by LLVM types (an LLVM-type classifier treats `ptr` as non-FP and is fine). It fits the "member kind that context never sees" pattern of r3/r4.

### F3. Candidate (medium-low). A union straddling an eightbyte boundary inside a struct passed to C or reflect.Call
- **Cell:** unions inside passed structs sit at offset 8 (Item.V, SSEBox.U) or at offset 4 with size 4 (MixBox.U). None straddles bytes 7|8. Example: `struct { int32 k; Twelve t }` (16 bytes; clang: eightbyte 0 = k + t.i/f[0] → INTEGER; eightbyte 1 = t.f[1], t.f[2] → SSE `<2 x float>`).
- **Realistic wrong implementation:** an LLVM representation of the union built per eightbyte *relative to the union's own start* (e.g. packed `<{i64, float}>` for Twelve). Alone it classifies right (abi_twelve_* pass), but embedded at offset 4, `registerParts`/`checkFieldAlignment` (`internal/cabi/arch.go:209-279`) either see an unaligned i64 (→ MEMORY) or lose t.f[2].
- **Suggested test:** `type KT struct{ K int32; T Twelve }` with C `float abi_kt_sum(KT)` / `KT abi_kt_make(...)`, the same through reflect.Call, and KT in `ref_layouts`.
- **Confidence:** medium-low. It depends on the representation; layout tests already rule out many naive representations.

### F4. NOT BLOCKING (low-medium). reflect.MakeFunc with union arguments and results
`makefunc_ffi.go` (bind1/bindn, makeFuncFFIArgs, storeMakeFuncFFIResult) shares `toFFIType`/`toFFISig` with Call, so a fix in `toFFIType` covers it. A solution that special-cases unions inside `callProvider` instead would leave MakeFunc broken. That is less natural, because `toFFIRetType` also goes through `toFFIType`. Cheap to add: `reflect.MakeFunc(reflect.TypeOf(scaleSSE8), …)` called directly with an SSE8 and an IntF.

### F5. NOT BLOCKING (low). Static-init cells left open
- Byte-array member set in a package-level literal (`Odd{C: [5]byte{1,2,3,4,5}}`) goes through `staticInitByteArray` → `ConstByteArray`. But LLVM already canonicalizes the tested `[3]uint16`/`[3]float32` constants to ConstantDataArray, so a serializer that handles those handles this.
- u64/uintptr member with the high bit set (`FloatBits{Bits: 0xffff_ffff_ffff_fff0}`): a wrong `Int64Val` path would hit `exact=false` and fall back to runtime init, which is still correct.
- A pointer to a static alloc at a nonzero offset inside a struct member (`union{ S struct{N int64; P *T}; F [2]float64 }{S: {P: &T{}}}`). A builder that composes `{memberType, pad}` handles it; a byte serializer must already handle pointers (pkgRef).
- Package-level `&Value{D: 1}` goes through the same recursive builder.

### F6. NOT BLOCKING (low-medium, design dependent). Plain struct whose underlying type is identical to a union's
`p.typs` and `structLayouts` are `typeutil.Map` (keyed by `types.Identical`, `ssa/package.go:124,146`). A solution that marks unions by the underlying `*types.Struct` through such a map would give `type plain struct{ I int32; D float64; P *byte }` (no directive) the union layout, or the reverse. Current tests have a local `Value` with *different* fields (local_b81c2e_test.go:48-55), so no identical twin. Suggested: declare a plain twin of Value in the package and check `unsafe.Sizeof == 24` and field offsets 0/8/16. Not in the description explicitly ("a struct without the directive keeps Go layout" is implied by base behavior).

### F7. NOT BLOCKING (low). Others
- `_` (blank) member as a size pad: equality/IsRegularMemory/static init skip `_` fields (`ssa/abi/type.go:292-301`, `static_init.go:1182`), but solutions route union equality to memequal anyway.
- Methods on union types and promoted fields via reflect on Emb: generic code paths.
- reflect.DeepEqual / Value.Equal / fmt on unions: not specified by the description.
- GC with a pointer nested in a struct/array member: same recursive `HasPointers`; only pointer presence matters with bdwgc (`aligned_alloc.go:50-55`). Compiler GC roots (`ssa/gcroot.go`) are wasm-only.

## 3. Checks on the new and existing tests

- `TestReflectCallWithStructAndUnionMembers` (reflcall_b81c2e_test.go:137-178): every expected value is exact in float32/float64. -2.5; S == {1.25, 1<<40} and F[1] bits 1<<40 (overlap at offset 8); {3, 4.5}; 15; {1,2,3,4}; 2+0.25-1 = 1.25; U.F {3,0.5} with F == 3; 5+0.75 = 5.75 (T.I in bytes 0-3, V[1].D in 8-15, no overlap). The argument types match the parameters (float32/int32/int64 given explicitly; untyped 1.25 is float64).
- The other reflect.Call and C ABI expectations were rechecked: abi_many_sse8 is a sum of half-integers (exact, same order as C), abi_many_intf = 204, twelveSum 8.75, boxSum 5.75, intFPlus `bits(1)+2`, 0.5.
- Assertions a correct implementation might fail: none found. Denormal float32 arithmetic in access:186-190 and equal:104-117 runs both sides at runtime in the same FP mode. NaN payload copies use plain loads and stores. `sizeOf[box[Odd]] == 8` matches C (Odd align 2, size 6).
- Flakiness: GC test (gc_b81c2e_test.go:227-276). Every payload with a finalizer stays reachable (appended copies, map, boxed, holders), and the expected finalizer count is 0, so late or asynchronous finalization cannot flip it. No timing or randomness elsewhere.

## 4. Not checked

- Nothing was run. In particular, whether the reference solution passes the tests suggested in F1–F3 is unknown, and F1 needs a probe before anything else.
- The reference solution (`solution.patch`) was not read, so its union representation (which decides F2/F3/F6 likelihood) is unknown.
- `ref.c` was compared with the test expectations by reading only. No clang output was checked.
- Non-amd64 targets, wasm paths (`regularMemoryEqual`, gc roots), and `test.sh` base mode.
- `cl/maplit.go` / `map_init.go` static map paths beyond `tryStaticMapInit` (keys must be constants, so union keys cannot be folded there).
