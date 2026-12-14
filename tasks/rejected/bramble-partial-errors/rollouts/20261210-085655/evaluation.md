# Đánh giá rollout thử — bramble-partial-errors (v1 pilot)

- Model: sonnet[1m], Claude Code 2.1.340. Sequence length **52.271** (ngưỡng pilot 250K), 0 compact, 13 request/13 tool call, 2 phút, 0,34 USD.
- Agent: sửa `execution.go` (giữ data khi có errors, vẫn chạy step con, dịch path theo vị trí trong response gốc, nhân lỗi theo id trùng) và tự viết `partial_errors_test.go` dựng lại đúng ví dụ trong description với 2 mock service; chạy test 6 lần, 2 lần đỏ, sửa xong là xanh rồi dừng. Diff 410 dòng.
- Bẫy G10 (thứ tự map, object bị null mất `_bramble_id`, dịch path sau bubbleUp) đều lộ ngay trong vòng `go test` vài giây; ví dụ cụ thể trong description cho agent một oracle sẵn để tự kiểm.

## Kết luận
- < 250K → **bỏ ý tưởng (Mode A)**, không viết test/solution.
- Bài học: lỗi "chỉ lộ khi chạy" không đủ nếu vòng chạy chỉ vài giây và description đưa sẵn ví dụ đầu vào/đầu ra đầy đủ — agent biến ví dụ thành test, 2 vòng đỏ là xong. Cần vòng build/chạy đắt (llgo int128) hoặc lỗi không tái hiện được bằng ví dụ trong description.
