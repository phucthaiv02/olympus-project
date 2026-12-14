# Đánh giá rollout local — pkl-codegen-self-types — 2026-12-09

- Model: sonnet[1m]; sequence length **109,194** (ngưỡng 500.000); 1 cửa sổ, 0 compact; 45 request; 15 phút; 1.01 USD.
- Chạy bằng bản snapshot script (HEAD + sửa đường dẫn Windows + clone autocrlf=false) vì skill gốc bị sửa giữa chừng.
- Kết luận: **FAIL → Mode A** (< 250K).

## 1. Agent dùng sequence length vào đâu
- Phân bố: đọc nhanh hai generator (calls 1–10), sửa từ call 11 (26%) bằng script Python chỉnh file, chạy test 2 lần, lần cuối sạch.
- Lý do dừng: tự cho là xong (STOPPED_EARLY).
- Phạm vi: agent sửa JavaCodeGenerator.kt, KotlinCodeGenerator.kt và thêm test; bỏ qua phần `Reflection` của pkl-config-java mà solution.patch có (decode). Dù vậy, kể cả nếu làm phần đó, độ dài vẫn xa ngưỡng.
- Đường tắt: hai generator có cấu trúc song song, sửa xong Java thì Kotlin gần như chép lại.
- Con số bị thổi lên: không.

## 2. Có đủ sequence length không
- Không: xa ngưỡng 500K và cả mức 256K Orion cần.

## 3. Sửa description hay tìm task khác
- < 250K → **Mode A**. Phạm vi thay đổi vốn nhỏ; đào sâu thêm mà vẫn giữ một mục đích không đủ nhân độ dài lên 4–6 lần.
