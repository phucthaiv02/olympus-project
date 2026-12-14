# Đánh giá local rollout — bramble-defer (v1)

Run: `rollouts/20261209-225233`, model `sonnet[1m]`, harness Claude Code 2.1.340, image `olympus-task-bramble-defer:c4142ad7b15f` (id fa57b84c1aa2).
Sequence length **170.125** (ngưỡng 500K), 1 cửa sổ, 0 compact, 36 request, 15 phút, chi phí $1,86. Kết quả: FAIL.

## 1. Agent dùng sequence length vào đâu
- Phân bố: đọc hiểu và tìm kiếm chỉ khoảng 9/41 call đầu, sửa đầu tiên ở call 18 (44% tiến độ), sau đó build/test xen kẽ. 10 lần chạy test, 4 lần có lỗi, lần cuối sạch (toàn bộ suite pass với `-race`).
- Lý do dừng: tự cho là xong (`STOPPED_EARLY`), không bị cắt, không bế tắc.
- Phạm vi: sửa 5 file nguồn (merge.go, schema.go, plan.go, executable_schema.go, defer.go) và viết một bộ test e2e riêng (defer_test.go). Solution tham chiếu cũng sửa 6 file, nên agent không bỏ phần việc nào.
- Đường tắt: agent dùng lại transport `MultipartMixed` có sẵn của gqlgen, đăng ký trước transport POST ở gateway.go. Description chỉ cần "multipart response" nên phần framing gần như không tốn công. Đây là đúng điều Scope Gate đã nêu ("existing gqlgen code supplies multipart framing").
- Con số bị thổi lên: không. 170K là độ dài thật; không có lỗi môi trường, `egress.log` không có request bị chặn.

## 2. Đủ sequence length không
Không. 170K chỉ bằng 34% ngưỡng, và Orion thường ngắn hơn Sonnet trên cùng task. Lưu ý: prechecks đã dự đoán Orion không dưới 200K, nhưng con số đo thực tế của Sonnet 1M còn thấp hơn.

## 3. Sửa description hay tìm task khác
Theo bảng quyết định của `local-rollout`: < 250K nghĩa là **Mode A (tìm task khác)**. Viết lại câu chữ không bù nổi khoảng cách 330K.
Lý do ý tưởng bị bỏ: tính năng gói trong một khối (một chiều, ít nhánh biên), phần nặng nhất (multipart) có sẵn trong thư viện, và cơ chế boundary step của bramble đã chỉ đường cho phần plan/merge.
Ghi vào kiểm trùng của task-generator: với task gateway/server GraphQL, kiểm xem thư viện nền (gqlgen) đã có sẵn transport/tính năng nào mà agent chép theo được.
