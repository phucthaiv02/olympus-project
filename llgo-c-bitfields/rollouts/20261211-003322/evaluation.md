# Đánh giá rollout thử — llgo-c-bitfields (description v1, pilot)

- Model sonnet[1m], Claude Code 2.1.340, `ROLLOUT_MEMORY=6g`. Sequence length **362.430** (ngưỡng pilot 250K: ĐẠT; ngưỡng 4b 500K: chưa, 72%), 0 compact, 177 request / 177 tool call, 64 phút, 7,50 USD. Agent tự dừng (exit 0, tự báo xong).
- Agent làm gì: run 64, build 33 (build lại llgo), test 26 (8 lần đỏ, lần cuối sạch), read 23, edit 20, search 11; sửa lần đầu ở call 52 (29%). Context: 25% → 166K, 50% → 255K, 75% → 321K.
- Phạm vi diff: 2.534 dòng thêm, 29 file. Lõi: `ssa/bitfield.go` (453), `ssa/bitfield_layout.go` (235), `ssa/bitfield_source.go` (220), `cl/bitfield.go` (114), `runtime/abi/field.go` (90), reflect `type.go`/`value.go`, `runtime/internal/runtime/alg.go` (equality/hash), `ssa/{type,type_layout,memory,datastruct,globals,abitype,package*}.go`, `cl/{compile,import}.go`, doc. Test riêng: fuzz layout so với clang (400 struct × 11 target), fixture C `//go:linkname` (3000 lần ghi ngẫu nhiên, 0 lệch), `cl/_testgo/bitfield`.
- So với llgo-c-union (259K): dài hơn ~40% vì vòng thử đắt hơn (33 lần build lại) và agent tự dựng oracle clang hai tầng (layout + interop).
- Phủ ngữ cảnh: agent tự báo đã làm đủ danh sách trong description (con trỏ, gán kép, mảng/slice, literal cấp package, map, interface, generic, kiểu cục bộ, conversion khác tag, reflection, ==/map key). Không thấy làm tắt: không đổi test có sẵn để pass; các test fail còn lại là WASI SDK không tải được (môi trường).
- Giới hạn agent tự nêu (những chỗ description v1 chưa đòi, làm agent dừng sớm):
  - `reflect.StructOf` bỏ qua tag `bits`.
  - Tag sai (kiểu không phải số nguyên, N vượt số bit) → compiler panic, không báo lỗi biên dịch.
  - `&f.Level` → lỗi biên dịch (hợp lý); big-endian → panic.
  - `reflect` `Offset` = byte đầu chứa bit; setter ghi qua snapshot, `CanAddr()` false.
- Môi trường: 69 request bị chặn (50 proxy.golang.org, 19 github.com — WASI SDK), giống llgo-c-union; agent mất vài vòng nhưng không ảnh hưởng kết luận.
- Inflation: không thấy vòng lặp vô ích; 0 compact.

## Kết luận
- 250K ≤ 362K < 500K → Mode B (đào sâu). Hướng đào sâu lấy từ các giới hạn agent tự nêu, đều kiểm được trên linux/amd64: (1) `reflect.StructOf` phải tôn trọng `bits` (layout tính lúc chạy, equality/hash cho kiểu tạo động); (2) tag sai → lỗi biên dịch có vị trí, không panic; (3) lấy địa chỉ bit-field → lỗi biên dịch (nêu rõ).
- Rủi ro: thêm quá nhiều thì Orion không giải nổi; nhưng 362K của Sonnet với agent tự báo xong cho thấy còn dư địa.
