# Test Quality review: llgo-c-union (independent, read-only)

- Inputs: `description.md`, `test.patch` (all of it, including `test.sh` and `_wrap/ref.c`), repo at 03fc93dd (clean).
- Reference solution not read.
- Method: **reading only**. Nothing was built or run (no Docker). Overall confidence: medium-high on coverage and mutants, medium on how the platform grader will rule on the borderline "unlisted context" items.
- Line numbers: `file:N` means the line in the file once the patch is applied. For a test file, N = patch line − hunk header line.

## 1. Clauses → tests

| # | Prompt clause | Tests / assertions | Coverage |
|---|---|---|---|
| C1 | `//llgo:union` directly above a struct type declaration makes it a union (example `Value` ≙ `union { int32_t i; double d; char *p; }`) | `types_b81c2e.go:7-92` declares 12 unions. Every test depends on them. Layout check in `layout_b81c2e_test.go:10-75` against `ref.c` `ref_layouts` | Strong |
| C1b | The directive sits in a doc comment that has other text above it | `types_b81c2e.go:11-14` (Value), `gc_b81c2e_test.go:17-24` (GCRef) | Covered |
| C2 | Member kinds: integers, floats, booleans, pointers, arrays, structs made of these, other unions | int/float: everywhere. bool: `Flag` (`access:75-79`, layout). pointer: `Value.P` (`cabi:42-49`, `reflect:48-52`, `literal:382`), `GCRef.P` (gc). array: Mixed/Odd/Wide/Twelve. struct: `Nested.S` (`access:82-111`, `layout:91,96`). union: `Nested.In`, `Outer.T`, and array of unions `Outer.V` | Strong for layout and access. Weak for the C ABI (bool and struct members never go to C, see F5) |
| C3 | Members have names and types | reflect `NumField`/`Field(i)` (`reflect:11-31`). Named access everywhere | Covered |
| C4 | Stored like C. Writing one member and reading another shows the bytes just written | `access:26-80` (each read checked against a clang `ref_*`), `access:82-111` (nested), `access:112-173` (through pointers, slices, arrays, compound assignment), `reflect:33-81`, `literal:370-463` | Strong |
| C5 | Same named type, so the value must not change wherever it is used | Go params/returns (`access:10-23`, `readValueI(valueWithD(d))`), struct fields, slices, arrays, maps, interfaces (`iface`), generics (`generic`), reflect (`reflect`), cross-package use (`cabi`, `reflcall`), local types (`local`), `reflect.Value.Call` (`reflcall:57-108`) | Broad. Gaps: methods/non-empty interfaces, channels, closures, embedding (F6) |
| C6 | A Go pointer in a union keeps its object alive while the union is in use | `gc_b81c2e_test.go:82-112`: pointer in a non-first member, held in a heap struct, a map value and a slice element | Covered, but detection depends on timing (F4) |
| C7 | Size, alignment and offset inside a struct match clang | `layout:10-75` (53 values vs clang, incl. structs holding unions and arrays of unions), `layout:77-119` (member offsets 0, nested S.B=4), `reflect:11-31`, `generic:41-55`, `local:31-33` | Strong |
| C8 | A value read through one member after writing another matches clang | `ref.c` `ref_*` used in access, literal, reflect, generic and iface | Strong |
| C9 | Calls to `//go:linkname` C functions that take or return a union, or a struct holding one | `cabi_b81c2e_test.go:33-163`: Value, IntF, SSE8 (by value, ×9 to spill onto the stack), IntF ×8, Wide/Big (memory class), Twelve (INTEGER,SSE), Outer, Item, SSEBox, MixBox, pointer out-params | Strong for the classes tested. Gaps in F5 |
| C10 | `==` is true exactly when the bytes are equal | `equal:19-70` (both directions, NaN copy, ±0, SSE8, Item, arrays, Nested last bytes), `generic:57-60`, `iface:24-32`, `reflect:77-80`, `local:21`, `local:58-65` | Strong, both directions |
| C11 | Map keys compare by bytes | `equal:72-118` (lookup through another member, miss, overwrite, NaN key, delete, Item keys, 100 Twelve keys), `generic:61-64`, `iface:33-36`, `local:39-44` | Strong, both directions |

## 2. Mutants (realistic wrong implementations)

| Mutant | Killed by |
|---|---|
| Storage as the largest member, wrong alignment (e.g. Odd align 1, byte-array carrier) | `layout` (Odd, Rec.M/Rec.Z, Pair, OuterBox, arrays of unions) |
| Member access by struct index (GEP/extractvalue at index i) | `access` (all), `readValueI`/`readTwelveF2` (value form), `iface` `got.V.D`, `generic` `ident(b).v.D` |
| Field-wise `==` | `equal:19-29` (a written via I, b via D), NaN and ±0 cases |
| Field-wise or float-aware hash | `TestUnionMapKeys` (lookup of b, NaN key, Twelve via F) |
| Codegen `==` fixed but runtime type `Equal`/hash not fixed | `iface` (interface compare, `map[any]`), map tests |
| Carrier = the first or largest member type for the SysV class (Value→double, IntF→float, Twelve→[3]float) | `cabi` `abiValueAsDouble`, `abiIntFF`, `abiTwelveMake/Sum`, `abiMixBoxSum` (float + IntF in one eightbyte → INTEGER), `abiSSEBoxSum` |
| Byte-array carrier (always INTEGER) | `abiSSE8Scale`, `abiSSE8D`, `abiManySSE8`, Twelve second eightbyte (SSE) |
| Classifying only the eightbyte at offset 0 | Twelve (INTEGER,SSE), Outer, SSEBox |
| Reflect offsets laid out one after another | `reflect:11-31`, `reflect:33-81` |
| libffi struct that sums members (`toFFIStructType`, `runtime/internal/lib/reflect/call_bridge_ffi.go:96-117`) | `reflcall:57-108` |
| Static initializer indexing members in sequence | `literal:370-399` (pkg vars), `literal:401-432` (2048-element table) |
| `unsafe.Sizeof` constant at type-check time still uses struct layout | `layout:10-75` (constants), `generic` (runtime path) |
| Directive keyed by "pkg.Name" (the pattern of `SetNativeTypeDecl`, `ssa/package_syntax.go:106-111`) | `local:46-55` (a local struct named `Value` must stay a 16-byte struct) |
| Directive not seen on local or generic-local types | `local:24-65` (fairness questioned in F1) |
| No-scan allocation / PtrBytes=0 for a union holding a pointer | `gc:82-112` (map and slice allocations follow the type descriptor). Detection depends on finalizer timing (F4) |
| Copy through a carrier with padding (e.g. Nested as `{i8,i32}` drops bytes 1-3 on load/store) | `literal:448-455` (Nested literal), `equal:51-60` |
| Literal stores zero for omitted members in declaration order (P=nil overwrites D) | `literal:372-374`, `literal:436-439` |
| Only the 6-byte C ABI cases (Odd, Mixed), a union with a struct member passed to C, a 16-byte all-SSE union | **Not killed** (F5) |

## 3. Findings

### F1: BLOCKING (borderline). Type: unfair assertion / context the prompt doesn't list

`local_b81c2e_test.go:9-21` and `:24-65` (patch lines 1882-1937) require the directive on **types declared inside a function body** and **inside a generic function** (instantiated with `int` and `string`).

- **What the prompt says.** Only "Add the directive `//llgo:union` to the structure type declaration", with a package-level example. The "wherever it is used" sentence is about using a type, not about where it is declared.
- **What the repo suggests.** Its own type directives are package-level only. `ParsePkgSyntaxWithOptions` loops over `file.Decls` (`cl/import.go:1049-1110`). `handleTypeDecl` (`cl/import.go:1142`) records `pkg.Path()+"."+name` (`ssa/package_syntax.go:106-111`).
- **Correct-by-reading code that gets rejected.** A solver that follows this pattern (package-level `//llgo:union` only) fails the whole `TestUnionsDeclaredInFunctions`. That includes the local-`Value` shadow check, which on its own is fair.
- **Suggested change:**
  1. Add one clause to the prompt, e.g. "The directive also applies to struct types declared inside function bodies, including generic functions." Or drop lines 9-21 and 24-44 and 58-65.
  2. Either way, move the shadow check (`local:46-55`) into its own test function. It is justified by Go semantics, since a different declaration without the directive is a plain struct.

### F2: NOT BLOCKING (borderline). Type: context the prompt doesn't list

`reflcall/reflcall_b81c2e_test.go:57-108` checks `reflect.Value.Call` on **Go** functions that take or return unions.

- In llgo this goes through libffi (`runtime/internal/lib/reflect/call_bridge_ffi.go:41-117`) and the C-ABI lowering of Go functions. The ffi description of a union must match how cabi classifies it.
- The prompt names only calls to C functions. Reflection-based calls are covered only by the general sentence "its value should not change regardless of where that data type is used".
- The tests are internally consistent: any implementation where the libffi descriptor and the cabi classification agree passes, so no correct code is rejected. The risk is a grader ruling that "reflect.Call" is not listed.
- **Suggestion:** extend the prompt sentence, e.g. "... wherever the type is used (fields, arrays, maps, interfaces, generics, reflection including reflect.Value.Call)".

### F3: NOT BLOCKING (watch item). Type: assertion that goes beyond the C oracle

Many assertions rely on two byte-level facts that the prompt never states.

**(a) Writing a smaller member leaves the other bytes of the union unchanged.**
- Where: `access:37-40` (`v.I=-77` keeps the upper bytes of D, checked against `ref_value_d_from_i`, `ref.c:55-60`), `access:120-122`, `reflect:44-47`.
- ISO C (C11 6.2.6.1p7) says those bytes "take unspecified values". The test leans on clang's actual behaviour (a 4-byte store), and so does the reference function.

**(b) A composite literal sets the named member over zero-filled storage.**
- Where: `literal:440-443` (`Twelve{I:9}`: F[1], F[2] are 0), `literal:444-447`, `literal:378`, `literal:384`, `literal:396`, `literal:420-422` (table entries with I), `iface:33-36` (`Twelve{I:3}` equals `Twelve{F:{bits 3}}` as a key), `iface:42-56`, `reflect:72-75`.
- C leaves these bytes unspecified for automatic storage. Go's zero-value rule (go/ssa stores a zero value before the field stores) makes them 0.

Both behaviours are what any natural llgo implementation produces, so a correct implementation is not realistically rejected. But "depends on bytes the prompt doesn't specify" is a known blocking category, and these assumptions are everywhere.

- **Cheap insurance:** one prompt sentence: "Writing a member changes only that member's bytes. A composite literal starts from zeroed storage and then sets the members it names."

### F4: NOT BLOCKING. Type: weak test, timing-dependent detection

`gc_b81c2e_test.go:82-112`.

- **Correct code:** always passes. The objects are reachable, so finalizers never run. No flakiness for correct code.
- **No-scan mutant (PtrBytes=0, e.g. map buckets or slice allocated atomically):** caught only if the finalizer goroutine has already run by line 91, or if freed memory has been reused before `payloadIntact`. Boehm keeps finalizable objects intact until their finalizer runs.
- **Untested places for the pointer:** a pointer nested in a struct or array member of a union; a package-level variable; a closure capture; a channel buffer.
- **Suggestion:**
  1. After the GC loop, do a few bounded rounds of `runtime.GC(); runtime.Gosched(); time.Sleep(time.Millisecond)`, then read `gcFinalized`.
  2. Add a union whose pointer lives inside a struct member (e.g. `struct{N int64; P *T}`).

### F5: NOT BLOCKING. Type: coverage gap (C ABI)

Cases never passed to C:

- unions of non-power-of-two size (Odd and Mixed, 6 bytes; LLVM coerces these to an odd integer width);
- a union with a struct member (Nested), e.g. `union { struct { float a, b; } s; double d; }`, which is SSE;
- a union with a bool member (Flag);
- a 16-byte all-float union (SSE,SSE).

Mutants that still pass: one that classifies struct members inside unions as INTEGER by default, and one that mis-sizes the coercion of 6-byte aggregates.

- **Suggestion:** add `abi_odd_*`, `abi_nested_*` (including a float-struct member variant), `abi_flag_*` and a `union { double d[2]; float f[4]; }` round-trip to `ref.c` and `cabi`.

### F6: NOT BLOCKING. Type: coverage gap (usage contexts)

These are covered only by the general "wherever used" clause and have no test:

- methods on a union type and calls through a non-empty interface;
- channels of unions;
- closures capturing a union;
- `defer`/`go` arguments;
- embedded union fields and promoted member access.

The mutants are fairly unrealistic, because these paths reuse the same type and layout machinery. Adding one small test per context would be cheap.

### F7: Code quality only (not blocking)

- **`layout:63-75` + `ref.c:31-46`.** The C side writes 53 values by index into a Go slice of `len(got)+1`. If the two lists drift apart, the C code overflows or misreports silently. Pass the length to `ref_layouts` or have it return the count.
- **`literal:26-369`.** The 2048-element table spans about 340 lines. A comment saying why the size matters (the large-literal or static-init path) would help.
- **`local:9-21`.** The return value named `low` is actually `W[1]`, the high word.
- **`TestUnionsDeclaredInFunctions`.** It mixes three behaviours (local union, local shadow, generic-local). Split it (see F1).
- **`test.sh`.** `status` in `run`/`run_pkg` is not `local`, which is harmless. `"${FAILED_PACKAGES[@]}"` with `set -u` needs bash 4.4 or later.

## 4. test.sh

- **Mode selection.**
  - `base` runs the existing unit tests of ssa, internal/cabi and internal/directive, plus 7 named directive tests in `cl`. None of them rejects an unknown `//llgo:` directive on a type (checked in `cl/directive_type_test.go:167-310` and `internal/directive/directive_test.go`).
  - `new` builds llgo from the checkout and runs `llgo test -count=1 -v -timeout=15m` on the three packages one at a time.
- **Report.** The JUnit synthesis for packages that fail to build or that time out lists every `func Test*` in the package as failed. That is reasonable.
- **Cache.** `XDG_CACHE_HOME` starts empty, so every package is compiled by the new llgo.
- **Build tags.** The tests carry `//go:build llgo && amd64 && linux`. On any other runner the packages have no test files and "pass" with zero tests. Not checked against the platform image.
- **Flakiness.** No map-order dependence: only lookups and `len`. No timing dependence except F4, which only affects detection. Values that depend on addresses are only compared for equality. The floating-point sums in the C-ABI checks are exact.

## 5. Not checked

- I did not build or run anything, and did not confirm the clang reference values; the C-ABI classification was derived by hand from the SysV rules.
- Not checked whether `llgo test`'s `-timeout` also covers compile time with an empty cache.
- Not checked whether llgo can load a cached dependency without re-parsing its syntax (cross-package union info in `cabi` and `reflcall`).
- The bash version and `go-junit-report` in the image.
- When Boehm runs finalizers under llgo.
- The reference solution, by design.
- Whether the C-ABI lowering of a `bool` argument to `ref_flag_n_from_b` (zeroext) is already correct at base. It is passed a constant `true`, so the risk is low.
