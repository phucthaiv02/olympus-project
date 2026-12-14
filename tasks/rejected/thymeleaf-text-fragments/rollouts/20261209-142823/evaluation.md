# Đánh giá rollout local — thymeleaf-text-fragments — 2026-12-09

- Model: sonnet[1m]; sequence length **80,508** (ngưỡng 500.000); 1 cửa sổ, 0 compact; 29 request; 31 phút; 0.60 USD.
- Chạy bằng bản snapshot script (HEAD + sửa đường dẫn Windows + clone autocrlf=false) vì skill gốc bị sửa giữa chừng.
- Kết luận: **FAIL → Mode A** (< 250K).

## 1. Agent dùng sequence length vào đâu
- Phân bố: đọc hiểu nhanh (calls 1–9, phần chọn fragment của markup và parser text), sửa từ call 10 (34%), build và chạy test 5 lần; lần cuối sạch, chỉ còn 8 lỗi integration có sẵn ở base.
- Lý do dừng: tự cho là xong (STOPPED_EARLY), không bị cắt, không lặp.
- Phạm vi: agent sửa đúng 3 file main của solution.patch (StandardDialect.java, AbstractTextTemplateParser.java, một handler chọn fragment mới) cộng include43.thtest — trùng hoàn toàn phạm vi solution.
- Đường tắt: có. Handler chọn fragment cho markup có sẵn làm mẫu; agent chép cách chọn theo độ sâu block.
- Con số bị thổi lên: không. Build/test chậm nhưng không lặp.

## 2. Có đủ sequence length không
- Không: xa ngưỡng 500K và cả mức 256K Orion cần.

## 3. Sửa description hay tìm task khác
- < 250K → **Mode A**. Phạm vi thay đổi vốn nhỏ; đào sâu thêm mà vẫn giữ một mục đích không đủ nhân độ dài lên 4–6 lần.
