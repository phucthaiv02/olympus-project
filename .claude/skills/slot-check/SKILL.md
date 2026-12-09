---
name: slot-check
description: Kiểm số slot còn lại của repo trên platform Olympus (shipd.ai) bằng script chạy trong Claude in Chrome, rồi lưu repo đạt vào REPO-SLOTS.csv ở gốc project. Mỗi repo có 50 slot cho toàn platform; repo chỉ đạt khi toàn platform mới dùng tối đa 5/50, để tránh trùng và bị Scope Gate reject. Kết quả cũ hơn 5 ngày phải kiểm lại. Dùng khi người dùng nói "check slot", "kiểm slot", "repo còn slot không", "repo nào còn nhiều slot", khi task-generator cần danh sách repo được phép dùng, hoặc trước khi chọn repo cho task mới.
---

# Slot check

Mọi bước đều chạy bằng script, không cần đọc code hay suy luận.

Repo **đạt** khi:
- platform hiện `✓ eligible`;
- toàn platform đã dùng ≤ 5/50;
- bạn còn slot trên repo đó.

`REPO-SLOTS.csv` chỉ chứa repo đạt. Mỗi dòng có hiệu lực 5 ngày.

Script: `S=.claude/skills/slot-check/scripts/slots.sh`

1. **Lọc repo cần kiểm:** `bash $S need owner/repo ...` in ra các repo chưa có trong file hoặc đã hết hạn. Nếu không in gì thì dừng ở đây.
2. **Sinh script trình duyệt:** `bash $S js <các repo từ bước 1>`.
3. **Chạy trong Chrome** (đọc skill `chrome-browser` trước):
   - mở bản nháp kiểm slot `https://shipd.ai/quests/olympus/challenges/kh75e7ew1bzz675fakxmgfx1n58ksbhw`, chờ khoảng 3 giây;
   - gửi nguyên output của bước 2 vào `javascript_tool`. Script tự gõ từng repo, chọn gợi ý, đọc số slot, rồi trả về CSV.
   - Không mở trang Create (`/challenges/new`), vì mỗi lần mở platform tạo thêm một bản nháp. Nếu bản nháp trên không còn, mở Create đúng một lần rồi sửa URL trong file này.
4. **Lưu:** ghi CSV trả về vào một file tạm, rồi chạy `bash $S save <file>`. Repo đạt được ghi hoặc cập nhật; repo không đạt bị xóa khỏi file nếu đang có. Lệnh in ra kết quả từng repo.
5. **Xử lý dòng có `note`:**
   - "không thấy repo trong gợi ý": sai tên repo, hoặc platform không tìm thấy;
   - "số không đổi so với repo trước": chạy lại riêng repo đó;
   - repo có số trống thì không được lưu.
6. **Báo người dùng:** dán đúng output của bước 4.

Xem danh sách repo dùng được: `bash $S usable` (CSV gồm các repo đạt và kiểm trong 5 ngày).
