# Đánh giá local rollout — gotreesitter-injection-ranges (v1)

Run `rollouts/20261210-055146`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-gotreesitter-injection-ranges:c25e439e6dda` (11f714b9d907), container giới hạn 3 GB.
Sequence length **98.188**, 1 cửa sổ, 0 compact, 26 request, 7 phút, $0,82. FAIL.

## 1. Agent dùng sequence length vào đâu
- 10 call đọc `injection.go`, `highlight_injections_exec.go`, rồi viết `internal/engine/injection_regions.go` (một hàm tính vùng dùng chung cho InjectionParser và Highlighter) bằng shell nên `analysis.md` báo NO_EDIT nhầm; `workspace.diff` có 5 file nguồn + test.
- Thuật toán "range trừ named children, #offset!, combined" là thuật toán đã biết của tree-sitter upstream; agent viết một lượt, 2 lần test đỏ rồi xanh.
- Dừng vì tự cho là xong (STOPPED_EARLY). Không chạy gate Docker parity mà AGENTS.md yêu cầu.

## 2. Đủ sequence length không
Không: 20% ngưỡng.

## 3. Quyết định
< 250K → **Mode A**. Bài học: tính năng có đặc tả chuẩn ở upstream (tree-sitter injection ranges) cho agent một thuật toán sẵn để chép; nhiều tầng (parser, highlighter, grammar) nhưng cùng một hàm.
