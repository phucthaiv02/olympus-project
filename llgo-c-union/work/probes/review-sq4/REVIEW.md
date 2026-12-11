# Solution Quality review (sq4): llgo `//llgo:union`, version with the unionTyps / TFlagUnion fix

## Scope

- Read: `description.md` (the contract) and the full `solution.patch` (21 files). Read the callers and context in the worktree `work/sol`: `ssa/type.go` (rawType, Sizeof/Alignof/Offsetsof, extraSize), `ssa/abi/abi.go` (TypeName/StructName/structHash), `ssa/abi/type.go` (TFlag, IsRegularMemory, HasPointers, PtrBytes, structStr), `ssa/abitype.go` (abiStructFields, abiExtendedFields, equal selection), `ssa/host_layout.go`, `ssa/native_layout.go`, `ssa/type_cvt.go` (cvtStruct keeps field positions), `runtime/internal/runtime/alg.go`, `runtime/abi/type.go`, `internal/build/fmtspecialize/source.go` (selectField uses the package sizes), `internal/build/frontend_types.go`, `internal/frontcache`, `internal/goescape/ssa.go` (field-insensitive flows). I did not read test.patch or the hidden tests.
- Previous review read for history only: `work/probes/review-sq3/REVIEW.md`.
- Table: `work/probes/review-sq4/table.md`. 15 probe programs, about 150 checked values, each in `work/probes/review-sq4/<name>/` with `main.go` (plus C files) and `out.txt`. Expected values come from clang-22 (the `cabi/_ref/ref.c` reference program) and gc `go run` (plain-struct baseline).
- Not checked: non-amd64 targets (arm64, arm32, riscv64, wasm, windows). The container is x86_64 only, so sq3 N1/N2 were not re-tested. Also not checked: `llgo build -dce` / global DCE builds, c-archive/c-shared build modes, `-race`/coverage, encoding/binary and its build-time specializer, the wasm reflect bridge.
- Time spent: about 75 minutes. Most of it went to builds (30-90 s each, and one fresh-cache build of about 6 minutes for the frontend-cache probe).

## Verdict

**No BLOCKING finding in this version.** I probed every axis the brief listed and could not reproduce wrong output, a crash or a compile failure in any context the prompt promises:
- identity: union vs. identical plain or anonymous struct, both declaration orders, same package and across packages, generics, local types, generic-local unions;
- C ABI: alignments 1, 2, 4 and 8, odd sizes, eightbyte-straddling and mixed members, unions inside structs at offsets 1, 2, 4 and 8;
- reflect.Call and MakeFunc against the C ABI;
- embedded member spellings;
- GC and escape analysis;
- static init;
- the frontend type cache.

The platform's blocking finding (a plain struct with the same fields getting union storage) is fixed: see "Status" below.

## Findings

### NB1 (NON-BLOCKING, latent): `unionTyps` keys a type by the position of its first field, which is not a type identity
- Where: `ssa/type.go:404-411`
  ```go
  pos := st.Field(0).Pos()
  if t := p.unionTyps[pos]; t != nil { return t }
  ```
- Why it matters: different `*types.Struct` values can share a first-field position. The case that exists today is a union declared inside a generic function whose members depend on T: go/ssa substitutes the struct for each instance and keeps the field positions. When `rawType` is called on two such raw structs, the second instance gets the first instance's LLVM type and size.
- Probe: `gen/main.go`, with `f[int8]`, `f[[4]float64]`, `f[int64]` and `f[int16]` over `type U struct{ A T; B int32 }`. Every size, field read and reflect size is correct (4/32/8/4 = clang). The bad path is not reached: named types go through `typs`, and `rawType(<raw union struct>)` is only called from the SIMD and native-storage paths (`ssa/storage.go:278,399`, `ssa/memory.go:67`, `ssa/datastruct.go:68`). So this is a fragility in the fix, not an observed failure.
- Suggested change: key the cache by the `*types.Struct` pointer, or keep a small per-position list checked with `types.Identical`. Either keeps unions apart from plain structs without merging non-identical unions.

### NB2 (NON-BLOCKING, quality): every field position of a union is registered, but only the first is ever consulted
- `cl/union.go:96-106` appends the position of every field (named and embedded) to `SetUnionFields`.
- `ssa/union.go:50-56` `isUnionField(first)`, `unionFields(fields)` and `isUnionStruct(st)` all look up only field 0.
- The other entries are dead data. They also make `isUnionField` answer true for the 2nd or 3rd field of a union, which contradicts its doc comment ("reports whether first is the first field of a union").
- Suggested change: register only the first field's position, or rename the map and helper to say "member of a union".

### NB3 (NON-BLOCKING, quality): small duplications
- `ssa/abi/type.go:431-436`: the union branch of `PtrBytes` calls `PtrBytes` again on every field, right after the generic loop above has computed the same values. Fold the max into the first loop.
- `ssa/union.go:176` and `ssa/type_layout.go:89`: `p.layoutSizes()` is called for its side effect and its return value is dropped, although the helper is documented as "returns the sizes". Either name it `ensureLayoutSizes()` or use the result.
- (Already reported in sq3 N5, still true:) the compiler (`ssa/union.go appendUnionLeaves`) and reflect (`call_bridge_ffi.go appendUnionLeaves`) each implement leaf collection separately. Integer arrays are merged on one side and expanded on the other. The results agree in every case I probed (`refl`: reflect.Call of C and Go functions with 5 union arguments and multi-union returns, MakeFunc, all equal to direct calls and to clang).

### Not a finding, noted for completeness
- `misc`: `type SZ struct{ U U4; Z [0]int32 }` has size 8 under llgo, while clang's `struct { union{float;int} u; int z[0]; }` is 4. A plain `struct{ A int32; Z [0]int32 }` is also 8 under llgo and under gc. This is llgo's existing Go-struct rule (padding after a trailing zero-size field), unchanged by the solution, so I do not count it against the union feature.

## Status of the fixed classes

| Class | Probe | Result |
|---|---|---|
| Plain unmarked struct with the union's fields gets union storage (platform blocker) | `ident` (anonymous `struct{I int32; D float64; P *byte}` used through `*`, `[]`, `[3]`, map key, chan, closure, `**`, generic `box[T]`, before and after the union's uses; named `S` with the same fields; `reflect.TypeOf(a) == reflect.TypeOf(struct{...}{})`), `xpkg` (union declared before the plain struct in package pb; anonymous struct across packages; `map[any]` mixing all of them), `sq4/order` | FIXED. Plain: size 24, reflect 24, offset of D 8, values as gc. Union: 8/8. |
| `$fields` / type descriptor symbol shared between a union and a plain struct (sq3 "a") | `xpkg` (pb.S reflect Field(2).Offset = 16, pb.U = 0; `==` on anonymous structs through `any`) | FIXED by the `"union"` tag in `structHash` (`ssa/abi/abi.go:421-427`). |
| NaN in a struct holding a union, through interfaces and map keys | `eq` (arrays, generic `Pair[U]`, `struct{F float64; U U6}`, maps, `any` ==) | FIXED. All true, maps hold 1 entry. |
| C ABI of a union at an offset that is not a multiple of 8 | `cabi` (S1 at offset 1, S2 at 2, S3/S4 at 4, S6 at 8; arguments and returns) | FIXED. Identical to clang, hash for hash. |
| Value conversion S(u) between a union and an identical plain struct | `ident` (`toAnon(u)` gives `0 1.5`, as expected from the bytes of 1.5) | FIXED for union to struct. |

## Status of the older items the platform never flagged

| Item | Probe | Result |
|---|---|---|
| `(*S)(&u)` writes past the union | `embed`: `type Big struct{ U US; Next int64 }`, `(*S)(&big.U).D = 1` | STILL PRESENT. `big.Next` becomes 4607182418800017408 (the bits of 1.0). There is no diagnostic. |
| `reflect.Value.Equal` compares field by field | `refl`: `U6{D: NaN}` gives `==` true but `Value.Equal` false. `U4{F: -0}` vs `U4{F: 0}` gives `==` false but `Value.Equal` true | STILL PRESENT. |
| (sq3 N3) a plain-struct-to-union conversion keeps only the last field | `ident` `setD`: `*p = T(anon{I:3, D:2})` with T=U gives `0 0`, because the trailing nil `P` overwrites both | STILL PRESENT. |
| (sq3 N6) reflect ConvertibleTo between a union and an identical plain struct | `ident`: `reflect.TypeOf(u).ConvertibleTo(reflect.TypeOf(a))` gives false, although the compiled conversion is allowed | STILL PRESENT. |
