# Đánh giá rollout local — networknt-draft3 v1.1 — 2026-12-09

- Model: sonnet[1m]; sequence length **125.852** (ngưỡng 500.000, đạt 25%); 1 cửa sổ, 0 compact; 34 request; 10 phút; 1,09 USD.
- Kết luận: **FAIL → Mode A** (< 250K, và agent làm gần đủ phạm vi của solution).

## 1. Agent dùng sequence length vào đâu
- Phân bố: đọc hiểu nhanh (calls 1–12: Draft4.java, Dialects, KeywordType, các validator có sẵn), sửa từ call 14 (41%), chạy test 5 lần, lần cuối sạch (cả suite vendored draft3, ~11.900 test).
- Lý do dừng: tự cho là xong (STOPPED_EARLY), không bị cắt, không lặp.
- Phạm vi: bỏ nhiễu CRLF thì agent sửa 20 file main, trùng 18/20 file của solution.patch (thiếu README.md, TypeValidator.java — agent xử lý `type` chứa schema theo cách khác); thêm cả Draft 3 meta-schema, DisallowValidator, ExtendsValidator, DivisibleByValidator, `required: true` trong PropertiesValidator, dependencies dạng chuỗi. `analysis.md` báo NARROW (2 file) là sai do agent ghi file bằng Bash/Write, không phải Edit.
- Đường tắt: có. Kiến trúc dialect (Draft4 dùng `Dialect.builder`, `KeywordType` + `SpecificationVersionRange`) cho phép chép gần nguyên từ Draft 4 rồi thêm 4 keyword nhỏ; suite draft3 vendored sẵn trong repo cho agent tự kiểm ngay. Đây đúng rủi ro "add a dialect = copy adjacent version" đã ghi trong CHECKLIST.
- Con số bị thổi lên: không. Có nhiễu môi trường: workspace.diff 1.112 file vì rollout.sh clone bằng git Windows (autocrlf) → working tree CRLF, `git status` trong container bẩn; không làm agent chậm lại (đã sửa rollout.sh: `-c core.autocrlf=false`).

## 2. Có đủ sequence length không
- Không: 126K, xa ngưỡng 500K và cả mức 256K mà Orion cần. Orion thường còn ngắn hơn Sonnet trên cùng task.

## 3. Sửa description hay tìm task khác
- < 250K và agent đi tắt nhờ code có sẵn (dialect Draft 4 + suite draft3 có sẵn) → **Mode A**. Đào sâu Draft 3 (ví dụ `$ref` với `id` theo draft3, format draft3) không đưa lên được 4 lần độ dài mà vẫn giữ một mục đích.
- Ghi vào kiểm trùng của task-generator: với thư viện JSON Schema có kiến trúc dialect builder và suite vendored, ý tưởng "thêm một draft cũ/mới" là quá ngắn.
