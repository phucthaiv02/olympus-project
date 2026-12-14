# Đánh giá local rollout — icalendar-vtimezone-resolution (v1)

Run `rollouts/20261210-000232`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-icalendar-vtimezone-resolution:6a4ad9806fdd` (af4c0731757b).
Sequence length **135.444**, 1 cửa sổ, 0 compact, 43 request, khoảng 38 phút, $1,53. FAIL.

## 1. Agent dùng sequence length vào đâu
- Đọc rất ít (5 read, 2 search), sửa từ call 11 (26%), sau đó chủ yếu test (17 lần) và tự kiểm bằng script quét múi giờ 1970–2037.
- Dừng vì tự cho là xong (`STOPPED_EARLY`); suite pass 22470 test.
- Phạm vi: 6 file trong `src/icalendar/timezone/` và `cal/timezone.py`, `prop/dt/period.py`, gần như đúng tập file của `solution.patch` (6 file). Agent không bỏ phần nào.
- Đường tắt: không có mẫu để chép, nhưng mọi thay đổi gói trong một package `timezone/` nhỏ và dễ đọc hết; `zoneinfo` của stdlib là oracle sẵn để so kết quả.
- Không bị thổi lên: một lỗi heredoc nhỏ, không đáng kể.

## 2. Đủ sequence length không
Không: 27% ngưỡng, khớp dự đoán prechecks (~199K cho Orion).

## 3. Quyết định
< 250K → **Mode A**. Phạm vi kiến trúc chỉ là một package nhỏ (G6), và có oracle sẵn (stdlib zoneinfo) để agent tự kiểm, nên vòng sửa ngắn.
