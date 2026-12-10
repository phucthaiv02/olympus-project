# Đánh giá rollout thử — brython-exception-context (v1 pilot)

- Model sonnet[1m], Claude Code 2.1.340, RAM 3 GB. Sequence length **247.547** (ngưỡng pilot 250K: thiếu ~2.500 — cận ngưỡng), 0 compact, 141 request / 142 tool call, 51 phút, 4,65 USD. Agent tự dừng.
- Agent: run 77, edit 57, read 3, search 2; sửa lần đầu ngay call 8. Diff 1.451 dòng ở 5 file www/src (ast_to_js.js, builtin_modules.js, py_exceptions.js, py_generator.js, py_utils.js): thay slot `$current_exception` mỗi frame bằng stack trạng thái như CPython.
- Agent tự viết fuzzer: so `brython-run` với `python3.15` trên ~400 chương trình sinh ngẫu nhiên, lặp tới khi hết khác biệt. Đây là vòng thử-sai thật (77 lần chạy), nhưng mỗi vòng ~1 s (P3 yếu) và oracle CPython nằm trong image cho phép agent tự kiểm hàng loạt.
- So với gopherjs (142K): dài hơn nhiều vì G13 thật (nhiều ngữ cảnh ở các đường code khác nhau), nhưng vẫn dưới 250K vì vòng thử rẻ.

## Kết luận
- 247K < 250K (cận ngưỡng) → theo bảng: Mode A. Tuy nhiên chênh lệch chỉ 1%, và hình dạng run tốt (thử sai nhiều vòng); người dùng quyết: bỏ, hay Mode B đào sâu (thêm ngữ cảnh mà bản của agent chưa phủ — cần đọc workspace.diff) rồi chạy lại pilot.
- Bài học: oracle nằm sẵn trong image + vòng rẻ → agent tự fuzz đến khi khớp, run tự giới hạn quanh 250K.
