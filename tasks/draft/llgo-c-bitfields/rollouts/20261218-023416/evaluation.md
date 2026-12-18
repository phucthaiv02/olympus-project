# Đánh giá rollout thử — llgo-c-bitfields v2 — 2026-12-18 02:36–04:17

- Model sonnet[1m], **1,8 GB RAM / 4 CPU** (song song với jpype → pyjnius → gopherjs → hpy → cfr), rollout.sh bản `docker exec -d`. Agent tự kết thúc (success).
- Sequence length **413.436** (83% ngưỡng 500K), cửa sổ [367.642, 45.794], 1 compact, 215 request, 100 phút, 8,46 USD. (v1, 6 GB: 362.430, 64 phút.)

## 1. Agent dùng sequence length vào đâu
- Đọc 48 call, sửa từ call 49. 47 lần build, 107 lần chạy, **27 lần test, 12 lần đỏ** rải khắp 6/8 đoạn diễn tiến → thử-sai thật, chỉ lộ khi chạy (G10 đạt).
- ~50 file ở mọi tầng: `internal/packages/bitfield.go` (đọc tag, lỗi biên dịch), `ssa/bitfield.go` (+599: layout, masked load/store), `cl/bitfield.go`, `runtime/abi/bitfield.go` (+371, layout theo clang Itanium + MSVC), reflect (`type.go`, `value.go`, `call_bridge_ffi.go`), `runtime/alg.go` (==, hash), `mfinal_ffi.go`; test so với clang + fuzz layout.
- Phạm vi đúng description, không đi tắt; không có mẫu sẵn để chép.
- Phần bị thổi/ảnh hưởng bởi môi trường: wasm (tải WASI SDK bị chặn — đúng như platform), riscv64 lỗi không liên quan, vài lệnh test bị `killed` do máy tải nặng (`analysis.md` mục Môi trường); `reflect.Call`/`MakeFunc` với struct bit-field chưa chạy xong vì timeout. Không đáng kể so với tổng.
- `egress.log` của run này lẫn request của các run song song (proxy dùng chung): 39 pypi.org + 34 github.com đến từ hpy/pyjnius, không phải llgo.

## 2. Có đủ sequence length không
- 413K: trong khoảng 250K–500K; tăng so với v1 (362K) sau khi v2 thêm lỗi biên dịch/địa chỉ/`reflect.StructOf`. Con số do task tạo ra.
- Lưu ý chiều ngược lại: RAM/CPU một nửa làm vài lệnh bị kill/timeout; với 6 GB có thể ngắn hơn đôi chút.

## 3. Quyết định: Mode B (đào sâu)
- Bảng local-rollout: 250K–500K, agent làm đúng phạm vi, còn chỗ đào sâu → Mode B, rồi rollout lại.
- Chỗ đào sâu gợi ý (ngữ cảnh mà bản v2 của agent chưa kiểm/chưa đúng khi chạy, cùng một mục đích "bit-field đúng ở mọi nơi"): `reflect.Call`/`reflect.MakeFunc` và callback C→Go nhận/trả struct bit-field theo giá trị (phân loại ABI theo byte); `reflect.DeepEqual`/`Value.Equal` bỏ qua field `_`; `unsafe.Offsetof` của bit-field (quyết định rõ hành vi); struct bit-field lồng/embedded và mảng trong struct. Không thêm wasm/Windows (không kiểm được offline).
