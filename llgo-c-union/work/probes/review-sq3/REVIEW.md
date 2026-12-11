# Solution Quality review (sq3): llgo `//llgo:union`

Inputs: `llgo-c-union/description.md`, `llgo-c-union/solution.patch`, worktree `llgo-c-union/work/sol` (pinned commit 03fc93dd + solution + tests). I did not read the hidden tests.

**Method: everything below comes from reading the code. Nothing was built or run, because Docker is not available.** Line numbers refer to the worktree.

Files touched by the solution: cl/import.go, cl/static_init.go, cl/union.go (new), runtime/abi/union.go (new), runtime/internal/lib/reflect/{call_bridge_ffi,ffi_abi_go,ffi_abi_llgo}.go, runtime/internal/runtime/alg.go, ssa/abi/{abi,type}.go, ssa/{abitype,datastruct,expr,memory,package,package_syntax,type,type_layout,union}.go (union.go is new), doc.

---

## Summary

| # | Severity | Where | One line |
|---|---|---|---|
| N1 | NOT BLOCKING (target-specific) | runtime/abi/union.go:45-66, ssa/union.go:183 | The non-SysV rule ("float-only union = HFA") is applied on every non-amd64 target. On riscv64 and wasm, clang never flattens unions, so C calls disagree with clang. |
| N2 | NOT BLOCKING (target-specific) | ssa/union.go:159-164, ssa/type.go:102-104,166-168 | Union layout uses Go alignments and ignores llgo's host/C layouts. On 32-bit ARM, alignof(int64/double) is 4 in llgo and 8 in clang, and HostLayout or `//llgo:type C` structs that contain a union lose host layout. |
| N3 | NOT BLOCKING | ssa/expr.go:1178-1188 + ssa/union.go:313-321, cl/union.go | Converting a plain struct to a union, or writing a multi-field union literal, keeps only the last field (`U(S{I: 7}).I == 0`). There is no diagnostic, although the doc says a literal "sets at most one field". |
| N4 | NOT BLOCKING | cl/union.go:83-108 | Member types are not validated. string, slice, interface, map, chan and func members are accepted silently, and the union is then treated as regular memory (string members are compared by header bytes). |
| N5 | NOT BLOCKING (perf, unions only) | runtime/internal/lib/reflect/call_bridge_ffi.go:142-190 | On every reflect.Call, the reflect side expands integer arrays into one leaf per element and builds all leaves before the size>16 early return. The compiler side merges integer arrays into one leaf. Duplicated logic that has diverged. |
| N6 | NOT BLOCKING | runtime/internal/lib/reflect/type.go:1268 (unchanged) vs ssa/expr.go:1178 | `reflect.Value.Convert` from a union to a plain struct with an identical field list panics ("cannot convert") because the field offsets differ, while the compiled `S(u)` works. |
| Q1-Q5 | code quality | see below | Duplicated helpers, double PtrBytes walk, a comment that says more than the code does, a lock taken on hot compile paths. |

No new BLOCKING finding for programs that **use no union**. Every shared-path change is gated on `packageSyntax.hasUnion` (an atomic load) or on `TFlagRegularMemory`. The alg.go change keeps the semantics and is no more expensive than the base (details under "Checked and fine").

**Still present (a)** is in my judgement BLOCKING-grade: it produces wrong `==` results and wrong printed or reflected values for a **plain** struct in any program that also declares a union with the same field list. See the next section.

---

## Still present from earlier review

- **(a) STILL PRESENT. I would treat it as BLOCKING.** In `ssa/abitype.go:573-587`, `abiExtendedFields` for a named type recurses into `t.Underlying()` and names the field table `TypeName(underlying)+"$fields"`. `structStr` (ssa/abi/type.go:161-182) gives the same string for a union and a plain struct with identical field names and types. `abiStructFields` (ssa/abitype.go:393-414) reuses the first global it finds with `VarOf(name)` and marks it `weak_odr` across packages, so one of the two types gets the other's offsets. Example:
  ```go
  //llgo:union
  type U struct{ I int32; D float64 }
  type S struct{ I int32; D float64 }
  func main() {
      _ = any(U{})                   // U's descriptor emitted first
      var a, b any = S{1, 2}, S{1, 3}
      println(a == b)                // expected false
      fmt.Println(reflect.TypeOf(S{}).Field(1).Offset) // expected 8
  }
  ```
  S has padding, so it is not regular memory. Its Equal is runtime `structequal`, which reads D at offset 0 from the shared table. That compares I plus the padding bytes, so the program prints `true` and `0`. If S's table is emitted first instead, union reflection reads D at offset 8, past the end of the 8-byte union, and gets garbage (for example from `fmt.Println(u)` through reflection). Map keys of type `any` hash S through `typehash` with the same wrong offsets. Suggested fix: in `abiExtendedFields` / `abiStructFields`, add a union marker (for example `"$union"`) to the field-table symbol name when `prog.IsUnion(t)`, or name it after the named type. Confidence: high that the symbol is shared. Medium on which descriptor wins in a given build.
- **(b) STILL PRESENT.** No diagnostic for `(*S)(&u)` or `(*U)(&s)` when U and S have identical underlying types. Go allows the conversion, and S is 16 bytes while U is 8, so writes through `*S` go past the union. There is no union check in cl/ or ssa/ for pointer conversions. Related reflect case: N6.
- **(c) STILL PRESENT.** `reflect.Value.Equal`, Struct case (runtime/internal/lib/reflect/value.go:491-499), still compares field by field. `reflect.DeepEqual` does the same. A union holding NaN in `D` compares unequal to itself through reflect, while `==` says equal. Also, with `union{F float64; I int32}`, +0 and -0 compare equal field by field (I covers only bytes 0-3) but unequal with `==`.
- **(d) STILL PRESENT.** `unionLayout` (ssa/union.go:106-119) calls `containsUnion` (a recursive walk that takes an RLock on every struct node) on every Sizeof, Alignof and Offsetsof. `unionMemberLayout` then recurses back into `unionLayout`, which walks again: O(n * depth) per query, with no cache. It is gated on `hasUnion`, but that flag is program-wide (one `packageSyntaxData` per Program, ssa/package.go:341). After one union is registered, every later size query in every package pays this cost. Compile time only; no effect on runtime.

---

## New findings (details)

### N1: Unions are treated as HFAs or flattened on targets where clang never does that (NOT BLOCKING, target-specific)
`UnionFloatUnits` with `sysv=false` (runtime/abi/union.go:54-67) marks every unit as floating point when all leaves are floats as wide as the alignment, with at most 4 units. `unionBody` (ssa/union.go:183) applies this on **every** non-amd64-SysV target, not only on arm64 and arm (hard-float), where the HFA rule is correct.
- **riscv64 LP64D:** `union U { double d; }` (or `{ float a; float b[2]; }`) gets the body `{double}` / `{[2 x float]}`. `TypeInfoRiscv64.GetTypeInfo` (internal/cabi/arch.go:505-540) then passes it in FPRs. Clang's RISC-V `detectFPCCEligibleStruct` rejects unions, so clang passes them in a0. A C function `double get(union U u)` therefore reads a0 while llgo put the value in fa0, and the result is garbage.
- **wasm:** `TypeInfoWasm` (internal/cabi/arch.go:466-469) passes one-element aggregates directly. `union { float f; int32_t i; }` → `{i32}` is passed as an i32 value, but clang's `isSingleElementStruct` returns null for a union with two members, so clang passes it indirectly. The signatures disagree.
- Suggested fix: apply the HFA rule only for arm64 and arm (hard-float). On other non-SysV targets, use integer units, or a one-unit opaque byte array so cabi falls back to the integer or indirect path. Keep `ffiUnionSysV` and its reflect counterpart in sync.
- Confidence: medium (based on clang ABI code I know; not run). Probably outside the grader's linux/amd64 and arm64 environment.

### N2: Union layout ignores C/host alignment (NOT BLOCKING, target-specific)
`unionMemberLayout` uses `p.Sizeof`/`p.Alignof`, which are Go sizes. On GOARCH=arm (32-bit), Go aligns int64 and float64 to 4, while clang (AAPCS) aligns them to 8. llgo already models this in `hostBasicLayouts` and `hostUsesNativeGoLayout()` (ssa/host_layout.go:186-189).
```go
//llgo:union
type U struct{ L int64; I int32 }
type S struct{ A int32; U U }
// clang armv7: sizeof(U)=8 alignof=8, offsetof(S,u)=8
// llgo:        alignof(U)=4, Offsetof(S.U)=4
```
Separately, `goSizeof`/`goAlignof` check `unionLayout` **before** `hostLayout` (ssa/type.go:102-107, 166-171). A `structs.HostLayout` struct that contains a union is therefore laid out with Go rules: `unionFieldsLayout` → `aggregateSourceLayout(..., padTail=true)`, including the trailing zero-size padding, which C does not add. Suggested fix: compute member layouts with `hostNestedLayout`/host basic layouts for unions (they model C types), and let `hostLayout` handle an enclosing HostLayout struct, querying union members through `unionLayout`. Confidence: medium-high on the code path; low that the grader tests arm32.

### N3: Struct-to-union conversion and multi-field literals keep only the last field (NOT BLOCKING)
`ChangeType` (ssa/expr.go:1178-1188) reads each field of the plain struct and calls `aggregateValue` → `unionValue` (ssa/union.go:313-321), which stores the fields in order at offset 0, so the last field wins:
```go
//llgo:union
type U struct{ I int32; D float64 }
type S struct{ I int32; D float64 }
println(U(S{I: 7}).I)   // prints 0: D (0.0) was stored after I
x := U{I: 7, D: 0}       // also legal; x.I == 0
```
The doc (doc/Type-Mapping...md) says "A composite literal sets at most one field", but this is not enforced (cl/union.go has no check, and the static path at cl/union.go:114 quietly falls back to runtime init). C rejects or warns about excess union initializers and initializes the first member for `{7}`. Suggested fix: report a compile error for union composite literals with more than one element, and either reject plain-struct ↔ union conversions or define them as byte copies of the common prefix. Confidence: high on the behaviour; whether the grader counts it as wrong is uncertain.

### N4: Union member types are not validated (NOT BLOCKING)
`registerUnion` (cl/union.go:83-108) only rejects aliases, generic types and non-struct types. A `string`, `[]T`, `interface`, `map`, `chan` or `func` member is accepted, while `IsRegularMemory` (ssa/abi/type.go:287-290) returns true for every union. The result is that `==` and map hashing compare string and slice headers by bytes, so two equal strings with different backing arrays compare unequal. The contract limits members to integers, floats, bool, pointers, arrays, structs and unions. Suggested fix: walk the field types in `registerUnion` after type checking (or in `toLLVMStructBody`) and report a clear error. Confidence: high.

### N5: The reflect-side union classifier is slow and diverges from the compiler side (NOT BLOCKING, unions only)
`toFFIUnionType` → `appendUnionLeaves` (call_bridge_ffi.go:142-190) adds one leaf per element of **every** array, including `[4096]byte`, and only then calls `UnionFloatUnits`, which returns nil at once for sysv with size > 16. This runs on every `reflect.Call` / `MakeFunc` call that takes the union, because `toFFIType` is not cached (callProvider builds the signature on every call). The compiler-side copy (ssa/union.go:222-225) already merges integer arrays into one leaf. Suggested fix: return early when `sysv && size > 16` or `!sysv && size/align > 4` before collecting leaves, and use the same integer-array merging. Confidence: high.

### N6: `reflect.Value.Convert` between a union and an identical plain struct panics (NOT BLOCKING)
`haveIdenticalUnderlyingType` compares `tf.Offset != vf.Offset` (reflect/type.go:1268), so `reflect.ValueOf(u).Convert(reflect.TypeOf(S{}))` panics and `CanConvert` returns false, although the compiled `S(u)` is accepted and works field by field. Combined with (a), when the two types share a field table the offsets do match, and `cvtDirect` → `typedmemmove(S, …)` copies 16 bytes out of an 8-byte union. Suggested fix: no reflect change is needed once (a) is fixed, but document it, or add a union-aware conversion op. Confidence: medium-high.

### Code quality (non-blocking)
- **Q1:** Two `appendUnionLeaves` (ssa/union.go:208, reflect/call_bridge_ffi.go:168) with different integer-array handling, plus `unionSysV` / `ffiUnionSysV`. The shared rule lives in runtime/abi, but leaf collection is duplicated.
- **Q2:** `PtrBytes` for a union (ssa/abi/type.go:428-433) calls `PtrBytes` on every field a second time after the first loop already did. It could take the max in the first loop.
- **Q3:** `unionFields` and `isUnionStruct` (ssa/union.go:49-65) are near duplicates. `structFieldList` duplicates the field-slice building in abitype.go:425 and host_layout.go:74.
- **Q4:** The ChangeType comment (ssa/expr.go:1179-1182), "a union built from fields stores them in order", describes the last-wins behaviour, which contradicts the doc's "sets at most one field" (see N3).
- **Q5:** `isUnionStruct` takes the package-syntax `RWMutex` RLock on every call from `IsRegularMemory`, `PtrBytes`, `toLLVMStructBody`, `Zero`, `getField`, `FieldAddr`, `aggregateValue` and `ChangeType` once any union exists. That means shared-cache-line contention during parallel lowering. It could instead store an immutable set after preload, or a per-`*types.Struct` cache.
- `unionField` / `unionValue` / `reinterpretUnion` each create an entry-block alloca plus a memset for every field read or build on a union *value*. LLVM SROA should clean this up, but every read of a large union value (above MaxStackVarSize) becomes a heap allocation (memory.go:207-209).

---

## Checked and found fine (by reading)

**No-union regression audit.** For each shared change I checked the effect on programs that declare no union:
- **cl/import.go:** `handleUnionDecls` → `mentionsUnion` runs a substring scan of the comments. The AST walk happens only when the directive text appears.
- **cl/static_init.go:** one `IsUnion` check (atomic `hasUnion` load, false).
- **ssa/type.go:** `goAlignof`/`goSizeof`/`Offsetsof` return early on `!hasUnion`. `OffsetOf` adds `isUnion` (kind check plus atomic).
- **ssa/type_layout.go:** `layoutSizes()` is a pure refactor with the same behaviour. The `isUnionStruct` check is atomic.
- **ssa/datastruct.go, memory.go, expr.go:** `FieldAddr`, `getField`, `aggregateValue`, `Zero`, `ChangeType` and `StructBinOp` get compile-time-only checks. The emitted IR for non-union code is unchanged; the `StructBinOp` condition reduces to the original when `isUnionStruct` is false.
- **ssa/abi/type.go:** `IsRegularMemory` and `PtrBytes` call `IsUnion`, which returns false after one atomic load. Same values as before.
- **ssa/abitype.go:152:** an extra `IsUnion` check. Equality function choice is unchanged for non-unions.
- **runtime alg.go `typeHasCheapMismatch`:** for `TFlagRegularMemory` structs it now calls one `memequal` instead of recursing per field. Semantics are the same, because regular memory means no padding, no floats and no blank fields. Cost is equal or lower: the base recursed into arrays with one indirect `Equal` call per element. The full comparison afterwards is unchanged.
- **reflect `toFFIStructType`:** adds an `isUnionStruct` field scan (O(fields), no allocation) per struct argument per reflect.Call. Negligible next to the existing per-call ffi allocations.

**Union semantics on amd64 and arm64:**
- **Layout:** size is the largest member rounded up to the largest alignment. Field offsets are 0, nested in structs and arrays, and the checker uses these values for constant `unsafe.Sizeof/Alignof/Offsetof`.
- **LLVM body:** the body size and alignment match the Go layout (units are as wide as the alignment).
- **Member access:** reads and writes work directly, through `&u.F` (FieldAddr returns the base pointer), and on union *values* (`unionField`).
- **Zero value and static init:** `ConstNull` for the zero value. Package-level literals and large array literals fold into bytes (`encodeStaticInit`/`ConstUnion`), with a runtime fallback for pointers or for more than one member.
- **Equality and hashing:** `==` uses `memequal`/`memequalzero`. Interfaces use `regularMemoryEqual`. Map keys use typehash → `TFlagRegularMemory` → `memhash`. Unions nested in non-regular structs and arrays use `structequal`'s cheap pre-check `memequal` plus the union's regular Equal. `useScalarStructAlgorithm` excludes unions.
- **GC:** `PtrBytes` is the max over members and `HasPointers` covers all members, so allocations that hold a union with a pointer are scanned. GCData is nil (conservative GC).
- **Generics:** fine with `InstantiateGenerics`. Field positions survive substitution and `cvtStruct` (type_cvt.go:456-470 keeps `f.Pos()`).
- **Local types:** `ast.Inspect` walks into function bodies. Embedded fields use `embeddedStructFieldPos`.
- **SysV per-eightbyte classification:** a unit never straddles an eightbyte, and per-unit float/int marks merge in cabi as clang merges them. I checked these unions: `{double; float[2]}`, `{float; int}`, `{float[2]; int}`, `{float[4]; int}`, `{struct{double; int64}; double[2]}`, `{float[3]}`. The arm64 HFA rule matches clang for `{float; float[2]}`, `{double; float}`, `{complex64; float[2]}`. The reflect libffi description matches the compiler body.
- **Converting a union to a plain struct:** done field by field, so there is no over-read. The earlier blocking report is fixed. Union ↔ union conversions reinterpret the value.

## Not checked
- Anything at run time: Docker was unavailable and nothing was built or executed. Severity and confidence come from reading only.
- wasm precise GC roots (`gcroot.go`, `gcroot_stack.go`, `wasm_abi_shape.go`) and Memory32 wide pointer storage of pointers inside unions.
- Windows x64, Windows arm64 and 386 cabi handling of union bodies such as `{double}` (whether MSVC classification is purely size-based).
- Debug info (DWARF uses `TagStructType` for unions; cosmetic).
- `hash/maphash.Comparable` and `internal/fmtsort` behaviour on unions (reflect field walking).
- Big-endian targets (the code paths use `ByteOrder`; no BE target was traced).
- Whether the go/packages preload hook always runs before the package is type-checked. The solution relies on the same mechanism as the existing `SetNativeStructFields`.
