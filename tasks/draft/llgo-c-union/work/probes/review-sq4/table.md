# Construct x context table (review-sq4)

Every cell was probed with llgo (container cunion-dev, /tmp/bin/llgo). Expected values come from clang-22 (C reference), gc `go run` (plain-struct baseline), or the Go spec. Probe dirs are next to this file; each has main.go and out.txt.

| Construct \ Context | sizeof/align/offsetof | field r/w direct + ptr | literals (static, runtime, big array) | ==, map key, iface | generics | local types | reflect | C ABI (linkname) | GC / escape |
|---|---|---|---|---|---|---|---|---|---|
| union {I int32; D f64; P *byte} + identical plain anon struct + named S (ident) | OK (8 vs 24/24) | OK | OK | OK | OK (box[T], ~struct constraint) | - | OK, ConvertibleTo false (known N6) | - | - |
| same, across packages, union declared first (xpkg/pb) | OK | OK | OK (pkg-level Global, Table) | OK (map[any] mixing union, plain, anon) | - | - | OK | - | - |
| methods on union (value/ptr receivers, iface, method value/expr, promoted via embedding, reflect MethodByName) (xpkg) | - | OK | - | OK | - | - | OK | - | - |
| union local to a generic func, member type T (gen) | OK for int8/[4]f64/int64/int16 | OK | - | - | OK | OK | OK | - | - |
| embedded members T, *T, pkg.T, *pkg.T, pkg.G[int16], G2[uint8], blank first field, union in union, alias, defined type (embed) | OK | OK | - | OK (W == W(v)) | - | - | OK | - | - |
| align 1 / 2 / 4 / 8, size 3/6/8/4/12/8/16/24, complex64+int32, bool+float, float[3]+int, double+float[2], struct{f32,f64}+i64, double[3] (cabi) | OK = clang | OK | - | - | - | - | - | OK = clang, args and returns, by value | - |
| structs containing unions at offsets 1, 2, 4, 8 (S1, S2, S3, S4, S6) (cabi) | OK = clang | OK | - | - | - | - | - | OK = clang | - |
| mixed register pressure: 8 args incl. 5 unions (cabi, refl) | - | - | - | - | - | - | reflect.Call of C fn and Go fn, MakeFunc args + multi-result returns: OK | OK | - |
| reflect Set/Field/Index, ArrayOf, StructOf containing union (refl) | OK | OK | - | Value.Equal field-wise (known) | - | - | OK | - | - |
| fmt / encoding/json on union, unexported fields of a dep union, struct w/ union (fmtp) | - | OK | - | map print OK | - | - | OK | - | - |
| NaN / -0 in unions in arrays, generic Pair[U], struct{f64; U}, switch, iface switch, maps.Keys, slices.Index, chan (eq) | - | - | - | OK (bytes) | OK | - | - | - | - |
| static: pkg-level struct with union, [1000]U sparse, map[U] literal, runtime-init (x var), [3]S; runtime literal after stack junk; residual bytes (lit) | OK | OK | OK | OK | - | - | - | - | - |
| zero-size member [0]int64, struct with trailing [0] after union, goroutines, defer, variadic, multi-result, append/copy, select, array copy, pointer to C (misc) | OK (UZ = clang; SZ = gc Go rule 8, clang 4: same as plain llgo struct) | OK | - | - | - | - | - | OK | - |
| pointer stored in union member read through another pointer member, local/heap/slice/copy (esc) | - | OK | - | - | - | - | - | - | OK (no stack escape bug) |
| pointers in unions in heap structs, map values, chans, interfaces, with finalizers + GC (gc) | - | OK | - | - | - | - | - | - | OK (freed 0) |
| dependency union loaded from the frontend type cache (LLGO_ESCAPE_CACHE=1, 3 runs, dep record captured) (fcache) | OK | OK | - | - | - | - | OK | - | - |
| old items: (*S)(&u) (embed), reflect.Value.Equal NaN / -0 (refl), U(S{..}) last field wins (ident setD) | still present | | | | | | | | |
