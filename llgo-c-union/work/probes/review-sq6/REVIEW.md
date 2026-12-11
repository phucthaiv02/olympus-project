# Solution Quality review (sq6): llgo `//llgo:union`, after the reflection sentence was added to the description

## Scope

- **Files read:**
  - `description.md` (the contract).
  - The reflection and ABI parts of `solution.patch`: `runtime/internal/lib/reflect/call_bridge_ffi.go`, `ffi_abi_go.go`, `ffi_abi_llgo.go`, and `runtime/abi/union.go`.
  - The compiler side of the diff: `ssa/union.go`, `cl/union.go`, `ssa/type.go`, `ssa/abi/type.go`, `ssa/abi/abi.go`, `ssa/abitype.go`, `ssa/expr.go`, `ssa/datastruct.go`, `ssa/memory.go`, `ssa/type_layout.go`, `runtime/abi/type.go`, `runtime/internal/runtime/alg.go`, `cl/import.go`, `cl/static_init.go`.
  - Context in the worktree: `reflect/value.go` (`call`, `callProvider`, `Equal`, `valueFromCallResult`), `reflect/type.go` (`haveIdenticalUnderlyingType`), and `runtime/internal/ffi`.
  - I did not read `test.patch` or `test/cunion_4f7a`.
- **History:** `review-sq4/REVIEW.md` and its `table.md`, read so that already-covered axes are not repeated blindly.
- **Probes:** 7 llgo programs plus 1 pure-C libffi program, all in `work/probes/review-sq6/`. Each has `main.go` (and `_wrap/x.c`, `_ref/ref.c` where used), `out.txt`, and `ref.txt` for the clang output. Together they make about 520 checked values.
  - `rcall`: produced by `gen_rcall.py`. It covers 23 union and struct-with-union types plus 3 Go-only arrays. Each type is called 14 ways: direct Go and C calls, reflect.Call of the Go and C functions, 1-argument and 4-argument mixed signatures, Go and C returns (direct and reflect), MakeFunc arguments and results, and reflect.Call of the MakeFunc. Expected values come from clang (`rcall/ref.txt`, sizes and hashes) and from the direct calls.
  - `rcall2`: register exhaustion, variadic calls, every method path through reflect, closures, pointer-holding unions, FuncOf.
  - `rcall3` and `rcall4`: isolate the one mismatch found.
  - `libffi_c`: reproduces that mismatch in plain C.
  - `misc6`: C callbacks, `Value.Equal`, `Convert`, map operations, containers, atomic, IsZero/SetZero.
  - `misc7`: StructOf/ArrayOf map keys, promoted and generic methods, reflect from goroutines, encoding/binary.
- **Table:** `work/probes/review-sq6/table.md`.
- **Not checked:**
  - Non-amd64 targets: the `!sysv` HFA branch of `UnionFloatUnits`, arm64, windows, wasm reflect bridges.
  - reflect.Call of C variadic functions.
  - MakeFunc values passed to C as callbacks. Only direct Go functions passed as `//llgo:type C` callbacks were checked.
  - The older `(*S)(&u)` item was not re-probed here; its status comes from sq4.
  - -dce, c-shared and race builds.
- **Time:** about 45 minutes, of which about 6 builds at 35-60 s each.

## Verdict

**No BLOCKING finding caused by the diff.**

Every reflection context in the focus list gives the same bytes as the direct call and as clang:
- all alignments (1, 2, 4, 8);
- odd sizes 3, 5 and 6;
- float-only, mixed, 9-16 byte and >16 byte unions;
- unions at offsets 1, 2, 4, 8 and 12;
- SSE-only and GPR-only register exhaustion;
- variadic Call, CallSlice and MakeFunc;
- Method, MethodByName, Type.Method.Func, method values and method expressions, interface methods, pointer receivers, promoted methods and generic methods;
- MakeFunc and FuncOf;
- closures;
- pointer unions (including a direct-interface one);
- C callbacks.

One mismatch was found. It is a libffi 3.4.4 bug that hits plain structs the same way (E1 below). I list it separately so the caller can judge the risk.

## Findings

### E1 (promised context fails, but the cause is not in the diff): reflect.Call corrupts the first argument when 6 or more INT+SSE aggregates are passed
- **Input** (`rcall3`, `rcall2`): `func r7U12(a, b, c, d, e, f, g U12)` with `//llgo:union type U12 struct{ F [3]float32; I int32 }`, called through `reflect.ValueOf(r7U12).Call(...)`. The C callee hashes each argument.
- **Expected:** the direct call, which equals clang. Argument 0 hash `11083172155454086903`.
- **Received:** argument 0 hash `5881454316887536495`. All other arguments are correct.
- **Where it fails:**
  - It fails the same way for a Go function (`goManyM` in `rcall2`) and for MakeFunc forwarding to C.
  - `rcall4` shows the byte-level effect: bytes 8..15 of argument 0, its SSE eightbyte, hold the SSE eightbyte of argument 5.
- **Not union-specific:**
  - The same thing happens with the plain struct `P12{int32; [2]float32}` (`rcall3`) and with `P16{int64; float64}` and only 6 arguments (`rcall4`).
  - `libffi_c/t.c` reproduces it in pure C with `ffi_call` from libffi 3.4.4 (the container's `libffi8 3.4.4-1`): `arg0 i=1 f=9` instead of `f=1.5`.
- **Cause:** the libffi x86-64 argument setup in the system libffi. The solution's `toFFIUnionType` (`call_bridge_ffi.go`) only describes the union, and that description is correct: 6 such arguments with the same descriptor fail for plain structs too.
- **Assessment:** the new sentence promises that a union's value does not change through reflection, and this case breaks the promise. But a solution of this task is not expected to work around a libffi defect that also breaks ordinary structs. I would not count it against the solution. Risk: a reviewer who happens to probe 6 or more mixed-class unions through reflect.Call will see wrong output, and may report it before checking plain structs.
- **Suggested change (optional, outside the feature):** in `callProvider`, before calling libffi, detect a signature where an INT+SSE aggregate is placed after GPRs have been partly used, and pass such arguments in memory. Or upgrade libffi in the image.

### NB1 (NON-BLOCKING, latent, carried from sq4): `unionTyps` is keyed by the position of the first field
- `ssa/type.go:405-410`. This is a fragility, not an observed failure. The suggested change is unchanged: key by `*types.Struct`, or keep a per-position list checked with `types.Identical`.

### NB2 (NON-BLOCKING, quality, carried): every field position is registered, but only field 0 is ever consulted
- Registration: `cl/union.go:100,103`.
- Lookups: `ssa/union.go` `isUnionField`, `unionFields`, `isUnionStruct`.
- Because of the extra entries, `isUnionField` also answers true for later fields, which contradicts its doc comment.

### NB3 (NON-BLOCKING, quality, carried): small duplications
- `ssa/abi/type.go:432`: the `PtrBytes` union branch calls `PtrBytes` again on every field, after the loop above has already computed the same values.
- `ssa/union.go:176` and `ssa/type_layout.go:89`: `layoutSizes()` is called only for its side effect, although it is documented as returning the sizes.
- Leaf collection is implemented twice: `ssa/union.go appendUnionLeaves` merges integer arrays, while `reflect/call_bridge_ffi.go appendUnionLeaves` expands them. The results agree in all 26 `rcall` types.

### NB4 (NON-BLOCKING, quality, new): misleading comment in `runtime/internal/lib/reflect/ffi_abi_go.go:11-13`
- The file is built with `//go:build !llgo`. The comment says "Unions are classified by eightbyte in the x86-64 System V ABI", but the constant is `false`.
- Suggested change: say that gc builds have no unions, or copy the comment from `ffi_abi_llgo.go` together with its target condition.

### Note (not a finding): `encoding/binary.Size` of a union is the sum of its fields
- `misc7`: `binary.Size(U8{D float64; L int64; B [8]uint8})` returns 24, while the union is 8 bytes.
- encoding/binary walks fields by reflection. A round trip keeps the value, because every field holds the same bytes, but the encoding is 3 times the C size.
- The prompt does not promise anything about encoding/binary. I note it for completeness only.

## Status of the older unflagged items under the new description

| Item | Status (probe) | Blocking now? |
|---|---|---|
| `reflect.Value.Equal` compares field by field | STILL PRESENT (`misc6`). `U8{D: NaN}`: `==` true, `Value.Equal` false. The same holds for a struct containing that union. (-0 vs +0 agrees for U8 only because its int64 member differs; sq4 showed `U4{B bool; F float32}` giving true against `==` false.) | **No, in my view.** The new sentence covers calling a function that takes or returns a union through reflection, and the value is preserved there. The equality promise names only `==` and map keys, and both are correct, including through reflect (`SetMapIndex`/`MapIndex`/`MapOf`, StructOf and ArrayOf keys, `Interface() ==`). Go documents `Value.Equal` as comparing struct fields in order. It remains the most likely of the old items to be raised by a strict reviewer under "regardless of where that data type is used". The fix is small: in `reflect/value.go:491` (`case Struct` of `Equal`), when `v.typ().IsUnion()`, compare `Size_` bytes. |
| `ConvertibleTo` / `Convert` between a union and an identical plain struct | STILL PRESENT (`misc6`). `ConvertibleTo` is false both ways. `Convert` panics "value of type main.U12 cannot be converted to type main.S12", although the compiled `S12(u)` is accepted. Cause: `reflect/type.go haveIdenticalUnderlyingType` compares `Field.Offset` (around line 1267). | **No.** Converting to a different struct type is not a use of the union's value through a reflected function call, and the prompt promises nothing about union-to-struct conversion. It is an inconsistency between reflect and the compiler. |
| `(*S)(&u)` pointer conversion writes past the union | Not re-probed. STILL PRESENT per sq4 (`embed`). | **No.** This is an unsafe-style pointer reinterpretation to a type of different size. Reflection does not touch it. |
| `unionTyps` keyed by first-field position | Latent (NB1). | No. |

## Coverage of "regardless of where that data type is used" (beyond reflection)

These all held (`misc6`, `misc7`, plus sq4 for the rest):
- C callbacks taking U12, U16m and U24, and returning U16m: equal to clang (`apply 1069550733644216`, `applyR 33`), both directly and when the C function is called through reflect.
- `atomic.Value` CompareAndSwap.
- `reflect.Swapper` and `sort.Slice`.
- `IsZero` and `SetZero`.
- `Field().Set` on a union inside a struct (offset 8, size 16).
- `reflect.Copy` and `reflect.Append`.
- Pointer, slice, `any` and map arguments through reflect.Call.
- reflect.Call from 8 goroutines at once (0 errors).

I found no remaining wrong context that the diff causes.
