# Construct x context table (review-sq6)

Probed with llgo in container cunion-dev (/tmp/bin/llgo, solution + current test.patch). Expected values: clang-22 reference programs (`*/_ref/ref.c`, `*/ref.txt`) and the same function called directly. Each probe dir has main.go (+ `_wrap/x.c`) and out.txt.

| Construct \ Context | direct Go call | reflect.Call Go fn | direct C (linkname) | reflect.Call C fn | return (Go / C, direct and reflect) | MakeFunc args / ret (+ reflect.Call of it) | method / method value / iface method via reflect | variadic Call / CallSlice / MakeFunc | C callback | result |
|---|---|---|---|---|---|---|---|---|---|---|
| align 1: U1 {[3]u8; u8} size 3 (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | - | OK |
| align 2: U2 size 6, U2b size 8 (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | - | OK |
| align 4 float-only UF4; mixed U4m; nested union UN (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | - | OK |
| align 8: U8m (int+float), U8f (float), UST (struct member), UC (complex64+f64) (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | - | OK |
| 12 bytes U12 {[3]f32; i32} (rcall, rcall2) | ok | ok | ok = clang | ok | ok | ok | ok (MethodByName, Method(i), Type.Method.Func, method value, method expr, iface method, iface method expr, ptr method, multi-result method) | ok | ok (misc6) | OK |
| 16 bytes U16f, U16m (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | ok (misc6) | OK |
| > 16 bytes U24 (memory) (rcall, rcall2) | ok | ok | ok = clang | ok | ok | ok | ok (U24 result) | - | ok (misc6) | OK |
| struct with union at offset 1 (S1), 2 (S2), 4 (S4, S4d), 8 (S8u), 12 (S12, S12m), 24-byte S24, arrays of unions in struct SA (rcall) | ok | ok | ok = clang | ok | ok | ok | - | - | - | OK |
| Go arrays [2]UF4, [3]U2, [1]U16m as args/results (rcall) | ok | ok | n/a | n/a | ok | ok | - | - | - | OK |
| 9 x U16f (SSE exhaustion) + double (rcall2) | ok | ok | ok | ok | - | ok | - | - | - | OK |
| 7 x U8m (GPR exhaustion) + int32 (rcall2) | ok | ok | ok | ok | - | - | - | - | - | OK |
| 6-7 x U12 (INT+SSE each) (+ U24/U1) (rcall2, rcall3) | ok | WRONG arg 0 | ok = clang | WRONG arg 0 | - | WRONG (makefunc forwarding to C) | - | - | - | libffi 3.4.4 bug, also for plain structs (rcall3 P12, rcall4 P16, libffi_c pure C) |
| pointer unions UP {*int64} (direct iface), UPI {*int64; uintptr} (rcall2) | ok | ok | ok | ok | ok | - | ok | - | - | OK |
| closures returning (U24, U16f) via reflect (rcall2) | ok | ok | - | - | ok | - | - | - | - | OK |
| FuncOf + MakeFunc with union params (rcall2) | - | ok | - | - | ok | ok | - | - | - | OK |
| promoted ptr method of embedded union, generic Box[U12] method, reflect.Call from 8 goroutines (misc7) | ok | ok | - | - | ok | - | ok | - | - | OK |
| reflect.Value.Equal NaN / -0 (misc6) | - | - | - | - | - | - | - | - | - | field-wise (known item) |
| ConvertibleTo / Convert union <-> identical plain struct (misc6) | - | - | - | - | - | - | - | - | - | false / panic (known item) |
| reflect map ops SetMapIndex/MapIndex/MapOf with NaN and -0 keys; StructOf/ArrayOf containing union as map key (misc6, misc7) | - | - | - | - | - | - | - | - | - | OK (bytes) |
| reflect ptr/slice/any/map args, atomic.Value CAS, Swapper, sort, IsZero/SetZero, Field.Set inside struct, reflect.Copy/Append (misc6) | - | ok | - | - | ok | - | - | - | - | OK |
| encoding/binary.Size (misc7) | - | - | - | - | - | - | - | - | - | 24 for an 8-byte union (field-wise, note only) |
