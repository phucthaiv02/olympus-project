# Đánh giá rollout thử — jpype-generic-conversions v1b — 2026-12-18 02:35–02:55

- Model sonnet[1m], 1,8 GB RAM / 4 CPU (chạy song song với llgo-c-bitfields), script đã sửa (`docker exec -d`). Run hợp lệ: agent tự kết thúc (`success`).
- Sequence length 169.430, 0 compact, 70 request, 19 phút, 2,24 USD.

## 1. Agent dùng sequence length vào đâu
- Sửa đầu ở call 13 (18% tiến độ): đọc hiểu ít. 16 file: Java (`JPypeGenerics.java` mới, `JPypeProxy`), C++ (`jp_generics.cpp/h` mới, `jp_method`, `jp_match`, `jp_methoddispatch`), Python (`_jgeneric.py` 217 dòng, `protocol.py`), thêm 14 test.
- 11 lần chạy test, **0 lần đỏ**; build 3 lần. Không có vòng thử-sai: bản đầu đã xanh (G10 fail).
- Lý do dừng: tự cho là xong (STOPPED_EARLY). Lời cuối: các lỗi còn lại (`test_sql_*`, `test_dbapi2_concurrency`) là có sẵn.
- Không thấy lỗi môi trường (R1 đã sửa site-packages).

## 2. Có đủ sequence length không
- Không: 169K < 250K, giống R1 (144K) và lượt bị cắt (176K). Ba lượt đều cùng mức → con số ổn định.

## 3. Quyết định
- < 250K và bản đầu xanh ngay → **Mode A** (bỏ ý tưởng). Nguyên nhân: kiến trúc chuyển đổi tập trung (`findJavaConversion` + `JPClassHints`), generic đọc qua reflection ở một chỗ (P1 yếu, như `_scout/jpype-ideas.md` đã cảnh báo); oracle "Java chấp nhận giá trị" kiểm một lượt là đủ (P4 yếu).
