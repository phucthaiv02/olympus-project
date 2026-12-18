# Đánh giá rollout thử — hpy-weakrefs v1 — 2026-12-18 03:38–04:06

- Model sonnet[1m], 1,8 GB RAM / 4 CPU (song song với llgo-c-bitfields). Agent tự kết thúc (success).
- Sequence length 217.991, 0 compact, 95 request, 27 phút, 3,28 USD.

## 1. Agent dùng sequence length vào đâu
- Sửa từ call 13. 24 file: lõi `hpy/devel/src/runtime/ctx_type.c` (+244), `ctx_weakref.c` mới, autogen `public_api.h` rồi sinh lại wrappers cho universal / cpython / debug / trace; test mới 812 dòng.
- **47 lần chạy test, 14 lần đỏ** (đoạn 4–6 của diễn tiến) — khác jpype/pyjnius/gopherjs (0 đỏ): bản đầu sai lúc chạy thật (G10 đạt một phần). Nhưng đỏ dồn vào một file (`ctx_type.c`, layout/dealloc) và hết sau ~35 call.
- Autogen phủ hết 4 ABI/mode một lượt: phần "mọi ABI" của P1 thực tế đi qua một hook (sinh mã), chỉ phần layout/dealloc trong `ctx_type.c` là thử-sai.
- Môi trường: 55 request ra ngoài bị chặn (`pypi.org`, `github.com`): test `test/hpy_devel` (distutils) cần mạng để build isolation; agent bỏ qua, nói chưa xác minh. [MEDIUM] sửa Dockerfile nếu đi tiếp. Lỗi `pkg_resources` có sẵn.
- Dừng: tự cho là xong (STOPPED_EARLY).

## 2. Có đủ sequence length không
- Không: 218K < 250K, nhưng gần nhất trong đêm (trừ llgo) và là run duy nhất có thử-sai thật.

## 3. Quyết định
- Theo bảng: < 250K → Mode A. Ghi chú cho người dùng: nếu muốn cứu, Mode B chỉ đáng thử khi thêm được ngữ cảnh *layout/dealloc* mới (chỗ duy nhất agent đỏ), ví dụ kế thừa nhiều tầng giữa kiểu HPy và class Python, `HPyField` + GC chu trình, legacy type — không thêm API autogen.
