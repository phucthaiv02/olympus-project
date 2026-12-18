# llgo (xgo-dev/llgo): vòng tìm ý tưởng 2026-12-18 (dừng sớm, không tạo task)

Người làm: agent pilot đêm 2026-12-18, theo `_scout/creator-brief-2026-12-18.md`. Chỉ đọc code (clone sẵn `llgo-c-bitfields/llgo`, pin `03fc93dd4e8c0d1d71dffc53febdbbba601f461c`) và chạy `gh`; không build image, không chạy Docker.

Repo: `repo_check.sh` OK (873 stars, Apache-2.0, commit cuối 2026-12-17, HEAD `5a0771831749dc1bdbc65d8274d6c9f1238a6c83`). Slot: `REPO-SLOTS.csv` = 1/50 toàn platform, kiểm 2026-12-17, `slots.sh need` không in (còn hạn).

## Kết luận

Không có ý tưởng nào qua đủ G13–G15 mà không bị derivative với các task llgo đã có hoặc bị trùng code/PR. Không tạo thư mục task, không build image.

## Ý tưởng đã xét

| Ý tưởng | G13 (P1) | G14 (P3) | G15 (P2) | Lý do loại | Bằng chứng |
|---|---|---|---|---|---|
| `_Float16` qua `//llgo:link T llgo.f16` (từ `llgo-ideas.md`) | PASS | PASS | PASS (clang) | DROP derivative: cùng directive, cùng proposal #2954, cùng khung đăng ký/sizes/cabi/reflect với solution int128 đã accepted; upstream vẫn chưa có khung `//llgo:link` cho type (`git grep "llgo.i128"` rỗng) nên agent phải dựng lại đúng phần int128 | `recovered/llgo-link-type/solution.patch`; `_scout/llgo-ideas.md` mục ý tưởng 2 |
| `//llgo:align N` | RISK | PASS | PASS | DROP G3: PR #3029 "feat(structs): add explicit storage alignment markers" (`structs.Align8..64`, đi qua layout, LLVM storage, cấp phát, reflect, DWARF) đã có code, CLOSED 2026-11-11; runtime đã có cấp phát căn lề (`runtime/internal/runtime/aligned_alloc.go`) | `gh pr view 3029 -R xgo-dev/llgo` |
| Closure có capture làm callback C | DROP (một điểm `closureToNative`, `ssa/native_abi.go:198`) | PASS | DROP (gc không có, vòng đời trampoline là quyết định thiết kế) | Có mẫu libffi closure (`makefunc_ffi.go`, `syscall_windows_callback_llgo.go`) | `_scout/llgo-ideas.md` mục ý tưởng 4 |
| Hàm C variadic cài bằng Go (callback `...`, đọc `va_arg`) | RISK (lõi là một intrinsic va_arg) | PASS | PASS (clang) | DROP: chặn có chủ đích (`ssa/native_abi.go:246` "C variadic callbacks require a native function pointer"); proposal #3031 "C ABI ...any function types ... Go implementations" CLOSED completed; mảng variadic được làm liên tục (#2766, #2840, #2864, #2836); cần tự đặt API public mới (G7, công bằng) | `dup_search.sh xgo-dev/llgo "va_arg" "va_list" "variadic callback" "C variadic"` |
| Gọi/cài lớp C++ (vtable, Itanium ABI) | PASS | PASS | PASS (clang++) | DROP: repo không có bề mặt C++ (bindings C++ nằm ở llcppg, repo khác); phải tự thiết kế API; lõi là Itanium ABI của clang (G2) | `git grep -i vtable -- ssa cl internal/cabi` chỉ ra vtable của interface Go |
| SIMD 256-bit qua biên C, vector làm map key, libffi với vector | DROP (chỉ cabi/map) | PASS | RISK (`archsimd` của gc không so sánh được) | Phạm vi hẹp, giới hạn có chủ đích | `ssa/type.go:638`, `ssa/vector_map.go:70`, `reflect/call_bridge_ffi.go:53` |
| Biến TLS của C qua `//go:linkname` | DROP (một thuộc tính `thread_local` trên global phủ hết) | PASS | PASS | Một hook | |
| `testing/synctest`, escape analysis kiểu gc, callback từ thread C, `go:embed`, generic method Go 1.27, `signext/zeroext` | | | | Đã có trong repo | `runtime/SYNCTEST.md`, `doc/escape-analysis-comparison.md`, `runtime/internal/runtime/foreign_thread_gc.go`, `cl/embed.go`, `cl/_test127/genericmethod`, `ssa/native_abi.go:16` |

## Nhận xét chung

Repo phát triển rất nhanh (hàng chục PR/ngày, nhiều proposal được làm trọn), nên các chỗ thiếu "hiển nhiên" về interop C đều đã có code, PR hoặc quyết định. Các khái niệm còn trống (half/long double, `_BitInt`) đều đi qua khung `//llgo:link` của int128 nên bị derivative. Kể cả khi upstream tự cài khung `//llgo:link` cho type (#2954), `llgo.f16`/`llgo.f80` khi đó lại thành "thêm biến thể theo mẫu có sẵn" (G1). Đề xuất: dùng slot này cho repo khác.
