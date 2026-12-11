# Đánh giá rollout thử — tinygrad-complex-dtypes (description v1, pilot)

- Model sonnet[1m], Claude Code 2.1.340. Sequence length **278.845** (pilot 250K: ĐẠT sát; 500K: chưa, 56%), 0 compact, 106 request / 106 tool call, **32 phút**, 4,17 USD. Agent tự dừng (exit 0, tự báo xong). 26 request bị chặn (huggingface.co, download.pytorch.org, storage.googleapis.com — test có sẵn tải model/dữ liệu).
- Agent làm gì: run 48, edit 28, test 18 (chỉ 2 lần đỏ), read 4, build 4; sửa rất sớm (call 8, 8%). Diff chỉ **450 dòng thêm / 14 file**: `dtype.py`, `uop/{__init__,ops,spec,symbolic}.py`, `tensor.py`, `mixin/{complex (mới),elementwise,op,reduce}.py`, `renderer/cstyle.py`, `codegen/{__init__,rangeify}.py`, `test/runtime/test_complex.py`.
- Cách làm: thêm 2 op `IMAG` và `COMPLEX`, rồi viết toàn bộ toán phức (chia Smith, hypot cho abs, sqrt, exp, conj) bằng số học thực trong một file mới `mixin/complex.py`; kernel lưu `_Complex float|double`. Đây chính là **hook chung** mà ideation cho là không có: các bẫy P4 (chia tràn, abs tràn, nhánh cắt sqrt) đều nằm ở một file và biết trước từ kiến thức chuẩn (Smith, hypot) → bản đầu tiên gần đúng ngay.
- Bẫy dự đoán không xảy ra: vector hoá `_Complex` (agent không gặp lỗi clang đáng kể), `struct 'F'` (agent cho `data()` trả memoryview qua NumPy).
- Giới hạn agent tự nêu: `data()` không index được; `reciprocal`/`square` lệch ở denormal/tràn; `exp` với phần ảo ~1e30 sai (do sin/cos sẵn có); complex không có trong `DTYPES_DICT`.
- P3 yếu: không build, probe vài giây, oracle NumPy trong image (giống brython).

## Kết luận
- 279K sau 32 phút, tự dừng, diff nhỏ, ít vòng đỏ → ý tưởng dễ hơn dự đoán (ideation ước 350–650K). Mode B chỉ thêm được các ca biên hẹp (denormal, tràn của square, data()) — không đổi bản chất.
- Đề xuất: **Mode A (bỏ ý tưởng)**. Bài học: "không có hook chung" phải kiểm cả hook mà agent tự tạo được (thêm op mới rồi lower về số học thực trong một file).
