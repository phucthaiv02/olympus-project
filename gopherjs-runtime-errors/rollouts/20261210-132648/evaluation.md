# Đánh giá rollout thử — gopherjs-runtime-errors (v1 pilot)

- Model sonnet[1m], Claude Code 2.1.340, RAM 3 GB. Sequence length **142.054** (ngưỡng pilot 250K: KHÔNG đạt), 0 compact, 66 tool call, 22 phút, 1,79 USD. Agent tự dừng.
- Agent: search 6, run 33, build 12, edit 10, test 3 (1 lần đỏ); sửa đầu ở call 26. Diff 998 dòng ở 7 file: compiler/{expressions,statements,utils}.go, prelude/{prelude,types,goroutines}.js, natives/runtime/runtime.go, cộng test riêng. Agent so trực tiếp với `go run` (Go 1.21 có sẵn) trên các chương trình tự viết và báo khớp.
- Vì sao ngắn: oracle gc nằm ngay trong image và mỗi ngữ cảnh là một điểm phát lỗi có thể tìm bằng grep (`$throwRuntimeError`, các hàm index/slice trong prelude); thông báo của gc có sẵn trong `runtime/error.go` của GOROOT để chép (G2). Agent viết một lượt cho cả 7 file, chỉ 1 lần test đỏ. Vòng build ~1–2 phút không đủ bù khi bản đầu đã gần đúng.

## Kết luận
- < 250K → **bỏ ý tưởng (Mode A)**; không viết test/solution.
- Bài học: "panic/thông báo lỗi giống gc" là danh sách điểm phát lỗi (G13 yếu: grep ra được), và định dạng thông báo có sẵn trong GOROOT (G2). Khác union: union là một khái niệm mới đi qua layout/ABI/reflect, không có chỗ nào để chép.
