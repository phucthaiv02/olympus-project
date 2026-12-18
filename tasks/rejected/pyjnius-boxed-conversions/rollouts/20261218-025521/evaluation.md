# Đánh giá rollout thử — pyjnius-boxed-conversions v1 — 2026-12-18 02:55–03:06

- Model sonnet[1m], 1,8 GB RAM / 4 CPU (song song với llgo-c-bitfields). Agent tự kết thúc (success).
- Sequence length 102.334, 0 compact, 32 request, 10 phút, 1,00 USD.

## 1. Agent dùng sequence length vào đâu
- Đọc 12 call, sửa từ call 13: 5 file Cython (`jnius_conversion.pxi`, `jnius_export_class.pxi`, `jnius_proxy.pxi`, `jnius_utils.pxi`, `jnius.pyx`) + test; thêm 17 test, cả bộ 305 test pass.
- 12 lần chạy test, **0 lần đỏ**, chỉ 1 lần build. Bản đầu đã đúng ở mọi ngữ cảnh agent tự kiểm (G10 fail).
- Dừng: tự cho là xong (STOPPED_EARLY).

## 2. Có đủ sequence length không
- Không: 102K, xa 250K.

## 3. Quyết định: Mode A
- Đúng rủi ro đã ghi trong TASK.md: nhiều điểm sửa (P1 trên giấy ~11 ngữ cảnh) nhưng mỗi điểm vài dòng và tìm được bằng grep `isinstance(..., int)`, giống codechecker (87K).
- Oracle yếu (P2 vừa): luật ánh xạ kiểu nằm sẵn trong description nên agent kiểm theo description, không phải thử sai với JVM.
- Vòng build 92 s (P3) không cứu được khi bản đầu đã xanh.
