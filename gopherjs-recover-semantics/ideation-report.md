# Ideation — gopherjs/gopherjs @ c70ca09561b7238dcd075e70118536113ab34acb (2026-12-18)

Repo: BSD-2-Clause, slot toàn platform 4/50, của mình 0/12, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need` không in). Commit mới nhất của `master` (`git ls-remote` 2026-12-18).

Không làm lại: `gopherjs-pointer-conversions` (chuyển đổi con trỏ), `gopherjs-evaluation-order` (thứ tự đánh giá), `gopherjs-runtime-errors` (thông báo lỗi runtime; pilot 142K: điểm phát lỗi grep được, thông báo chép được từ GOROOT). Tránh các gap hiển nhiên nhất (G4): Go 1.22 (nhánh `go1.22`, issue #1334), `embed` (#997, ghi ❌ trong `doc/packages.md`), `unsafe.Add` (#1130), negative shift (ghi trong `doc/compatibility.md`).

Cách làm: thay vì đoán, viết chương trình probe cho từng khái niệm ứng viên, chạy `go run` và `gopherjs run` trong image (container `--memory 1200m --cpus 2`), diff output. Tất cả probe và output ở `probes/` (`probes/run.sh`, `probes/out/*.gc|*.js`).

## Ứng viên

### 1. panic/recover theo đúng quy tắc của gc — CHỌN

- Chỗ thiếu: `$recover` (`compiler/prelude/goroutines.js:120`) đoán "được gọi trực tiếp bởi hàm deferred" bằng độ sâu stack JS; mọi frame JS phụ (proxy method, wrapper promoted, `$methodVal`, MakeFunc, wrapper defer builtin) làm lệch. Chuỗi panic thay thế (`panicStack`) sai khi hàm deferred panic.
- P1: 13/32 chương trình probe sai (lượt 2 `rd_*` thêm: `defer panic(...)`, method promote từ interface nhúng, double panic khi hàm deferred block, double panic trong goroutine → crash), mỗi cái một đường code: proxy method receiver giá trị qua interface (`compiler/functions.go:176-190`), promoted method qua field nhúng (`compiler/prelude/types.js:286-300`), method generic qua interface, method value từ interface (`prelude.js $methodVal`), method expression giá trị (`prelude.js $methodExpr` + `expressions.go:629`), `reflect.MakeFunc` (`natives/src/reflect/reflect.go:355`, `jsmapping.js`) kèm crash JS, `defer recover()` (`expressions.go:905 delegatedCall`), double panic và triple panic (`goroutines.js $callDeferred/$panic`, crash `Error: first`). 12 ngữ cảnh đang đúng phải giữ (con trỏ, field nhúng con trỏ, `reflect.Value.Call` không trong suốt, Goexit, panic(nil), defer block, helper sâu hơn → nil).
- P2: gc `go run` trong image; description không đưa output.
- P3: đo trong image cuối: `go install .` 10,9 s + `gopherjs run` sau rebuild 21,6 s + `go run` 2,0 s → ~35 s/vòng (image probe trước: 9,1 + 14,4 s).
- P4: (a) bù `$stackDepthOffset` từng wrapper tìm bằng grep → các wrapper ẩn (types.js, MakeFunc, generic) vẫn sai khi chạy; (b) nới điều kiện độ sâu → hỏng "helper → nil" và `reflect.Value.Call`; (c) đánh dấu frame tường minh → hàm deferred block được resume qua `$blk` mất dấu; (d) sửa double panic theo một thứ tự pop/push → triple/goroutine/Goexit sai.
- Trùng: PR #1222 (mở, 1 dòng, chỉ `defer recover()`), issue #1126/#1127 mở (maintainer, bug). Không có PR/nhánh cho phần còn lại.
- Gates: G13 PASS (rủi ro có hook chung `$recover`), G14 PASS (vừa), G15 PASS. Chi tiết `TASK.md`.

### 2. float32 luôn mang giá trị float32 — LOẠI (G13)

- Probe `probes/f32`: 13 dòng khác gc: `float32(int32/uint32/int)` không `$fround` (`compiler/expressions.go:1242-1245` chỉ round khi nguồn là float64), int64/uint64 → float32 double-rounding (bit sai), so sánh với phần tử `[]float32` (Float32Array tự round) sai, map key float32 nhân đôi, generic, interface ==, channel.
- Loại vì gần như mọi ngữ cảnh chung một hook (nhánh `isFloat(t)` trong `translateConversion`); chỉ thêm một helper làm tròn đúng 64-bit. P1 thật chỉ ~2 nguyên nhân.

### 3. Kiểu cục bộ trong hàm generic — LOẠI (G13, G4)

- Probe `probes/lg_*`: tên in sai `main.Box[int;]` (gc `main.Box[int]`) ở 9 chương trình (một chỗ format), compiler panic "requesting ID of instance ... that hasn't been added to the set" với `*L`, `[2]E`, `*Node` tự tham chiếu (một cơ chế `anonTypeDecls`), panic với alias `type A = []T`. Danh tính kiểu (==, map, type switch) đã đúng.
- Loại: ~3 nguyên nhân, nằm trong `compiler/internal/typeparams` + `decls.go`; là known-fail `typeparam/nested.go` và maintainer (Grant Nelson) đang làm generics liên tục.

### 4. Ngữ nghĩa giá trị (copy struct/array) — LOẠI (G3)

- Probe `probes/copy`: gán struct vào interface không copy (`box 1`, `unbox 1`), `range` trên array không copy (`range arr copy 100`); 10 ngữ cảnh khác đã đúng.
- Loại: issue #661 mở từ 2017 và PR #669 OPEN "[WIP] compiler: fix handling of struct, array and interface values" làm đúng việc này.

### 5. NaN trong key map kiểu array/complex — LOẠI (P1)

- Probe `probes/mapit`: `map[[2]float64]` và `map[complex128]` gộp các key NaN (keyFor dạng chuỗi); float, interface, struct NaN đã đúng; min/max/clear đã đúng.
- Loại: 2 ngữ cảnh, một hàm keyFor.

## Kết luận

Chỉ ứng viên 1 qua G13–G15. Rủi ro lớn nhất: agent tìm được cơ chế nhận diện frame tổng quát và viết một lượt (như runtime-errors 142K); và P3 chỉ ở mức vừa. Pilot bằng rollout thử trước khi viết test/solution.
