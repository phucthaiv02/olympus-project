# Đánh giá rollout thử — bramble-serial-mutations (v1 pilot)

- Model: sonnet[1m], harness Claude Code 2.1.340. Sequence length **39.920** (ngưỡng pilot 250K, ngưỡng 4b 500K), 0 compact, 7 request, 6 tool call, 1 phút, 0,19 USD.
- Agent: đọc 3 file (plan.go, execution.go, test), sửa ngay plan.go + execution.go (124 dòng diff: `planMutation` tách từng leaf field thành root step riêng theo thứ tự, `executeMutation` chạy tuần tự từng step và chờ cả cây con), chạy `go test` 2 lần (1 lần fail ở lần biên dịch đầu, lần sau xanh), rồi dừng. Không viết test cho ví dụ incA/incB, không chạy end-to-end.
- Các bẫy G10 dự kiến (ctx bị errgroup huỷ, channel không buffer gây treo, child step đua) không xảy ra: agent viết hẳn một đường thực thi riêng cho mutation, nên tránh được cả ba mà không cần thử sai.

## Kết luận
- < 250K → **bỏ ý tưởng (Mode A)**, không viết test/solution. Đào sâu description không cứu được: agent xanh ngay lần đầu.
- Bài học: "tuần tự hoá một luồng đang song song" là thay đổi một chiều trong 2 file của một package, có lời giải tự nhiên (viết đường thực thi riêng) né hết bẫy runtime của đường cũ. Bẫy G10 chỉ tồn tại nếu agent sửa tại chỗ đường cũ; agent không bắt buộc phải làm thế.
