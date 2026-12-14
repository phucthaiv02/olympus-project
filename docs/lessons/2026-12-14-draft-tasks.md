# Bằng chứng cho task-generator hợp nhất (description + test + solution + Dockerfile) — bản nháp

Nguồn: `tasks/draft/llgo-c-union/CHECK-LOG.md` (viết tắt **L**, 1450 dòng, R1–R33) và `tasks/draft/gopy-func-values/CHECK-LOG.md` (viết tắt **G**, R1–R11).
Cách dẫn: `L R9/TQ1` = entry vòng R9 của llgo, lượt Test Quality 1. `§411`, `§864`, `§998`, `§1103` = các mục "Mẫu lỗi lặp lại" trong L (số dòng). G không có mục "Mẫu lỗi lặp lại".
Nhãn ở mục 3: **[ĐÃ CÓ §x#n]** = quy tắc đã ghi trong mục Mẫu lỗi lặp lại; **[ĐÃ CÓ entry]** = chỉ ghi trong một entry (bài học); **[MỚI]** = rút ra từ bằng chứng, chưa có trong log.

---

## 1. Các check platform đã từng FAIL: lý do (nguyên văn rút gọn) và cách đã sửa

### 1.1 Task Prompt Quality (descriptionQuality) — chỉ L FAIL (G luôn PASS: G R3, 12-12)
Mọi lần FAIL đều là `too_prescriptive` (major), suggestion cố định: "This description is too prescriptive — focus on behavior instead of implementation details. Write your description like how you would prompt an LLM."

| Lượt | Câu bị trích (rút gọn) | Ghi chú |
|---|---|---|
| L R2 (v2) | "Allow the `//llgo:union` directive to turn a struct type into a C union." | câu mở đầu, cú pháp do task tự đặt |
| L R3 (v3, gtx) | "Let's allow the `//llgo:union` directive to be placed right above the declaration of a struct type…" | vẫn câu mở đầu |
| L R4 (v4, gtx) | "I am calling a C library that uses unions from LLGo, and need to declare the Go type…" | câu đầu dù nội dung khác hẳn; nghi bộ phát hiện văn bản máy (2–5 s) |
| L R5 (v5, người dịch) | 3 comment: câu liệt kê ngữ cảnh "in `unsafe.Sizeof`, …"; "A Go pointer stored in a union must keep the object… / The program must produce the same results as an equivalent C program built with `clang`."; "This includes the size, the alignment, the offsets in structs, the value read through one field…" | câu mở đầu hết bị trích; bị trích vì liệt kê |
| L R27 (d4) | câu ví dụ `//llgo:union … union Value { … }` (giống d3 đã PASS) | trước đó 2 lần "Check could not complete. Please retry.", 5 lần "Server Error" |
| L R27 (d5) | câu reflection có 5 từ mới; "A Go pointer stored within a union must keep… The program must produce output equivalent to a C program…"; "The fields of a union can be integers … Values are stored the same way as unions in C…" | (2),(3) không đổi so với d3 PASS |
| L R30 (v13) | "For example, `//llgo:union` placed directly above `type Value struct { I int32; D float64; P *byte }` will give you a type similar to `union Value { int32_t i; double d; char *p; }` in C." | |
| L R31 (v14) | câu ví dụ lời thường + câu liệt kê kiểu field; "The fields in the union declaration assign names and types to each member of the union."; "Values are stored the same way as unions in C…" | |
| L R31 (v15) | 3 comment phủ gần hết bài (đoạn 2, đoạn 3, đoạn loại trừ) | TPQ chạy 2,7 s (so với 160 s lúc PASS 11/12) |

Bản PASS: v6 (L R6, người dùng tự viết, ít liệt kê); d3 (L R22, thêm đúng một cụm "…including when a function that takes or returns a union is called through reflection", 160 s); v16 (L R33, người dùng viết lại toàn bài giọng mô tả nhu cầu, ví dụ là khối ```go```, có đoạn loại trừ ở cuối, 111 s, "The prompt check found nothing to flag."). Kết luận ghi ở L R6 "3 lần FAIL với bản dịch gtx và bản liệt kê chi tiết; PASS với bản người viết", L R33 "các bản v9–v15 viết lại từ d3 đều FAIL…; bản viết theo giọng mô tả yêu cầu của người dùng thì PASS". L R31: TPQ từ 14/12 không ổn định, trích cả đoạn không đổi.

### 1.2 Prechecks
- **G R2 (v5) FAIL**: "Description contains non-ASCII character '' at position 26. Please use only ASCII characters." — 2 ký tự U+200B do sửa trên web. Sửa: xoá. (L R6/R16: description có 6 U+200B, không bị precheck chặn lúc đó nhưng người dùng yêu cầu xoá.)
- **G R2 Test patch sanity (observations/WARNING)**: "(1) _examples/funcvals_3fa2c9/funcvals.go is a non-test Go source file of about 360 lines … (2) test.sh depends on go-junit-report being present on PATH" → thêm comment fixture; `junit_report` có fallback python. "WARNING (no_irrelevant_changes): bind/callback_test.go removes the Variadic, SliceArg, ComplexArg and StringResult cases from TestPlainCFuncSupported … not replaced by an equivalent check." → chuyển test khỏi solution sang test.patch, thêm test mới chạy ở mode new. Observation còn lại: "a bare '--output_path' causes an unbound-variable error" (không sửa).
- **Dockerfile WARNING** (không chặn): L R2 "WARNING [version_pinning]: Unpinned apt packages … consider pinning exact versions such as llvm-22-dev=<version>" (chấp nhận, giống task int128 accepted); G R1 "WARNING [dependencies_installed]: … may fail on Debian 12 with an externally-managed-environment error…" (build vẫn thành công; lượt sau PASS).
- Lỗi thao tác: G R1 push bị từ chối "This submission is archived; restore it to edit it."
- `sequence_length_prediction` (L R2): "Orion runs on this task are not predicted to fall under 200K tokens." — G thực tế Orion 219.657 (G R2), tức dự đoán không đủ.

### 1.3 Scope Gate — chưa từng FAIL (L R2, G R1, G R3 đều pass). Lưu ý G R3: không cần chạy lại Scope Gate trong vòng SQ.

### 1.4 Verify Tests / Verify Solution / Verify Flakiness / Reward Hacking
- Verify Tests, Verify Flakiness, Reward Hacking: chưa từng FAIL (L R6, R17; G).
- **G R4 Verify Solution FAIL**: "./test.sh new must have every test passing once the solution is applied… Problematic tests (3): …TestFuncValues3fa2c9/nanobind/pycallables (failed)" — nanobind abort lúc thoát ("terminate called without an active exception"), phụ thuộc thời điểm: 3 lần chạy tay (root) PASS, verify (user thường, 5 backend song song) FAIL. Sửa (G R5): đếm `GopyInflight` trước khi kiểm cờ thoát, `atexit` nhả GIL và chờ lời gọi dở.
- **G R8 Verify Solution FAIL**: "./test.sh base must have no failed or errored tests on the base repo (test.patch only)… Problematic tests (1): …bind::TestPlainCFuncSupported (failed)" — test.patch đổi kỳ vọng của test có sẵn chạy ở mode base. Sửa (G R9): bỏ 4 case khỏi test base, chuyển sang test mới chạy ở mode new, `-skip` ở base.
- L R32 (local, đã lỡ push lên platform v1.13.1–v1.15.1): solution không biên dịch "`cl/union.go:30:2: "golang.org/x/tools/go/ssa" imported and not used`" sau khi xoá code; chỉ chạy gofmt trên Windows. Sửa: bỏ import, build trong image.

### 1.5 Solution Quality (SQ)
**L SQ1 (R6, 3 blocking)**
1. NaN: "direct == is true, but the same comparison through interfaces is false, and the struct used as a map key is never found" — `typeHasCheapMismatch` đệ quy vào member float. Sửa R7: struct `TFlagRegularMemory` so bằng byte.
2. C ABI sai khi union ở offset không chia hết 8: "The reference fixes the union's integer/float units as if the union started at offset 0". Sửa R7: phân lớp theo unit tại offset thật, dùng chung compiler + libffi (`UnionFloatUnits`).
3. `S(u)` union 8 byte → struct 16 byte cùng underlying đọc rác ("the second value changes between runs"). Sửa R7: union↔struct đi nhánh từng field.
- Non-blocking: hằng `nameUnion` nên vào khối const; `ast.Inspect` mọi node mọi file (nên lọc theo comment); chép fallback `p.sizes`.

**L SQ2 (R7, 1 blocking, hiệu năng code không dùng tính năng)**: "196-200 ms, about 10% slower… With the new branch in typeHasCheapMismatch changed to compare bytes (`return !memequal(p, q, t.Size_)`), the same program takes 155 ms against 191 ms" — bản sửa SQ1 dùng `t.Equal` làm so hai lần. Sửa R8: `memequal`. → SQ3 PASS.

**L SQ4 (R17, 1 blocking)**: struct ẩn danh không đánh dấu cùng field với union bị biên dịch như union — Received "`0 2 false 24 8` - writing p.D overwrote p.I and p.P"; Why "the compiler's type cache … keyed by type identity, while union-ness is keyed by field position". Non-blocking: khoá theo `token.Pos` trái với `types.Identical`; "Reflection rediscovers unions at run time by checking whether field offsets overlap … Emit an explicit marker"; `unionFields`/`isUnionStruct` trùng. Sửa R18: cache riêng cho union, `structHash` tiền tố "union", `TFlagUnion`, helper chung. → SQ5 PASS (0/0).

**L SQ6 (R23, PASS, 2 non-blocking clutter)**: "layoutSizes is declared to return types.Sizes, but both callers … discard the result"; "`st := typ.StructType()` is computed before the new `if typ.IsUnion()` early return". Sửa R24.

**G SQ1 (R3, 3 blocking)**
1. Hàm có 2 tham số func bị bỏ: Received "`two.Compose` does not exist … gopy: only one function signature arg allowed" → bỏ giới hạn trong `isPyCompatFunc`.
2. Hiệu năng callback có sẵn: "Each callback invocation makes 4.00 Go heap allocations (before the change: 0.00) and costs 1.33 us on capi (before: 0.59 us, 2.3x)…" (`reflect.MakeFunc`+`Call`) → sinh closure có kiểu.
3. SIGSEGV nhiều goroutine: "without locking the goroutine to its OS thread, Go may resume it on another thread" → `runtime.LockOSThread()` trước `PyGILState_Ensure`.
- Non-blocking: rò khi lời gọi lỗi trước khi Go lấy handle ("go._py_funcs holds 1001 entries"); `hasfun` không dùng; nhận diện func qua `unsafe`/`reflect.Value.Pointer()` (lặp lại ở mọi lượt sau, không bao giờ blocking).

**G SQ2 (R5, 3 blocking)**
1. cffi treo: "…cffi's lazy `make_accessor` … holds the non-reentrant `ffi._lock` … the module's gc callback `_gopy_gc_cb`… needs the same lock" → resolve hàm lib lúc import.
2. "`OverflowError: int too big to convert`" — `Py_BuildValue("k", val)` (unsigned long) → `PyLong_FromLongLong`.
3. Overhead "about 138 ns added per callback invocation" (1.17–1.56x) → bỏ lớp bọc `_PyFunc` khi không cần.
- Non-blocking: `__del__` lúc tắt interpreter; comment `if hasfun` còn sót.

**G SQ3 (R6, 1 blocking)**: "`Exception ignored in: <function S.__del__ …>` … `AttributeError: 'NoneType' object has no attribute 'DecRef'` (exit status 0). Every run on capi and pybindgen"; Why: test example so stdout+stderr → `def __del__(self, _decref=_pkg.DecRef)`. → SQ4 PASS (2 non-blocking).

**G SQ 12-14 (R8, 3 blocking, sau khi bản platform bị sửa ngoài log)**
1. "cffi, pybind11 and nanobind raise `AttributeError: module 'fpkg' has no attribute 'ApplyS'`" — `funcSupported` vẫn chặn → bỏ case đó.
2. cffi abort 8 thread: "Changing only that line … to `defer runtime.KeepAlive(ref)` makes 6 of 6 runs print `calls 24000 wrong 0`".
3. "11.40 us/call on pybind11 … about 15x and 21x the cost before the change … 8.7 us of each call goes into releasing callables" → finalizer không lấy GIL, dọn từ phía Python.
- Non-blocking: `strings.NewReplacer` `"..."` sau `"."`; tra handle hai lần; vòng chờ 1 ms × 1000 cứng.
→ PASS (R9) với 5 non-blocking, đáng chú ý: "`GOPY_BACKEND=cffi go test -run 'TestCallbackRvalGIL|TestBindCallbacks' .` fails" (reviewer SQ chạy test có sẵn với **chỉ solution**, không có test.patch); "`Apply(f, i)` … 10.4 us/call against 2.72 us/call before".

### 1.6 Test Quality (TQ, verifyFairness)
Mọi blocking đều có dạng "A solution that <lối tắt cụ thể> passes every test, yet <hành vi sai quan sát được>".

**L**
- TQ1 (R9, 3): literal package-level set member `bool` ("writes 0 for a `true` bool member passes every test"); literal package-level set member struct có field offset ≠ 0 ("writes every field of a struct member at offset 0"); union có member embedded ("ignores the directive when the first member is embedded"). Non-blocking: comment trỏ `layoutNames` không tồn tại; `make([]uint64, len(got)+1)` che tràn; bảng 2048 phần tử không lý do; helper chép ở 2 package. Sửa R10.
- TQ2 (R10, 2): literal package-level member 16-bit ("writes only 1-, 4- and 8-byte scalars"); GC với bộ nhớ cấp phát theo metadata kiểu ("`reflect.New(GCRef type)` or `reflect.MakeSlice([]GCRef)` storage are collected"). Sửa R11 theo cả lớp (thêm reflect.Append, MakeMap, `[]any`).
- TQ3 (R11, 1): "No test passes to or returns from C a union whose struct member is made only of floating-point fields". Sửa R12 theo cả lớp eightbyte.
- TQ4 (R12, 1): reflect.Call với union có member struct trộn float/int ("returns NaN instead of -2.5"). Sửa R13.
- TQ5 (R13, 1): "No test passes or returns a 2-byte-aligned union, such as Mixed or Odd, through reflect.Value.Call… describes union storage only in 4- and 8-byte units". Sửa R14 theo cả lớp: mọi union × C ABI × reflect.Call.
- TQ6 (R14, 1): "No test declares a union whose embedded member is a pointer type or a type from another package… recognizes an embedded union member by the position of its type expression". Sửa R15: `*T`, `pkg.T`, `*pkg.T`, `G[T]`, đầu/cuối.
- TQ7 (R15) PASS, non-blocking: "The expected value of each table row is derived from its label: `if s.name[:6] == "sizeof"`…".
- TQ8 (R19, 1, sau khi solution đổi): "No test uses a union inside a struct that also has a string, float or interface field as a map key or in an interface comparison… run-time struct equality that compares the union member field by field" + 2 clutter nhãn bảng. Sửa R20 theo cả lớp (6 dạng struct × 5 đường). → TQ9 PASS 0/0.

**G**
- TQ1 (R9, 2): "…skips the PyEval_SaveThread/PyEval_RestoreThread pair … `m.Async()(lambda x: x + 1)` hangs forever under capi and pybindgen"; "registers each python callable in a module-level table … and never removes it passes every test". Non-blocking: `except TypeError: pass` không phân biệt backend; test gọi hàm nội bộ `funcSupported`; harness riêng trong `_examples/` (`go list ./...` bỏ qua); chờ theo thời gian thực/goroutine chạy mãi. Sửa R10.
- TQ2 (R10, 2): "python class for a func type has no __del__ … leaves 1000 handles registered… passes all the tests"; "generates python classes only for the bound package's own func types, so `func Canceler() context.CancelFunc` fails…". Non-blocking: `exec.Command` không deadline; `subprocess` không timeout; `time.sleep(0.01)` poll; vẫn gọi `funcSupported` nội bộ. Sửa R11 (kết quả chưa có).

### 1.7 Agent runs / tiêu chí (stage 7) và các lỗi fairness
- G R2: Orion giải tính năng ở 219.657 < 256K, 47/47 test mới; FAIL_REGRESSION vì sửa 4 unit test có sẵn (bị khôi phục khi chấm). Trajectory: vị trí sửa grep được ngay ("only one function signature arg allowed", `TODO: not handling yet`), 80% token là đọc code → Mode B mở rộng sang hành vi chỉ lộ khi chạy (giữ callable, goroutine khác).
- L R21 (d2): 0/9 giải; 8/9 không làm reflect.Call vì description d2 không có chữ "reflect" (run 3: "direct `//go:linkname` calls (the user's explicit requirement) use the implemented CABI path"). Regression bẫy `stackRootOffsets` (đổi receiver + sửa test có sẵn) 5/8 Orion; eval: "agent-induced regression, not … a verifier defect".
- L R25 (d3, thêm cụm reflection): 4/4 Orion pass 31/31 test mới; 1/4 PASS_LEGITIMATE (25%), 3/4 FAIL_REGRESSION. FP check: hợp lệ.
- L R26: test `TestReflectConvertsAUnionAsTheCompilerDoes` đòi quy ước chỉ có trong doc của reference ("Reflection agrees: `ConvertibleTo` and `AssignableTo` report true exactly in the first case") → fail 8/9 theo **hai hướng ngược nhau** = unfair. Sửa R30: bỏ test + code solution liên quan, thêm câu loại trừ. Test `Writing` (`[0]byte` tail) hợp lệ nhưng ngách; `armabi` (ARM) không có trong description.
- Trial QA: chưa chạy ở cả hai task.

---

## 2. reference-only (skill bỏ sót) và skill-only (báo nhầm/quá mức) — gom theo mẫu

### 2.1 Bảng đếm theo lượt
| Lượt | match | reference-only | skill-only |
|---|---|---|---|
| L SQ2 (R7) | 0 | 1 | 6 |
| L SQ3 (R8) | 0 | 0 | 11 |
| L SQ5 (R18) | verdict khớp | 0 | 7 |
| L SQ6 (R23) | 1 | 1 | 4 |
| L TQ1 (R9) | 2 (non-blocking) | 5 | ~5 |
| L TQ2 (R10) | 0 | 2 | 5 |
| L TQ3 (R11) | 0 | 1 | 5 |
| L TQ4 (R12) | 1 | 0 | 8 |
| L TQ5 (R13) | 0 | 1 | 7 |
| L TQ6 (R14) | 0 | 1 | 4 |
| L TQ7 (R15) | 0 | 1 (clutter) | 5 |
| L TQ9 (R20) | verdict lệch | 0 | 9 |
| G SQ1 (R3) | 2 + 1 non-blocking | 1 | 5 |
| G SQ3 (R5 review lượt 2) | 0 | 1 | 10 |
Tổng ~ reference-only 15, skill-only ~90. G TQ: không có review local để đối chiếu (review dừng, G R10).

### 2.2 Mẫu reference-only (skill bỏ sót)
- **RO-1 Ô chưa phủ theo một trục mà bảng review không có** (8): độ rộng số nguyên 2 byte (L TQ2), căn lề/cỡ 1–2 byte (L TQ5), dạng cú pháp embedded `*T`/`pkg.T` (L TQ6), member embedded trong union (L TQ1), member bool/struct-offset≠0 ở literal package-level (L TQ1 ×2), member struct toàn float ở C ABI (L TQ3; review tq0 F5 đã thấy nhưng xếp NOT BLOCKING). Nguồn: §864#2.
- **RO-2 Đường runtime thứ hai đọc metadata kiểu** (1+1): GC qua `reflect.New/MakeSlice` (L TQ2, review kết luận sai hướng); TQ8 (equality runtime) là ô review từng nêu rồi tự hạ hạng.
- **RO-3 Hồi quy hiệu năng cho code không dùng tính năng** (1 reference-only, L SQ2) — cùng mẫu là blocking ở G SQ1#2, G SQ2#3, G SQ12-14#3 (tổng 4 blocking hiệu năng trên 2 task). Nguồn: §411#1.
- **RO-4 Tổ hợp tham số / arity** (1): hàm có 2 tham số func (G SQ1#1) — review không probe.
- **RO-5 Vệ sinh lúc tắt tiến trình** (1): `__del__` lúc tắt interpreter in ra stderr (G SQ3); review chỉ đo việc dọn registry (F8), không đo hậu quả lúc thoát.
- **RO-6 Chất lượng code của test/solution (clutter)** (4): comment `layoutNames`, helper chép lặp (L TQ1), giá trị kỳ vọng suy từ nhãn (L TQ7), `StructType()` trước early return (L SQ6). Review trước R20 không được yêu cầu xét clutter.

### 2.3 Mẫu skill-only (platform không báo)
- **SO-1 Hành vi qua thao tác prompt không nêu** (lặp nhiều nhất): `(*S)(&u)` (nêu 4 lần), `reflect.Value.Equal` (3 lần), `ConvertibleTo`/`reflect.Convert`, `T(anon)` giữ field cuối, `encoding/binary.Size` — chưa bao giờ bị báo (L R7, R8, R18, R23). Nguồn: §411#3, §998#3.
- **SO-2 Target ngoài image** (arm64/wasm/riscv, L R8 N1/N2) — LOW là đúng.
- **SO-3 Lỗi có sẵn, không do diff** (libffi ≥6 aggregate, L R23 E1; cffi `__del__` có sẵn G R11) — platform bỏ qua.
- **SO-4 Ô test "có thể ngoài phạm vi"**: kiểu local/generic union, alias/defined type, nhiều tên một dòng, MakeFunc (L R9 F1 HIGH, R14 F2, R15 F2/F3) — không bị báo. Nguồn: §864#3.
- **SO-5 Mutant sống nhưng chỉ vi phạm điều prompt nói ngầm** (M1c, L R20) → platform PASS. Nguồn: §1103#3.
- **SO-6 Dự đoán thêm một vòng blocking không xảy ra** (L R15 F1 `cu.GPair[int32]`, L R23 2 ứng viên) — kiểm tra xong khi platform PASS.
- **SO-7 Static gate / local precheck báo nhầm**: language/category theo tên hiển thị, "build step added in test.patch" (`go build ./cmd/llgo` mode new), "pip install without '--no-deps -e .'" cho repo Go, WARN "out-of-scope sentence" (L R2, R30; G R1).
- **SO-8 (quan trọng) skill-only về sau thành blocking** — 4 ca: (a) danh tính union vs cache theo identity: review L R7 HIGH → L SQ4 blocking; review TQ L R10 F2 "struct thường cùng field" → cùng lỗi; (b) NaN trong struct chứa union qua runtime: review nêu HIGH 3 lần (L R11, R13, R14), bị hạ theo §864#3 → L TQ8 blocking; (c) G review lượt 2 F1 `KeepAlive` trước `_call` (probe 15/15) → G SQ12-14 blocking[1]; (d) G F3 `funcSupported` → G SQ12-14 blocking[0]. Tức là platform lấy mẫu không tất định; một lỗi có repro cụ thể trong ngữ cảnh prompt nêu là lỗi tiềm ẩn, sớm muộn sẽ bị chặn. Nguồn: §1103#1 (một phần).

---

## 3. Quy tắc sinh (generation rules)

### 3.1 Description
- **D1 Viết giọng người nhờ việc, không giọng đặc tả; không dịch máy.** Mở đầu bằng nhu cầu/hiện tượng của người dùng, không bằng "Allow directive X" khi X là cú pháp do task tự đặt. gtx + liệt kê FAIL 4 lần; bản người viết PASS. — L R2–R6, R33. [ĐÃ CÓ entry L R6 "Bài học"; R33 ghi chú]
- **D2 Không liệt kê ngữ cảnh/API/kiểu field thành danh sách; gom ở mức nhóm** (như task int128 accepted: "runtime (copies of map, panic values, reflection), generic, literal"). Các câu bị trích: liệt kê `unsafe.Sizeof, …`, "This includes the size, the alignment, the offsets…", "The fields of a union can be integers…", "The fields in the union declaration assign names and types…". — L R5, R27, R31. [ĐÃ CÓ entry L R5]
- **D3 Hạn chế chuỗi "must … / The program must produce …" liên tiếp và cặp ánh xạ code Go ↔ code C trong một câu.** Câu ví dụ inline `type Value struct{…}` ↔ `union Value{…}` bị trích ở d4, v13; v16 PASS khi ví dụ là khối ```go``` trong bài viết giọng người dùng. — L R27, R30, R33. [MỚI]
- **D4 Mọi hành vi mà hidden test đòi phải truy ra được từ một cụm trong description, đặc biệt các API/đường mà agent có thể cho là "không được yêu cầu".** Thiếu chữ "reflect" → 8/9 run bỏ reflect.Call; thêm một cụm → 4/4 làm đúng. Đọc grep: mỗi package/API mà test gọi (reflect, Convert, ARM…) phải có từ tương ứng trong description. — L R21, R22, R25, R26 (armabi). [MỚI — chỉ có trong entry]
- **D5 Không để hidden test phụ thuộc quy ước chỉ có trong doc/thiết kế của reference.** Nếu một hành vi có hai hướng hợp lý (ConvertibleTo true/false), hoặc nói rõ trong description, hoặc bỏ test + bỏ code reference tương ứng + thêm câu loại trừ. Dấu hiệu: run fail theo hai hướng ngược nhau. — L R26, R30. [MỚI]
- **D6 Phần loại trừ: không loại trừ sớm/dài; nếu cần, một đoạn riêng ở cuối theo giọng task accepted** ("… is outside the remit of this task"). Đoạn loại trừ 12 mục ở v1 làm yếu phạm vi; v16 PASS với đoạn loại trừ cuối. Static gate WARN "out-of-scope sentence" chấp nhận được. — L R1, R2, R31, R33; G R3. [ĐÃ CÓ entry L R2 "đoạn loại trừ chỉ thêm sau khi có test/solution"]
- **D7 Chỉ ASCII, LF; quét U+200B/—/U+2014 sau mỗi lần dịch hoặc sửa trên web.** — G R2 (precheck FAIL), L R6, R16; G R2 (U+2014). [MỚI]
- **D8 Viết đúng một lần, sửa tối thiểu.** Mọi sửa description làm stale TPQ, SQ, TQ, RH, Scope Gate, prechecks và mọi run; TPQ từ 14/12 không ổn định (2,7 s, trích cả đoạn không đổi). — L R16, R22, R31. [MỚI]
- **D9 Độ khó/độ dài: phạm vi phải gồm hành vi chỉ lộ khi chạy (concurrency, vòng đời, ABI, ngữ cảnh thứ hai), không để lộ chỗ sửa bằng grep (thông báo lỗi, TODO).** Orion xong ở 219.657 khi chỗ sửa grep được; rollout local thổi phồng độ dài (~25%). Mục tiêu: Orion ≤25%, run Orion ≥256K. — G R2 (phân tích trajectory), G R3. [MỚI]
- **D10 Mọi câu trong description phải có test phủ; mọi assertion trong test dựa trên một câu.** Lập bảng câu → test khi sinh. — L R2 build ("Mọi khẳng định trong test đều dựa trên một câu"), G R1/R2 quality-check. [ĐÃ CÓ entry]

### 3.2 Test
- **T1 Dựng ma trận tích Đề-các ngay từ đầu: (mọi đường cài đặt riêng) × (mọi trục thuộc tính), phủ cả lớp chứ không từng ô.** Đường: compiler, runtime equality/hash, reflect, cầu libffi/C ABI, static init/literal package-level, cấp phát theo metadata kiểu (GC), mỗi backend. Trục: kiểu member, độ rộng số nguyên 1/2/4/8, căn lề 1/2/4/8 và cỡ lẻ, vị trí trong aggregate (offset lẻ, vắt biên 8 byte), lớp eightbyte (toàn float, trộn), dạng cú pháp khai báo (`T`, `*T`, `pkg.T`, `*pkg.T`, `G[T]`, đầu/cuối), named type của package khác. Bằng chứng: L TQ1→TQ6 mỗi vòng lộ một ô; hai vòng phủ cả lớp (R14, R15, R20) không bị báo lại; G TQ2 (`context.CancelFunc`). [ĐÃ CÓ §864#1, #2; §1103#2]
- **T2 Mỗi ô có một mutant viết theo đúng lối tắt "A solution that … passes every test" và phải chạy được trong image; test mới phải bắt, test cũ không cần bắt; phân biệt bắt "tình cờ" (do padding).** — L R12–R15, R20 (M1/M1b/M2), G R11 (mutant `__del__`=pass). [ĐÃ CÓ §864#5, §1103#4]
- **T3 Phủ mọi đường runtime đọc metadata kiểu**: `reflect.New/MakeSlice/Append/MakeMap`, boxed `[]any`; equality runtime tổng quát của struct chứa tính năng cạnh field không phải regular memory (string/float/interface/complex) qua `map[K]`, `any ==`, `map[any]`, mảng. — L TQ2, TQ8, R11, R20. [ĐÃ CÓ một phần §864#2 (ngữ cảnh thứ hai), §1103#1]
- **T4 Không hạ hạng ô có mutant cụ thể vi phạm điều prompt nói thẳng, kể cả khi platform từng bỏ qua.** — L TQ8 (sau 3 lần review nêu). [ĐÃ CÓ §1103#1; mâu thuẫn với §864#3 — §864#3 đã bị bác bỏ]
- **T5 Test vòng đời và concurrency**: giải phóng khi phía kia bỏ (đếm handle/weakref trước–sau), chờ callable trên goroutine khác (không deadlock), nhiều goroutine/thread, thoát sạch (exit 0, stderr rỗng) trong tiến trình con. — G TQ1, TQ2, R4, R6–R7. [MỚI]
- **T6 Test có sẵn chạy ở mode base không được đổi kỳ vọng sang hành vi mới; kỳ vọng mới đặt ở test mới chạy ở mode new (`-skip` ở base).** — G R8 (Verify Solution FAIL), G R2/R9. [MỚI — chỉ có trong entry]
- **T7 Tránh sửa test có sẵn trong test.patch; nếu buộc phải (hành vi cũ trái description) thì đổi kỳ vọng, không bỏ assertion, và chỉ chấp nhận khác biệt theo đúng backend.** — G R3 (static gate WARN), G TQ1 non-blocking (`except TypeError` không phân biệt backend). [MỚI]
- **T8 Chất lượng code test (non-blocking nhưng rẻ, nên làm ngay khi sinh):** cột `want` thay vì suy từ nhãn; helper dùng chung đặt một chỗ, không chép giữa package; giải thích hằng/kích thước lạ (bảng 2048 → 48); hàm C tham chiếu trả số lượng thay vì buffer dư; comment không trỏ tên không tồn tại; kiểm hành vi quan sát được chứ không gọi hàm nội bộ (`funcSupported`); `exec.CommandContext`/`subprocess timeout`; tránh chờ theo thời gian thực và goroutine chạy mãi; harness nằm chỗ `go list` thấy; thông báo lỗi in đủ giá trị. — L TQ1, TQ7, TQ8, R20 review; G TQ1, TQ2. [MỚI — §864#6 chỉ nói "không cần sửa ở vòng cuối"]
- **T9 Mỗi test phải fail với ít nhất một lời giải thiếu hợp lý** (test reflcall chỉ dùng union lớp INTEGER pass ở 8/8 run không làm tính năng). — L R21 (đếm lại). [MỚI]
- **T10 test.sh chạy được `--network none`**: skip test tải mạng (WASI SDK) ở base; không phụ thuộc go-junit-report trên PATH (fallback); kiểm đối số `--output_path`; giữ exec bit 100755; fixture non-test lớn có comment. — L R2 build, G R2. [MỚI]
- **T11 Không viết test cho ngữ cảnh/target description không nêu** (ARM IR, conversion) và cẩn trọng với ca quá ngách (`[0]byte` tail) — Trial QA có thể coi là unfair. — L R26. [MỚI]
- **T12 Bẫy regression "test có sẵn bị khôi phục khi chấm"** (agent sửa test có sẵn) là lỗi của agent theo eval, không phải unfair — không cần chặn, nhưng đừng dựa độ khó vào nó. — L R21, R25 HIGH; G R2. [MỚI]
- **T13 Test hiệu năng không thêm** (đo thời gian gây flaky); lỗi hiệu năng chỉ sửa ở solution. — L R7 SQ2. [ĐÃ CÓ entry]

### 3.3 Solution
- **S1 Không làm chậm đường nóng dùng chung cho code không dùng tính năng; benchmark trước/sau** (lấy lần nhanh nhất, chạy xen kẽ). Platform chặn ở ~10% (L SQ2), và chặn chi phí mỗi lời gọi tăng 1.17–21x hoặc thêm cấp phát heap (G SQ1#2, SQ2#3, SQ12-14#3). Non-blocking khi chỉ đường dùng tính năng chậm hơn (G R9 NB[2]). [ĐÃ CÓ §411#1]
- **S2 Khi sửa code runtime dùng chung theo một finding, kiểm cả ngữ nghĩa lẫn chi phí cho mọi kiểu khác đi qua cùng nhánh.** — L SQ1→SQ2. [ĐÃ CÓ §411#2]
- **S3 Danh tính tính năng phải nhất quán với mọi cache/khoá theo `types.Identical`, chuỗi kiểu, tên symbol; grep hết ngay từ đầu; dùng cờ tường minh (TFlag) thay vì đoán (offset chồng nhau, so tên `*_FromCallable`).** — L SQ4, R7 review, SQ4 NB; G SQ3/SQ4 NB. [ĐÃ CÓ §998#1]
- **S4 Một quy tắc cài một lần, dùng chung mọi đường (compiler + reflect/libffi; mọi backend); sửa mọi đường đồng thời** (NaN: compiler đúng, runtime pre-check sai). — L SQ1. [ĐÃ CÓ §998#2]
- **S5 Tính thuộc tính trong ngữ cảnh thật** (phân lớp ABI tại offset thật trong aggregate ngoài cùng, không tại offset 0) — L SQ1#2; agent cũng mắc (L R21 Orion #4, Vega #1). [MỚI]
- **S6 Xử lý hoặc từ chối mọi chuyển đổi/aliasing giữa kiểu tính năng và kiểu thường cùng underlying** (`S(u)`, struct ẩn danh trùng field). — L SQ1#3, SQ4. [MỚI]
- **S7 Không để giới hạn nhân tạo/bỏ qua lặng lẽ** ("only one function signature arg allowed", `funcSupported` bỏ hàm) — platform probe tổ hợp tham số và backend. — G SQ1#1, SQ12-14#1. [MỚI]
- **S8 Concurrency/FFI:** `LockOSThread` quanh GIL; `defer runtime.KeepAlive` (không đặt trước lời gọi); không resolve lười dưới khoá trong callback GC; finalizer không lấy GIL; đúng độ rộng số nguyên C (`PyLong_FromLongLong`, không `"k"`); thoát an toàn khi còn thread đang gọi. — G SQ1#3, SQ2#1–2, SQ12-14#2–3, R4–R5. [MỚI]
- **S9 Không in gì ra stderr lúc tắt** (`__del__` bind sẵn hàm qua default arg) vì test example so stdout+stderr. — G SQ3. [MỚI]
- **S10 Clutter = non-blocking nhưng sửa ngay khi sinh:** không bỏ giá trị trả về (đổi tên `ensure…`); tính sau early return; không helper trùng; hằng vào khối const; không chép fallback; xoá biến/field/comment chết (`hasfun`); thứ tự key `strings.NewReplacer`; không tra handle hai lần; không hằng số chờ cứng; lọc trước khi duyệt AST toàn bộ. — L SQ1 NB, SQ4 NB, SQ6; G SQ1–SQ12-14 NB. [MỚI]
- **S11 Không dựa vào chi tiết nội bộ runtime (`unsafe` đọc data word của interface)** — non-blocking 5 lượt liên tiếp ở G, nên tránh nếu có cách khác. — G SQ1–R9. [MỚI]
- **S12 Solution không chứa file test; reviewer SQ chạy test có sẵn với chỉ solution** — hành vi mới phá test có sẵn thì ghi nhận (non-blocking), nên giữ hợp đồng nội bộ mà unit test có sẵn kiểm khi có thể. — G R2, R3 (giữ `cbLit`, `argCallExpr`…), G R9 NB[0]. [MỚI]
- **S13 Sau mọi lần xoá/sửa code, build + vet trong image trước khi lưu version/push; gofmt không đủ.** — L R32. [ĐÃ CÓ entry L R32 "Bài học"]
- **S14 Doc trong solution không được định nghĩa quy tắc mà hidden test dựa vào nhưng description không nêu.** — L R26. [MỚI]
- **S15 Sửa luôn lỗi có repro cụ thể trong ngữ cảnh prompt nêu, kể cả khi platform chưa báo** (SO-8: 4 ca về sau thành blocking). Các lỗi ngoài ngữ cảnh prompt (unsafe cast, `Value.Equal`, target khác) để MEDIUM/LOW. — L R7→SQ4; G F1/F3→SQ12-14. [MỚI; mâu thuẫn một phần với §998#3]

### 3.4 Dockerfile
- **F1 Chạy được offline (`--network none`)**: làm ấm cache module/sumdb bằng một bước build thật (G R1: "module lookup disabled by GOPROXY=off" khi bỏ smoke test → thêm `gopy build`); tải sẵn tài nguyên test cần (WASI SDK) hoặc skip trong test.sh. — G R1, L R2. [MỚI]
- **F2 Pin version pip; WARNING apt unpinned/PEP 668 là soft, chấp nhận nếu build xanh.** — L R2, G R1. [MỚI]
- **F3 Cùng repo + commit với task accepted → dùng lại Dockerfile byte-identical.** — L R1. [MỚI]
- **F4 Cân nhắc cache build nặng (C++ backend) để vòng thử của agent rẻ; nhưng vòng thử rẻ làm giảm sequence length** — cân bằng với D9. — G R1, R2. [MỚI]
- **F5 Đổi Dockerfile/base image ⇒ image mới ⇒ mọi kết quả local (verify, rollout) hết hiệu lực; ghi tag + image id.** — G R1 (MEDIUM), L R8/R18. [ĐÃ CÓ CLAUDE.md]
- **F6 Fixture dùng chung giữa các tiến trình test song song (thư viện tĩnh cgoldflags) có thể thành environment blocker.** — G R2 MEDIUM. [MỚI]

### 3.5 Quy trình tự kiểm trước khi push lần đầu
1. **Verify trong image** `verify.sh --repeat ≥2` (`--network none`, user thường): base pass có/không solution; new fail hết không solution, pass hết có solution; base/new rời nhau; 0 flaky. Task có concurrency/thoát: stress riêng ≥40 lần song song (G R4: chạy tay root PASS, verify FAIL). [ĐÃ CÓ entry]
2. **Build + vet** sau mỗi lần sửa solution (S13). [ĐÃ CÓ entry L R32]
3. **Review solution độc lập có probe** (subagent không đọc test): bảng construct × ngữ cảnh prompt; trục danh tính/cache, ngữ cảnh thứ hai, căn lề/cỡ, nhận diện cú pháp; benchmark chương trình KHÔNG dùng tính năng; stress concurrency; thoát tiến trình; tổ hợp arity tham số; clutter. [ĐÃ CÓ §411#1, §998#1, L R18 prompt 4 trục; MỚI: arity, thoát, clutter]
4. **Review test độc lập có chạy mutant**: liệt kê đường × trục (T1), một mutant mỗi ô, xét clutter (T8); review chỉ đọc kém hơn rõ rệt. [ĐÃ CÓ §1103#4]
5. **Hiệu chỉnh mức**: HIGH = sai output trong ngữ cảnh prompt nêu thẳng, hồi quy cho code không dùng tính năng, chi phí ≥~10%/lời gọi, crash/treo/stderr; MEDIUM = thao tác prompt không nêu hoặc chỉ ngầm định (M1c, `(*S)(&u)`, `Value.Equal`); LOW = target khác, lỗi có sẵn. Không hạ HIGH chỉ vì platform từng bỏ qua (L TQ8; G F1/F3). [ĐÃ CÓ §411#3, §1103#1, #3; §864#3 bị bác]
6. **Đối chiếu description ↔ test hai chiều** (D4, D5, D10): grep tên API/package trong test so với description; mỗi quy ước của reference có hai hướng hợp lý → nói rõ hoặc bỏ. [MỚI]
7. **Kiểm text description**: ASCII, LF, không U+200B, không liệt kê, không chuỗi "must", câu mở đầu là nhu cầu người dùng (D1–D3, D7). [MỚI]
8. **Static gate**: bỏ qua các báo nhầm đã biết (language/category tên hiển thị; "build step" khi test.sh build ở mode new; pip heuristic cho repo không phải Python; out-of-scope WARN). [MỚI]
9. **Ước lượng độ khó** bằng đọc trajectory/rollout: chỗ sửa có grep được không, Orion có xong < 256K không; rollout local thổi phồng (G R2). [MỚI]
10. **Thao tác push**: `git pull` + `shipd problems pull` so byte trước khi sửa và trước khi push; chỉ push file đổi (`--test-patch-file`/`--solution-patch-file`) để không làm stale; `run-check` trả `"waiting": true` thì không gọi lại; không tự chạy lại Scope Gate trong vòng SQ. [ĐÃ CÓ §411#4, §998#5, §1103#5; G R3]

### 3.6 Mâu thuẫn trong các mục "Mẫu lỗi lặp lại" cần sửa khi đưa vào skill
- §864#3 ("ô review đã nêu ≥2 lần mà platform bỏ qua thì hạ xuống MEDIUM") bị bác bởi L TQ8 (§1103#1) và G SQ12-14 (F1, F3 từng skill-only).
- §998#3 ("skill-only bền vững nên để MEDIUM/LOW") đúng cho thao tác ngoài prompt (`(*S)(&u)`, `Value.Equal` — không bao giờ bị báo), sai cho lỗi trong ngữ cảnh prompt (identity → SQ4). Phân biệt theo "ngữ cảnh prompt nêu thẳng hay không", không theo "platform đã bỏ qua mấy lần".
