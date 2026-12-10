# Task: Support C unions as Go struct types with an `//llgo:union` directive (xgo-dev/llgo)

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go, ~870 stars, last commit 2026-12-09/10; same repo checks as `llgo-deadlock-detection`, 2026-12-10)
- Commit: 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (2026-12-09, same as `llgo-trimpath` / `llgo-deadlock-detection`). `git ls-remote` on 2026-12-10 shows main at `cb783e3d4`; the 7 newer commits (#3313, #3314) are plan9asm / cgo assembly build changes, `git diff 03fc93dd origin/main | grep -i union` is empty, so the pin stays (the Dockerfile is proven for it).
- Issue URL: (none; issue written locally in `ISSUE.md`, not posted)
- Slot at selection: all_used 1/50, mine 1/12, checked 2026-12-10 (`slots.sh usable` row `xgo-dev/llgo,2026-12-10,yes,Apache-2.0,1,50,1,12`; `slots.sh need xgo-dev/llgo` prints nothing)
- Title: Support C unions as Go struct types with an //llgo:union directive
- Language: go — Category: feature_request
- Status: v1 tests/solution written (2026-12-10) after the pilot rollout of description v2 reached 259,330 tokens. Next: quality-check (stage 2).

## Description (English, `description.md`)

Vietnamese source `description_vi.md` (= `desc-vi/description.vi.md`), raw gtx `desc-vi/description.gtx-raw.md`. 329 words (`wc -w`), 15 requirement clauses (below). Model: the accepted int128 description (`platform-trajectories/llgo/content/description.md`): request + one syntax example; one broad invariant + list of contexts; external oracle (clang) + the one rule where C has nothing (equality); one closing out-of-scope paragraph.

`make_description.py` run with system Python (`uv` not installed). Two earlier passes were too long (361/365 words) or left whole Vietnamese sentences untranslated; the Vietnamese was shortened and split. In the third pass gtx truncated paragraph 2 after "Reflection (`Field`, `Set`, `Interface`,", so the last two sentences of that paragraph were translated by hand from the Vietnamese. Hand fixes (meaning / grammar / word budget):
- "Allows using the ... directive" → "Allow the ... directive"; "real numbers" → "floating-point numbers"
- "For users, union is a normal Go style. Its value must be intact ... These places are" → "For the user, a union is a normal Go type, so its value must stay intact wherever the type is used: in"
- "fields of structs, elements of arrays" → "struct fields, array elements"
- two "These places also / Those places are also ..." sentences merged into "The same holds for composite literals that set one field (including ...), map keys, values stored in interfaces, generic functions and types declared inside functions."
- truncated tail restored: "Reflection (`Field`, `Set`, `Interface`, `Call`) sees every field at offset 0. A Go pointer stored in a field must keep the object it points to alive when the garbage collector runs."
- "declared in `//go:linkname` whose parameter or result is a union or a struct containing the union" → "declared with `//go:linkname` taking or returning a union or a struct containing one"
- "C cannot compare union" → "unions"; "the map key" → "map keys"; zero-width spaces removed
- "Union format using fmt package" → "Formatting unions with the fmt package"; "The following things are also out of scope" → "Also out of scope"; "leave field names unlabeled" → "omit field names"; "Go functions that receive unions that are called back by C" → "Go functions taking a union that are called back from C"

## Scope decisions (closed)

- Syntax: `//llgo:union` directly above a single (non-grouped) struct type declaration, same placement rules as `//llgo:cdecl` (`cl/import.go:1142-1177`) and draft #2937's `//llgo:packed`/`//llgo:pack N`. Package-level and function-local declarations; generic union declarations out of scope.
- Members: integer, floating-point, `bool`, pointer (`*T`, `unsafe.Pointer`, `uintptr` is an integer), arrays/structs of those, other unions. No strings, slices, maps, chans, funcs, interfaces, complex, embedded fields (all non-C or out of scope).
- Layout: every member at offset 0; size = largest member rounded up to the largest member alignment; alignment = largest member alignment (= clang).
- `==` / map keys: equal iff all storage bytes equal (memcmp semantics). Consistent with hashing; C defines nothing. Copies must keep all bytes (part of "intact"), so a member-wise copy is a bug.
- Composite literals: at most one keyed member; the rest of the storage is zero.
- reflect: `NumField` = declared members, every `Field(i).Offset` = 0, `Field(i)` reads the shared bytes, `Set`, `Interface`, `Call` (Go functions taking/returning unions via reflect, which goes through libffi).
- C ABI: only what the image runs: linux/amd64 SysV, compared with clang-22 in the image.

## Verified facts at the pinned commit (read in `llgo/`)

- No union concept in the compiler/runtime: `git grep -n -i -w union` in `cl ssa internal/cabi runtime/internal/ffi internal/build` only hits go/types type-set code (`ssa/type_cvt.go:165,333-334,475`, `ssa/globaldce.go:125`) and comments about "union of roots/SSA" in `internal/build/build.go:1192,1253,1265`. No `llgo:union` anywhere in history (`git log -S llgo:union` empty).
- Type directives are collected after parsing by `handleTypeDecl` (`cl/import.go:1142`) for top-level `GenDecl`s only, via `typeCallConv` (`cl/import.go:1218`) and stored with `prog.SetNativeTypeDecl`; lookups go through `Program.nativeTypeDirective` by type name (`ssa/host_layout.go:157-180`).
- Size queries happen during type checking, before directives are known: `internal/build/build.go:874-877` passes `prog.TypeSizes` to the loader; `ssa/host_layout.go:57-58` ("The checker can call this while other named types are still incomplete") and `ssa/vector_layout.go:32-34` ("callers may query types before imports or calling conventions have been registered") show why existing layout features key on type identity, not directives. `unsafe.Sizeof/Offsetof` are go/types constants (`doc/type-layout-testing.md`).
- Struct storage and access are index-based: `toLLVMStructBody` (`ssa/type_layout.go:73`), `FieldAddr` = `CreateStructGEP(idx)` (`ssa/datastruct.go:47-55`), `Field` = `CreateExtractValue(idx)` (`ssa/datastruct.go:58-72`).
- SysV classification works on the LLVM type, flattening fields by offset (`internal/cabi/arch.go:129-208`, `registerParts`); a carrier type decides INTEGER vs SSE.
- Heap allocation picks no-scan memory when the type has no pointers: `ssa/memory.go:251-258` (`abi.HasPointers` → `AllocAtomicU`); runtime is bdwgc (`runtime/internal/runtime/z_gc.go:31-58`), map buckets use `PtrBytes` (`runtime/internal/runtime/map.go:274,378`).
- Equality/hash: `useScalarStructAlgorithm` / `scalarStructEqual` / `scalarStructHash` compare/hash field by field (`ssa/abitype.go:237-300`), `CanInlineStructEqual` (`ssa/expr.go:868`) inlines per-field `==`, regular-memory types use `memequal`/`memhash` (`ssa/abitype.go:195-235`).
- reflect.Call builds the libffi struct by appending every field (`runtime/internal/lib/reflect/call_bridge_ffi.go:97-120`, `toFFIStructType`); overlapping fields would be summed.
- Behaviour at base not executed (no Docker in this stage): the directive is an unknown comment, so the struct keeps sequential layout.

## Duplicate checks (2026-12-10)

| # | Check | Keywords / paths | Result | Evidence |
|---|---|---|---|---|
| 1 | code in repo | `code_check.sh` "llgo:union", "_xgo_union", "union", "isUnion"; `git grep -i -w union` over cl/ssa/cabi/ffi/build/reflect; docs | not implemented | HEAD: no hits for `llgo:union`/`_xgo_union`; "union" only in go/types type-set code (see facts). `doc/Type-Mapping-between-C-and-Go.md` lists no union. `code_check.sh` history part (`git log --all -G`) did not finish in the session (same as the deadlock task); replaced by `git log -S"llgo:union"` (empty) and `git log --grep=union` (only merge bodies of unrelated cpunion perf PRs). Output: `checks/code_check.txt` (partial) |
| 2 | removed on purpose | `git log -S llgo:union`, `--grep union` | never added | as above |
| 3 | PRs by keyword | `dup_search.sh xgo-dev/llgo` "union", "C union", "unions", "llgo:union", "overlapping fields", "tagged union" (`checks/dup_search.txt`) | none does this | hits: #1848 (merged, go/types `*types.Union` conversion), #2841 (open, SIMD vector types / ARM64 aggregate ABI), #3198, #3202, CI/perf PRs. No PR for C unions |
| 4 | code of other PRs | `pr_code_check.sh --limit 300 --grep "[Uu]nion" --grep llgo:union` on ssa/type_layout.go, ssa/host_layout.go, internal/cabi/arch.go, reflect/call_bridge_ffi.go, ssa/abitype.go, cl/import.go (`checks/pr_code_check.txt`) | none | 32 overlapping PRs; only #3008 (closed, unrelated "union names" in tests) and #2937 add "union" lines. `gh pr diff 2937` (`checks/pr2937.diff`): draft by cpunion, packing/padding (`//llgo:packed`, `//llgo:pack N`, `//llgo:padding*`), doc says "No virtual base, union, or bit-field layout is inferred." Not the same feature, but it rewrites the same layout files and adds pre-type-check attribute registration (see risks) |
| 5 | similar issues | `dup_search.sh` issues; `issue_check.sh show` #2788, #2954; read #2982, #2943, llcppg #764/#1033/#1034/#1123 | none asks for compiler unions; no rejection | #2982 (open, Proposal-Accepted, HostLayout) lists "C unions, bitfields" as **not provided** by HostLayout. #2943 (closed) says the union HFA failure "belongs to the generator tracker". #2788 (padding directives) Proposal-Accepted then **Proposal-Denied** 2026-11-10 without comment (xushiwei); implementation still in draft #2937. #2954 (`//llgo:link` types + `//llgo:align`, llgo-only) Proposal-Accepted |
| 6 | design decisions | llcppg #764 (closed completed, by xushiwei), llcppg #776/#780 merged; #2982 | RISK, not DROP | llcppg's accepted design represents a union as a carrier struct (`_xgo_union [N]T`) + `XGof_ref_<m>()` accessors and "defines no new language rules"; it assumes conservative GC and that the carrier's element type gives the right ABI (assumption 2 and open question 3 "By-value ABI coverage" left unverified). llcppg #1123 B6 shows that assumption failing (union HFA, `(3,5)` vs `(4,7)`), #1033 §6: "fixing the alignment limit must preserve both shared storage and the target's call classification". So no decision against compiler unions, but the ecosystem has a generator-level workaround and the maintainer recently denied one llgo-only layout-directive proposal |
| 7 | ecosystem / forks | 30 newest forks (`checks/forks.txt`), branches of 12 recently pushed (`checks/fork_branches.txt`); `gh search code "llgo:union"` (0); `gh search code "_xgo_union"` (only goplus/llcppg generator + its golden outputs); cpunion/llgo-cxx-layout-tests cases/proposals | none | fork branches: cpunion `codex/llgo-type-layout-metadata-20261028` (= #2937), `fix/2943-sysv-nested-layout`, `codex/sysv-unaligned-layout-*`, hostlayout follow-ups; zhouguangyuan0718 `codex/hostlayout-struct-layout`, `fix/abi-func-field-layout`. None mention union. layout-tests repo has cases `union_hfa`, `union_bits` (C fixtures + llcppg carrier bindings, no compiler implementation); proposals dir only `layout_runtime`, `padding`, `pr761` |
| 8 | this project | `grep -ril "xgo-dev/llgo" */TASK.md */*/TASK.md` | different features | `llgo-trimpath` (-trimpath), `llgo-deadlock-detection` (runtime deadlock, pilot FAIL 181K, whose CHECK-LOG names "llgo C union / bit-field" as next candidate), and our accepted int128 task (`platform-trajectories/llgo`, `//llgo:link` on types). Derivative risk vs int128 below |

## Derivative risk vs int128 (`//llgo:link` on types)

Both attach C semantics to a Go type declaration, so the *plumbing* overlaps: the int128 solution pre-scans files in the loader's `ParseFile` hook (`cl.CollectTypeLinks`, ~30 lines in `internal/build/build.go`) so type-check-time `Sizeof` sees the type, and inserts an early return in `goSizeof/goAlignof/Offsetsof` (`ssa/type.go`, 18 lines). A union solution needs the same two hooks (≈ 50 lines of ~1.5–2K).

The mechanism differs: int128 is a new **scalar** (one LLVM `i128`), and its bulk is arithmetic/conversion/shift/constant lowering (`ssa/int128.go` 413 lines), printing/panic (`z_print.go`, `z_error.go`), `typeSetTerms` checks for generic operators (`int128_uses.go`), `isSingleInt128` in cabi. None of that is reused. A union is an **aggregate with overlapping fields**: new LLVM storage choice (carrier with the right alignment), offset-0 member addressing replacing GEP/extractvalue/insertvalue by index (`ssa/datastruct.go`, composite literals, `cl/static_init.go` constant initializers), SysV per-eightbyte class merge over all members (`internal/cabi/arch.go`), pointer bitmap/`HasPointers` over overlapping members, byte-wise equal/hash instead of field-wise (`ssa/abitype.go`, `ssa/expr.go`), reflect field offsets and a libffi descriptor that does not sum members (`reflect/type.go`, `call_bridge_ffi.go`). Expected Scope Gate line overlap: small (the two hooks). Residual risk: a reviewer may call both "type-level C directives" derivative by idea; mitigated by different files/functions.

## Layers to change (files read)

1. Directive collection, package-level and local, before type checking: `cl/import.go` (`handleTypeDecl`, `typeCallConv`), `internal/build/build.go:874` (loader sizes / parse hook), `ssa/package_syntax.go` (storage of type metadata).
2. Source layout: `ssa/type.go` (`Sizeof`/`Alignof`/`Offsetsof`, `TypeSizes`), `ssa/type_layout.go`, `ssa/host_layout.go` (nested struct/array use).
3. LLVM storage and member access: `ssa/type.go`, `ssa/type_layout.go` (`toLLVMStructBody`), `ssa/datastruct.go` (`FieldAddr`, `Field`), struct construction in `ssa/expr.go`/composite literals, `cl/static_init.go` + `ssa/globals.go` (constant initializers).
4. Runtime type metadata: `ssa/abitype.go` (equal/hash functions, `TFlag`, field offsets, `PtrBytes`/GCData), `ssa/memory.go` (`HasPointers` → no-scan), `ssa/abi/*`, `runtime/internal/runtime/map.go`.
5. C ABI: `internal/cabi/arch.go` (amd64 SysV classification, `registerParts`), call lowering for `//go:linkname` C functions.
6. Reflection: `runtime/internal/lib/reflect/type.go`, `value.go` (Field/Set/Interface), `call_bridge_ffi.go` (`toFFIStructType`), `runtime/internal/ffi/type.go`.

Copyable template risk: HostLayout (`ssa/host_layout.go`) and the legacy native layout show how to plug a different layout into sizes and LLVM bodies, and SIMD vector storage (`ssa/vector_layout.go`) shows a non-struct storage for a Go struct type. None has overlapping fields; cabi has no union/merge code; equality/GC/reflect have no overlap concept.

## Gates G1–G15

| # | Verdict | Evidence |
|---|---|---|
| G1 template | RISK (low) | partial templates for *where* to hook (HostLayout, vector storage, legacy `//llgo:cdecl`), none for overlapping storage, merged SysV classes, byte-wise equality, reflect/libffi of overlapping fields |
| G2 port from reference | PASS | clang's union lowering (CGRecordLayout + X86_64ABIInfo::classify) is C++ inside clang, not portable line by line into llgo's go/types + LLVM-C pipeline |
| G3 fork PR/branch | PASS | dup check 7: no fork branch/code; #2937 explicitly excludes unions |
| G4 all_used > 0 | RISK (low) | 1/50 = our own accepted int128 task (see derivative section); llgo-trimpath also pushed |
| G5 obvious gap | RISK | "C unions" is listed as a gap in #2982 and llcppg trackers; no official test suite to copy (clang ABI tests are C) |
| G6 ≥ 3 layers | PASS | 6 layers above, each needed (without cabi C calls fail; without abitype maps/`==` fail; without reflect Field/Call fail; without pre-type-check registration `unsafe.Sizeof` is wrong) |
| G7 behaviour scope | PASS | one invariant + list of contexts + one equality rule; 15 clauses, 329 words |
| G8 famous / full repo | PASS | ~870 stars, 1/50 |
| G9 dependency does the heavy part | PASS | LLVM has no union type; libffi has no union type; bdwgc does not know Go types |
| G10 first attempt fails at run time | PASS (to be measured) | Plausible first version: register the directive in `handleTypeDecl`, make `toLLVMStructBody` return `[N x i8]` (or the largest member), make `FieldAddr` return the base pointer cast to the member type. Runtime-only failures: (a) `unsafe.Sizeof/Offsetof` printed by the program are sequential (go/types folded them before the directive was read) while storage is union-sized → mismatch with clang only visible in output; (b) `[N x i8]` has align 1 → `struct { char c; Value v; }` offset 1 instead of 8, arrays of unions misaligned; (c) cabi classifies the carrier: `union { double d; float f[2]; }` goes in a GPR, clang expects XMM0 → C reads garbage; mixed `{float; int}` must be INTEGER; 9–16-byte unions need per-eightbyte merge; (d) `Field`/`extractvalue` by index, composite literal `insertvalue`, and static initializers still index sequentially → wrong value or LLVM verifier error only in some contexts (globals, large array literals, values in registers); (e) carrier without pointers → `HasPointers` false → no-scan allocation → object referenced only from a pointer member freed after `runtime.GC()` (heap escape, map values, slices of unions); (f) field-wise `==`/hash (`scalarStructEqual`, inline `CanInlineStructEqual`, float NaN members) → map lookups miss / `==` disagrees with bytes; (g) reflect `Field(1).Offset` sequential, `reflect.Call` libffi struct with summed size → wrong values or stack corruption. Each needs build + run (often against a clang-compiled C file) to see |
| G11 one-way vs coordination | PASS | source sizes (type-check time), LLVM storage, ABI type metadata, cabi and reflect must agree on one layout and one pointer map; a mismatch between any two is the bug |
| G12 prechecks prediction | n/a | not pushed (pilot) |
| G13 ≥ 6 contexts, no common hook | PASS | (1) type-check-time `unsafe.Sizeof/Alignof/Offsetof` → loader `TypeSizes` + `ssa/type.go`; (2) nesting in structs/arrays → `ssa/type_layout.go`, `ssa/host_layout.go`; (3) member read/write, direct and via pointer → `ssa/datastruct.go` FieldAddr/Field; (4) composite literals, package-level vars, large array literals → `ssa/expr.go` struct construction, `cl/static_init.go`, `ssa/globals.go`; (5) `==`, map keys, interfaces → `ssa/abitype.go` equal/hash, `ssa/expr.go:868`, runtime map; (6) GC liveness → `ssa/memory.go` `HasPointers`, abitype `PtrBytes`/GCData; (7) C calls by value → `internal/cabi/arch.go`; (8) reflect Field/Set/Interface → `reflect/type.go`, `value.go`; (9) reflect.Call → `reflect/call_bridge_ffi.go`, `runtime/internal/ffi`; (10) local types → separate path (`handleTypeDecl` only walks top-level decls); (11) generics → instantiation identity via `nativeTypeDirective` name lookup. Each computes layout/fields itself; there is no single "field offset" hook that all of them call |
| G14 expensive loop | PASS (estimate) | every fix is in the compiler or runtime: `go install ./cmd/llgo` (estimate 1–2 min, Dockerfile builds it the same way) + `llgo build/run` of a test program (cold runtime+std ≈ 40 s: llgo-trimpath measured ~12 builds in 8–9 min) + compile a C file with clang-22 for the oracle. ≈ 2–3 min per loop, not measured yet. Same loop shape as int128 (Vega: 13 compiler rebuilds, 47 llgo build/run) |
| G15 external oracle | PASS | clang-22 in the image (same C union, `sizeof`/`offsetof`, by-value calls); Go/gc for Go semantics. Description gives one syntax example and no expected outputs; the only stated values are "offset 0" and the equality rule |

## Behaviours the tests should cover (one per line)

Covered by `test.patch` v1 (`test/cunion_4f7a`, 22 tests; C reference `_wrap/ref.c` compiled by clang through `LLGoFiles`):
- layout (`layout_b81c2e_test.go`): `unsafe.Sizeof/Alignof` of 12 unions (Value {int32,double,*byte}, Mixed {uint8,[3]uint16}, FloatBits {float32,uint64}, Odd {[5]byte,int16}, Wide 16 B mixed, SSE8, IntF, Big 24 B, Twelve 12 B, Nested (struct + union member), Flag {bool,uint32}, Outer {Twelve,[2]Value}), 6 structs holding unions (offsets before/after), arrays of unions, all vs clang `sizeof/_Alignof/offsetof`; every `Offsetof` member = 0; addresses agree
- access (`access_b81c2e_test.go`): write one member read another vs clang (Value, FloatBits incl. NaN payload bits, Mixed partial overwrite, Odd, Wide, Flag bool->uint32), passed by value (Field on SSA value), through `*Value`, `&item.V`, slice/array elements, compound assignment, nested union / union member of a union (Nested, Outer)
- literals (`literal_b81c2e_test.go`): package-level vars (`Value{D: 2.5}`, `Item{V: Value{I: -7}}`, `Value{P: &pkgByte}`, nested, `[]Twelve`, `[2]Wide`), a package-level `[2048]Item` literal (each element sets one member) checked element by element vs clang, local literals (rest of storage zero)
- equality/map keys (`equal_b81c2e_test.go`): equal bytes through different members are `==`, different upper bytes are not, NaN copy equal, 0.0 vs -0.0 unequal, structs/arrays holding unions, map[Value] insert/lookup/delete, NaN key found again, map[Item], map[Twelve] with keys written through another member
- interfaces (`iface_b81c2e_test.go`): boxing/unboxing, `==` on interfaces, map[any], pointer to union in an interface, type switch
- generics (`generic_b81c2e_test.go`), local types (`local_b81c2e_test.go`, incl. a union declared in a generic function and a local non-union type reusing a package-level name)
- GC (`gc_b81c2e_test.go`): pointer only in the second member of a union, in heap structs / map values / slice elements, 5x churn+`runtime.GC()`, finalizers must not run, payload intact, the uintptr view equals the pointer
- reflect (`reflect_b81c2e_test.go`): `NumField`, `Field(i).Offset == 0`, Size/Align, `Field.SetFloat/Set/Int/Float/Interface`, non-addressable values, `Interface()` round trip
- C ABI (`cabi/`, 5 tests): pass/return by value: Value (INTEGER), IntF {float,int} (INTEGER), SSE8 {double,float[2]} (SSE), Wide (INTEGER+SSE), Twelve 12 B (INTEGER+SSE), Big 24 B (MEMORY), Outer, structs holding unions (Item, SSEBox, MixBox), 9 SSE8 / 8 IntF arguments (register exhaustion), pointers to unions filled by C
- reflect.Call (`reflcall/`): Go functions taking/returning SSE8, IntF, Wide, Big, Twelve, Item, SSEBox+MixBox
- regression (base mode): `./ssa/... ./internal/cabi/... ./internal/directive/...` + the declaration-directive tests of `./cl` (same selection as the int128 task)

## Requirement clauses (15)

1 `//llgo:union` above a struct type makes it a C union; 2 all fields at offset 0 sharing storage; 3 allowed member types (integers, floats, bool, pointers, arrays/structs of them, unions); 4 `unsafe.Sizeof/Alignof/Offsetof`; 5 struct fields and array elements; 6 member read/write directly and through pointers; 7 composite literals setting one field incl. package-level vars and large array literals; 8 map keys and interface values; 9 generic functions; 10 types declared inside functions; 11 reflection `Field/Set/Interface/Call`, every field at offset 0; 12 Go pointer in a field keeps target alive across GC; 13 same results as clang: size, alignment, offsets, reading another member after a write; 14 C functions via `//go:linkname` taking/returning unions or structs containing unions; 15 equality: byte-wise for `==` and map keys.

## Risks

- Run length unknown (prediction has been wrong 12/12 times); the trial rollout decides (< 250K → Mode A).
- Maintainer fit: llgo-only layout directive while the project moves to go-compat `structs.HostLayout` (#2982) and #2788 (padding directives) was denied; llcppg already ships a carrier+accessor design (#764). Counter-evidence: #2954 (`//llgo:link` types, `//llgo:align`, llgo-only) accepted; #2982 and llcppg #1033 say unions are not covered and the carrier ABI is wrong for some targets. Scope Gate may read this as "not wanted"; record as RISK.
- Open draft #2937 rewrites the same layout files and adds pre-type-check attribute registration (`runtime/_patch/go/types/llgo_*.go`); if merged before submission, an agent on a newer commit would have a template. Pin is fixed, so no effect on the task itself.
- Derivative vs int128 (two hooks shared, see above).
- Fairness: the byte-wise equality rule and "intact" imply value copies preserve all bytes; tests that compare unions after writing a smaller member over a larger one must expect the leftover bytes (deterministic in C and Go). Avoid tests that depend on padding bytes of a nested struct member that are not covered by any other member.
- `bool` member: only 0/1 values written through `bool`; tests must not read `bool` after punning arbitrary bytes (undefined in C).
- Test cost: each case is an `llgo build` + clang compile; group into few programs.

## Platform
- Challenge ID: `kh73rh7y5rr504nf24pna99vgh8kspvq` (draft llgo-trimpath cũ, push đè 2026-12-10)
- URL: https://shipd.ai/quests/olympus/challenges/kh73rh7y5rr504nf24pna99vgh8kspvq
- Version đầu tiên của union: `kd721t0634sm47mm4mc6kygphs8kr277`
