# Test Quality review, round 6 (llgo-c-union)

This review comes from reading only. Nothing was run, and `solution.patch` was not read.
Inputs: `description.md`, `work/sol/test/cunion_4f7a/**`, `work/sol/test.sh`, and the clean repo `llgo/` at 03fc93dd.

## 1. Contexts with their own code path

| # | Context | Repo code | What a union solution must change |
|---|---|---|---|
| A | Layout (go/types Sizes, unsafe.*) | `ssa/abi/type.go:443` Size, Sizes.Offsetsof | size, align, offsets 0 |
| B | LLVM type and field access | `ssa/type.go:470-570`, `ssa/datastruct.go:63` (extractvalue by Go index) | storage type, Field/FieldAddr |
| C | Static init | `cl/static_init.go:1145-1220` (struct/array/byte-array/pointer/slice), `:1276` leaf kinds, `:963` static map slices | build a union constant |
| D | Compiled `==` | `ssa/expr.go:877` StructBinOp (field-wise when not regular or ≤4 fields/≤32 B), `:983` arrayBinOp, `:1000` callArrayEqual (memequal or runtime arrayequal) | byte compare |
| E | Type-metadata eq/hash | `ssa/abitype.go:147-185` (EqualName, scalarStructEqual), `:313` abiMapHasher, `ssa/abi/type.go:268` IsRegularMemory → TFlagRegularMemory | regular memory / custom eq |
| F | Runtime eq/hash | `runtime/internal/runtime/alg.go:151` typehashImpl, `:351` structequal + **`:293-331` structFieldsHaveCheapMismatch / typeHasCheapMismatch**, `:380` arrayequal, `z_face.go:530` EfaceEqual | union must not be compared field by field anywhere |
| G | GC | `ssa/abi/type.go:375` HasPointers, `:392` PtrBytes, bdwgc (`z_gc.go`) | pointer presence |
| H | Interface boxing | `ssa/abitype.go:68` directIfaceType | boxing representation |
| I | C ABI | `internal/cabi/arch.go:129-206` (works on the LLVM type), `arch_sysv_registers.go` | eightbyte classes of overlapping members |
| J | reflect metadata, Field/Set | `runtime/internal/lib/reflect/value.go`, type.go | offsets 0 |
| K | reflect.Call / MakeFunc | `call_bridge_ffi.go:47-120` toFFITypeIn/toFFIStructType, `:178` callProvider; `makefunc_ffi.go:18,108` (same toFFISig) | libffi description of a union |
| L | reflect.Value.Equal / DeepEqual | `value.go:491-499` (per-field), deepequal.go | not required (see N4) |
| M | Generics / type identity | `ssa/package.go:124` `typs typeutil.Map`, `:146` `structLayouts typeutil.Map`, `ssa/type_cvt.go:177` name-keyed directives | union-ness per declaration |

## 2. Coverage table (context × property)

✓ = covered (file:line), ✗ = not covered.

| Context | Property | Status |
|---|---|---|
| A Layout | sizes 3,4,6,8,12,16,24,32; align 1,2,4,8; offsets 1,2,4,8 inside structs; arrays of unions | ✓ layout_b81c2e_test.go:10-96 (clang reference) |
| A Layout | sizes 1 and 2 | ✗ (low: same code as size 3 and 6) |
| B Access | write one member, read another; by value / pointer / in struct / slice / array; float view after int write | ✓ access_b81c2e_test.go:168-335 |
| C Static init | float64, float32, int32, pointer, uint8, [3]uint16, int16, int64, bool, struct at nonzero offset, union in union, embedded, slice, [48]Item | ✓ literal_b81c2e_test.go:143-173 |
| C Static init | uint64/uintptr/int8 member | ✗ (same `IntVal` branch, static_init.go:1291-1299) |
| C Static init | `[N]byte` member (ConstByteArray, static_init.go:1197) | ✗ (low, see N6) |
| C Static init | global `&Value{...}` (buildStaticPointerValue :1223), `map[string][]Union` (:963) | ✗ (low: same recursive builder) |
| D Compiled == | union directly, NaN / ±0 / equal bytes from different members | ✓ equal_b81c2e_test.go:18-51 |
| D Compiled == | struct holding union (field-wise) | ✓ equal:53 (no NaN, but the field compare uses the same union BinOp as equal:37) |
| D Compiled == | `[2]Value` with NaN | ✓ equal:56 |
| D Compiled == | **`[2]Item` (array of padded structs holding a union) with NaN** → runtime structequal | **✗** (F1) |
| E/F Runtime | map[Value] incl. NaN key, delete | ✓ equal:71-98 |
| E/F Runtime | map[Item], map[Twelve], map[any](Value, Twelve), any== | ✓ equal:100-117, iface_b81c2e_test.go:97-109 (none with NaN) |
| E/F Runtime | **map[Item] / any(Item)== / [N]Item== with NaN in the union** | **✗** (F1) |
| G GC | pointer not the first member; heap, map value, slice, reflect.New/MakeSlice/Append/MakeMap, boxed; package-level | ✓ gc_b81c2e_test.go:185-276, literal:158-159 |
| H Interface | Value, SSE8, Item, *Twelve, Big (type switch), Twelve | ✓ iface:86-132 |
| H Interface | union whose only member is pointer-shaped (direct iface) | ✗ (low, N3) |
| I C ABI args | every declared union and struct holding a union (Value…KTwelve, Item, SSEBox, MixBox, Outer) | ✓ cabi_b81c2e_test.go:186-457 |
| I C ABI returns | all except MixBox and Outer | ✗ for MixBox/Outer returns (low: same GetTypeInfo) |
| I C ABI | stack spill: 4-byte INTEGER (8×IntF), 8-byte SSE (9×SSE8) | ✓ cabi:213-219, 233-241 |
| I C ABI | 2-register union when only one register is free; 9–15-byte union with a partial INTEGER second eightbyte (e.g. Rec, 10 B) | ✗ (low, N5) |
| J reflect meta | Field offsets (Value, Wide, Nested, Outer), Size/Align, Field/Set/Index, FieldByName, non-addressable | ✓ reflect_b81c2e_test.go:10-81 |
| K reflect.Call | every declared union as an argument; most as results; two results | ✓ reflcall_b81c2e_test.go:52-314 |
| K reflect.MakeFunc / Method().Call | unions | ✗ (low, N2) |
| L Value.Equal/DeepEqual | NaN/±0 | ✗ (not required, N4) |
| M Generics | union values in generic funcs, box[T], count[K], local union in a generic func (2 instantiations) | ✓ generic_b81c2e_test.go:36-73, local_b81c2e_test.go:300-355 |
| M Generics | **generic union type** `//llgo:union type GU[T any] struct{A T; B int64}` | ✗ (F2) |
| M Identity | local plain struct named like a package union | ✓ local:336-345 |
| M Identity | **plain struct with the same field list as a union** | ✗ (F3) |
| M Identity | defined type over a union (`type V2 Value`) | ✗ (not specified, N7) |
| O Misc | chan/select, closures, go/defer args, method values/receivers, debug info | ✗ (generic paths, N8) |

## 3. Findings

### F1. BLOCKING candidate: NaN union inside a padded struct, compared through runtime `structequal`
- **Type:** a requirement no test checks ("equal … with == and as map keys … if and only if their memory contents are equal").
- **Path:** `runtime/internal/runtime/alg.go:351-377` structequal first calls `structFieldsHaveCheapMismatch` (`:293`). For a field of Kind Struct, `typeHasCheapMismatch` (`:317-318`) recurses into the field's own members and calls each member type's `Equal`. A union is Kind Struct, so for `Item{V: Value{D: NaN}}` it calls `f64equal(NaN, NaN)` on `V.D`. That returns false, a "cheap mismatch" is reported, and the union's byte-wise Equal is never reached.
- **When it runs:** `Item` has padding (Kind is int32, V is at offset 8), so it is not regular memory. `useScalarStructAlgorithm(Item)` is false because the V field is a struct (`ssa/abitype.go:252-258`). So `Item.Equal` is the runtime structequal. It runs for:
  - compiled `[2]Item == [2]Item`: `CanInlineArrayEqual` is false (the element is not basic), and `callArrayEqual` calls runtime arrayequal, which calls Item.Equal (`ssa/expr.go:950-1025`). This is the `==` operator named in the description.
  - `any(it1) == any(it2)` (`z_face.go:544`).
  - map[Item] lookup and assign.
- **Realistic implementation that passes:** make unions regular memory (or install memequal/memhash for them) and change nothing in `alg.go`. Every current test passes:
  - equal:53 compares `Item` with compiled field-wise code (`ssa/expr.go:889-901`).
  - equal:56 uses `[2]Value`, whose element Equal is the union's own.
  - map[Item] (equal:100) holds no NaN.
  - But `[2]Item{{1, nanV}} == copy` is false, and `m[Item{1, nanV}]` is never found again (two `m[k] = …` calls create two entries).
- **Why the platform may consider it covered:** it models union equality as one per-type function (the union's Equal / TFlagRegularMemory), already exercised with NaN through map[Value] (equal:88-94) and `[2]Value` (equal:56). Struct and array equality look like plain composition of that function. The `typeHasCheapMismatch` pre-pass, which bypasses the union's Equal, is easy to miss. That would explain why five rounds never reported it, even though it is a real gap.
- **Suggested test** (equal_b81c2e_test.go):
  ```go
  var nv Value
  nv.D = math.Float64frombits(0x7ff8_0000_0000_0123)
  it := Item{Kind: 1, V: nv}
  arr := [2]Item{it, {2, a}}; arr2 := arr
  if arr != arr2 { t.Error("[2]Item with a NaN union differs from its copy") }
  if any(it) != any(it) { t.Error("interface holding Item with a NaN union differs from itself") }
  mi := map[Item]int{}; mi[it] = 1; mi[it] = 2
  if len(mi) != 1 || mi[it] != 2 { t.Errorf("map[Item] with a NaN union: len %d", len(mi)) }
  ```
- **Caveat:** first confirm with a probe that the reference solution passes this. If it does not, the reference has the same bug and needs `typeHasCheapMismatch` to stop at unions or at regular-memory types (e.g. `if t.TFlag&abi.TFlagRegularMemory != 0 { return !t.Equal(p, q) }` before the Kind switch). Then it must be re-verified.
- **Confidence:** high that the gap exists and that the wrong implementation passes. Medium that the platform will flag it.

### F2. BLOCKING candidate (medium-low): generic union type
- **Type:** a requirement no test checks. The directive goes on "the structure type declaration", and a generic declaration is one.
- **Realistic implementation:** `Sizes.Offsetsof(fields []*types.Var)` receives only the field list, so a solution recognises a union by the identity of its field `*types.Var`s (or its `*types.Struct`). When `GU[float64]` is instantiated, go/types substitutes the fields with new Vars (`Var.Origin()` gives back the original), so the instance is laid out as a plain struct. Nothing catches this:
  - `localUnionInGeneric` (local:300) declares a union *inside* a generic function whose fields don't mention T, so its field Vars are not substituted.
  - No test declares `type X[T any] struct` with `//llgo:union`.
- **Suggested test:**
  ```go
  //llgo:union
  type GU[T any] struct{ A T; B int64 }
  ```
  Check `unsafe.Sizeof(GU[float64]{}) == 8` and `GU[int32]` size 8, offsets 0, and that writing A reads back through B, against clang `union{double a; int64_t b;}`.
- **Confidence:** medium that it is a plausible mutant. Low to medium on fairness, since generics are not mentioned and a grader could call this underspecified.

### F3. Candidate (low-medium): plain struct with the same field list as a union
- **Type:** a requirement no test checks. Only the declaration with the directive is a union.
- **Realistic implementation:** union-ness is stored or looked up through `typeutil.Map` or `types.Identical`, as the repo's own caches are: `ssa/package.go:124` `typs`, `:146` `structLayouts`. Then `type plainIntF struct{F float32; I int32}`, or an anonymous `struct{F float32; I int32}`, gets the union layout (size 4), or the union gets the struct layout, depending on which is converted first.
  - local:336-345 covers only a *differently shaped* struct with the same *name*.
- **Suggested test:** declare `type plainIntF struct{F float32; I int32}` next to `IntF` and check size 8, offset of I 4, and write F then read I == 0. Also check an anonymous `struct{F float32; I int32}` value.
- **Confidence:** medium-low.

## 4. Not blocking

- **N1.** Runtime hash of a union nested in a key: `typehashImpl` (alg.go:186-194) recurses into union members only if TFlagRegularMemory is not set. That fails only for a solution that also gives map[Value] a special-cased compile-time hasher. Unlikely, and the F1 test (map[Item] with NaN) catches it anyway.
- **N2.** reflect.MakeFunc / Method().Call with unions: `makefunc_ffi.go:18` uses the same `toFFISig` → `toFFITypeIn`. Nested unions in structs (KTwelve, Item, SSEBox, MixBox are tested through reflect) force the fix into `toFFIStructType`/`toFFITypeIn`, so MakeFunc gets it for free. A solution that patches only `callProvider` would fail the nested cases already.
- **N3.** A union with one pointer member is direct-iface (`abitype.go:80-81`; EfaceEqual compares data words, `z_face.go:541`). A one-member union is degenerate. It fails only if the storage type is not a pointer. Low.
- **N4.** `reflect.Value.Equal` and `DeepEqual` are per-field by their own documentation ("for arrays and structs Equal will compare each element"). The description names only `==` and map keys, so a test would be arguable either way.
- **N5.** C ABI register exhaustion with 2-register unions, a partial INTEGER second eightbyte, and MixBox/Outer as return values: the classification is already tested per union. Register counting (`arch_sysv_registers.go:20-50`) and coercion sizing (`arch.go:170-180`) are generic code driven by Type1/Type2.
- **N6.** A `[N]byte` member in a package-level literal: LLVM also folds `[3 x i16]` and `[3 x float]` constant arrays into ConstantDataArray, so pkgMixed (literal:155) and pkgWide (:152) already exercise the same constant form.
- **N7.** `type V2 Value` (a defined type whose underlying struct is a union's): the description doesn't say whether V2 is a union. Not fair to test.
- **N8.** chan/select, closure capture, go/defer arguments, method values and value receivers: these copy through the union's LLVM type and size, which the tests already pin down. Debug info (`ssa/di.go`) is not observable through program output.
- **N9.** PtrBytes takes the *last* pointer field (`ssa/abi/type.go:410-421`), which can under-count for unions. bdwgc scans whole objects conservatively and allocation only uses HasPointers, so there is no observable failure.

## 5. Checks on the newest tests (step 4)

`TestCCallsWithSmallAndOddUnions` (cabi:359-457), `TestReflectCallWithSmallAndOddUnions` (reflcall:240-314) and the new functions in `_wrap/ref.c:309-409`:
- Every expected value was recomputed by hand and is correct and exact:
  - sums: 0x130, 1281, 997, 6, 5.75
  - `Odd{S:-2}` → C = [0xfe 0xff 0 0 0]
  - `Flag`/`BoolF` with true → N == 1, F bits == 1 (the C maker memsets, and Go zero-initialises the local)
  - `Emb` I == low 32 bits of the double
  - `PtrD` D bits == pointer value (a bit reinterpretation with no FP operation)
  - `KTwelve` T.F == {0, 1.5, -1}
- **Bool representation:** Go true is stored as byte 1 and clang's `_Bool` true is 1. The tests rely only on that.
- **Padding bytes:** never compared (Odd byte 5, NestedPair bytes 1-3).
- **Float operations on bit patterns:** none, except `Twelve.F[0] *= 2` on a denormal (access:311). That is exact and the expected value is computed the same way.
- I found no assertion that a correct implementation could fail.

## 6. Flakiness
- GC test: every finalizable payload stays reachable, so a correct runtime cannot finalize any of them. Finalizer timing can't make it flaky.
- No map iteration order or timing dependence. The NaN key behaviour is deterministic under a correct implementation.
- The suite was reported 0-flaky over 2 repeats. Nothing found that contradicts that.

## 7. Not checked
- Nothing was run. The claims about the F1 mutant come from reading `alg.go`, `expr.go` and `abitype.go`.
- I did not read the reference solution, so I don't know whether it handles F1 or F2. Run a probe before adding either test.
- Not verified: go/ssa substitution of local types in generic functions (the basis for the F2 vs local:300 distinction); go/types `Var.Origin` behaviour on instantiation; LLVM folding of constant arrays (N6).
- Not reviewed: `ssa/di.go`, `reflect/select.go`, channel runtime, `cl/escape.go`, `defer_*`, the wasm/386/arm64 paths (tests are amd64/linux only).
