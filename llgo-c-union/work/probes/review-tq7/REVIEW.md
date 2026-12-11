# Test Quality review, round 7 (independent, from reading only)

Scope: `description.md`, the hidden tests under `work/sol/test/cunion_4f7a` and `work/sol/test.sh`, the clean repo `llgo/` at 03fc93dd.
Not read: `solution.patch` or any non-test change. Nothing was compiled or run. Every "passes" or "fails" below is reasoned from the code, not observed.

## 1. What the description promises

- Declaration: `//llgo:union` placed directly above `type X struct {...}`. Members can be integers, floats, bools, pointers, arrays, structs made of those, or other unions.
- Semantics: C layout (size, align, offsets, offset inside enclosing structs). Every member sits at offset 0, so writing one member and reading another gives the same bytes. "Its value should not change regardless of where that data type is used". A Go pointer in a member keeps its object alive.
- C ABI: C functions declared with `//go:linkname` that take or return a union, or a struct holding one.
- Equality: `==` and map keys compare the memory contents.

## 2. Recognition code paths in the clean repo

- `cl/import.go:1033` `ParsePkgSyntaxWithOptions` runs once per loaded package from the loader's preload hook (`internal/build/build.go:895-906`), before type checking. So imported packages are covered even on a build-cache hit.
- `cl/import.go:1142` `handleTypeDecl` reads only `decl.Doc` (GenDecl), rejects grouped blocks for cdecl, and registers field positions. Named fields use `name.Pos()`. Embedded fields use `embeddedStructFieldPos` (`cl/import.go:1181`), which handles Star, Selector, Index and IndexList.
- `ssa/native_layout.go:41` `nativeFields` recognizes a native struct only by `fields[0].Pos()`, or by `fields[0]` as a Var for programmatic structs. `types.Sizes.Offsetsof` gets only the field list (`ssa/type.go:115`).
- There are two caches keyed by `types.Identical`: `ssa/package.go:124` `typs` and `:146` `structLayouts`.
- The abi descriptor sets tflag, regular memory and equality from `ssa/abi/type.go:243-330`. Reflect's ffi types come from `toFFIType` (`runtime/internal/lib/reflect/call_bridge_ffi.go:41`), which Call and MakeFunc share.

## 3a. Recognition axis × form

| Axis | Form | Covered? |
|---|---|---|
| Directive spelling | `//llgo:union` | yes, everywhere |
| | `// llgo:union` (accepted by directive.Parse) | no. Not in the description, so not blocking |
| Placement | directive is the only doc line | yes (types_b81c2e.go:20 and others) |
| | prose before the directive in the same doc group | yes (types_b81c2e.go:11-13, 87-89, 156-158; gc_b81c2e_test.go:18-20) |
| | prose after the directive | no. gofmt moves directives to the end, so not blocking |
| | grouped `type ( ... )`, directive on the spec | no. Repo convention ignores spec docs, see finding N1 |
| Field syntax | one name per line | yes |
| | several names per line, `A, B int32`, in a union | **no**. Only plain structs Pt and GPair use it (types_b81c2e.go:96,154). Finding 4 |
| | blank `_` member | no (N5) |
| | tags, comments | no. No plausible mutant |
| Embedded member | `T` | yes (Emb types:90; access:177; cabi:193ff) |
| | `*T` | yes (PtrEmb types:159; access:197) |
| | `pkg.T` first and last | yes (QU, QLast decls:173,181; rq reflcall:320) |
| | `*pkg.T` | yes (QPU decls:190; rp reflcall:326) |
| | `G[T]` same package | yes (GenEmb types:168). **But `IndexExpr.Pos()` equals the identifier position, so this does not exercise any IndexExpr handling.** |
| | `pkg.G[T]`, `*pkg.G[T]`, `pkg.G[A, B]` | **no**. Finding 1 |
| Scope | package level | yes |
| | function local | yes (local:27) |
| | local inside a generic function, 2 instances | yes (local:13; local:63-70) |
| | other package (cabi, reflcall) | yes |
| | test file vs non-test file | yes (GCRef and rq in _test.go; types.go and decls.go non-test) |
| | imported union, defining package from the build cache | probably yes: plain cunion is built in the cabi run and reused in the reflcall run. Not verified |
| Type identity | named union | yes |
| | generic union type `type GU[T any] struct{...}` | **no**. Finding 2 |
| | defined type `type V2 Value`, alias `type A = Value` | **no**. Finding 3 |
| | same-named plain local type (different fields) | yes (local:48) |
| | plain struct with fields identical to a union, must stay plain | **no**. Finding 5 |

## 3b. Usage context × union property

| Context | Covered | Gaps |
|---|---|---|
| Size, align, offsets, nesting, arrays (clang reference) | layout:10-100, layout:102-146 | none |
| Write one member, read another; pointers; slices; compound assignment | access:28-321 | none |
| Package-level static literals (bool, 16-bit, struct at nonzero offset, embedded, pointer, GC pointer, 48-element table) | literal:11-126 | embedded `*T` or `G[T]` in a static literal. Low |
| Local literals | literal:128-157 | none |
| Generic code (ident, sizeOf, box[T], equal, map count, swap) | generic:36 | none |
| Interfaces (box, assert, ==, map[any], type switch, constant boxing) | iface:13 | methods on a union type, finding N6 |
| `==` and map keys (NaN, -0, aggregates, arrays, nested, local union) | equal:18-118; local:42-46 | NaN in a struct holding a union (N8); tail padding (N7) |
| GC (heap, map, slice, reflect.New, MakeSlice, Append, MakeMap, iface) | gc:109 | chan buffers and closures share the type descriptor. Low |
| reflect fields, Set, FieldByName, Interface | reflect:11-81 | Value.Equal and DeepEqual are not promised by the description |
| C ABI: INTEGER, SSE, mixed, MEMORY, small or odd sizes, bool, pointer, float-only struct members, nested, embedded incl. qualified or pointer, stack spill | cabi/* | embedded `pkg.G[T]` (finding 1). Callbacks and C globals are not in the description |
| reflect.Value.Call, many shapes | reflcall/* | reflect.MakeFunc (N9, same `toFFIType`) |

## 4. Findings

### 1. BLOCKING candidate (medium-high confidence). Recognition: embedded qualified generic instance, `cu.GPair[int32]`
- **Realistic wrong implementation:** the solution writes its own helper for the position of an embedded member and handles only `*ast.StarExpr` and `*ast.SelectorExpr`. It falls back to `expr.Pos()` for anything else. This is the same family as the r6 finding.
- **Why it passes today:** the only generic embedded member is `GPair[int32]` (types_b81c2e.go:168). Its `*ast.IndexExpr` has `Pos()` equal to the `GPair` identifier, which is the position go/types gives the field. So the fallback is right by accident, and no test reaches an IndexExpr or IndexListExpr whose X is a SelectorExpr.
- **What breaks:** a union whose first member is `cu.GPair[int32]` gets the position of `cu`, not of `GPair`. `nativeFields` (ssa/native_layout.go:47) then misses it, and the union is laid out as a 16-byte struct.
- **Suggested test:** in `cabi/decls_b81c2e.go` add `//llgo:union type QG struct { cu.GPair[int32]; D float64 }`, and also `*cu.GPair[int32]` with `N uintptr`.
  - Check size 8 and offsets 0, 0, plus `B` at 4.
  - Write D, then read A and B.
  - Pass and return it through C using the existing `GenEmb` C type (ref.c:34).
  - Optionally add a two-type-argument generic `G2[A, B any]` embedded as `cu.G2[int32, int32]` (IndexListExpr).
  - Add an `rg` twin in reflcall.

### 2. BLOCKING candidate (medium-low). Type identity: a generic union type `//llgo:union type GU[T any] struct { A T; B int64 }`
- **Realistic wrong implementation:** Sizes recognizes the union by position, which works for instances because substituted fields keep their positions. But SSA lowering, equality or ABI recognition is keyed by the declared `*types.Struct`, by its first `*types.Var` (the clean repo already has `nativeStructVars[fields[0]]`), or by the `*types.Named` pointer. Each instance `GU[float64]` has new Vars, a new Struct and a new Named. Size comes out right, but the LLVM type, `==`, the hash or the C ABI do not.
- **Partial coverage today:** local:13 (`pun` inside a generic function) catches a mutant keyed by Named pointer. It does not catch one keyed by Struct or Var, because `pun` does not mention T and so its struct is not substituted.
- **Scope is debatable:** the description says "structure type declaration" and does not mention generics. Check that the reference supports generic unions before adding a test.
- **Suggested test:** in layout, access, equality (NaN in a float64 instance) and C ABI with `GU[float64]` or `GU[int32]`.

### 3. Candidate (medium-low). Type identity: a defined type over a union, `type V2 Value`, and an alias, `type A = Value`
- **Realistic wrong implementation:** layout is keyed by field position, so V2 shares Value's struct and gets union layout. But equality, hash or ABI classification is keyed by type name, `pkg.Path()+"."+name`, copying the cdecl `SetNativeTypeDecl`/`typeCallConvs` pattern. V2 then compares field by field: a V2 holding a NaN in D is unequal to its copy, and a V2 map key holding a NaN is never found again.
- **Why the current tests miss it:** local:48 only catches a name-keyed *layout*.
- **Scope argument:** Go conversion `V2(v)` forces the same layout, and the description says the value should not change "regardless of where that data type is used".
- **Suggested test:** `type V2 Value`. Check that `V2(v).I` matches after `v.D = x`. Check that a NaN V2 equals its copy, and check a map key.

### 4. Candidate (low-medium). Recognition: several names per line in a union, `//llgo:union type P struct { A, B int32; D float64 }`
- **Realistic wrong implementation:** the solution registers only `field.Names[0]` per ast.Field, or counts members as `len(st.Fields.List)`. It then checks the last field, or all fields, when it recognizes the union.
- With the repo's first-field rule this is harmless, so it only bites with a stricter recognizer.
- **Suggested test:** `Offsetof(p.B) == 0`, size 8, write B and read D.

### 5. Candidate (low-medium, run against the reference first). Identity cache: a plain struct with exactly the fields of a union must stay plain
- Example: `type IntFPlain struct{ F float32; I int32 }`, or an anonymous `struct{F float32; I int32}`.
- **Realistic wrong implementation:** the union set is keyed by `typeutil.Map` or `types.Identical` on the underlying struct. Or, unintentionally, the existing `p.typs` cache (ssa/package.go:124) hands a union LLVM type to an identical anonymous struct.
- **Risk:** the reference may share this hazard, so the test could reject it.
- **Suggested test:** `unsafe.Sizeof(IntFPlain{}) == 8`, and `s.F` stays unchanged after `s.I` is written.

### Not blocking
- **N1. Grouped `type ( //llgo:union X struct{...} )`.** The description does not say. The repo reads only `decl.Doc` and rejects grouped cdecl, so a test would likely reject the reference.
- **N2. `// llgo:union` with a space, or prose after the directive.** Neither is in the description, and gofmt normalizes the second.
- **N3. Embedded member last for `*T` or `G[T]`.** Only `pkg.T` has a "last" case (QLast). Recognition uses the first field, so this only matters for an all-fields recognizer.
- **N4. Self-referential union via a pointer, `U struct{ Next *U; N int64 }`.** A mutant would need a recursive walk through pointer elements. Low.
- **N5. Blank `_` member.** Not among the listed member kinds. A mutant that skips `_` names would only fail when `_` comes first.
- **N6. Methods on a union type, or interface method dispatch.** No concrete mutant found, since the tflag code ORs flags. Low.
- **N7. Equality over tail padding (Odd, size 6, byte 5).** "Memory contents" is ambiguous here.
- **N8. NaN in a float field of a struct that holds a union** (`struct{F float64; U Value}`). A whole-struct memequal mutant would pass. The platform has not reported this in 3 rounds. Low.
- **N9. reflect.MakeFunc, channels, closures, go and defer with union arguments.** They share `toFFIType` and the type descriptor. No union-specific mutant found.
- **N10. C callbacks, C globals and variadic C functions.** None is in the description.

## 5. Checks on the new tests

All three new tests look correct and exact. I found no assertion that correct code could fail.

**TestEmbeddedPointerAndGenericMembers (access:197-237):**
- `Offsetof(pe.Pt)` is legal.
- `Offsetof(ge.B)` reaches B through a non-pointer embedded field, so 4 is correct.
- Promoted `pe.X` and `pe.Y` are only read after `pe.Pt` is set to a non-nil pointer, so there is no nil dereference.
- `pe.N = uintptr(q)` is only read back while q is held by a live local plus `KeepAlive`, so it is GC-safe.
- The little-endian expectations `5<<32|3` and the A/B split of `-2.75` are correct.

**TestQualifiedAndPointerEmbeddedMembers (cabi:293-347):**
- The `name[:6]=="sizeof"` check is fine: offset names start "offset".
- QLast D bits: l starts zero, so the upper half is 0. Correct.
- `abi_qu_i` and `abi_qu_make` use C `Emb`, which has the same layout as QU (ref.c:21, 417-424).
- `abi_qpu_*` use `PtrEmb` (ref.c:33, 426-434). `abi_qpu_make` sets all 8 bytes, so no memset is needed.
- `r.Y` is promoted through a non-nil pointer.
- p is kept alive.

**TestReflectCallWithEmbeddedQualifiedMembers (reflcall:341-361):**
- The rq and rp results come from Call, so `Interface()` is allowed on these unexported types.
- `rp.N` holds the address while p is kept alive.

**ref.c:** the new C types and functions match the Go declarations. `abi_qpu_x` dereferences a valid pointer.

## 6. Flakiness

- No map iteration, timing or goroutines.
- The GC test expects 0 finalizers. Every payload stays reachable until after the check (made, appended and m are used after GC), so correct code is deterministic.
- Wrong code may pass by luck under conservative stack scanning. That is a strength issue, not flakiness.
- Address-based assertions compare values computed in the same run.

## 7. Not checked

- I ran nothing: no reference results, no mutants, no compile.
- I did not check whether the reference supports findings 2, 3 and 5.
- I did not verify build-cache reuse between the cabi and reflcall runs.
- I did not read the rest of ref.c (about lines 120-330) beyond spot checks. Its earlier functions were reviewed in past rounds.
- I did not check `ffiWidenGoPointerStruct` or how the solution classifies unions in libffi.
