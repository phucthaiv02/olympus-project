# Đánh giá local rollout — globstar-module-resolution (v1.1)

Run `rollouts/20261210-005315`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-globstar-module-resolution:abe005aafb3b` (14e493027cee
b1c10a363737).
Sequence length **56.021**, 1 cửa sổ, 0 compact, 16 request, khoảng 8 phút, $0,43. FAIL.

## 1. Agent dùng sequence length vào đâu
- Chỉ 15 tool call: 1 search, vài lệnh chạy, sửa từ call 7, rồi build/test. Gần như không đọc codebase.
- Dừng vì tự cho là xong (`STOPPED_EARLY`). Lỗi build còn lại ở `checkers/` có sẵn từ baseline (registry sinh ra), agent bỏ qua.
- Phạm vi: viết một file mới `analysis/module_graph.go` (+ test) và nối `Pass.Modules` trong `RunAnalyzers`. Description nêu sẵn tên API (`BuildModuleGraph`, `ResolveModule`, `ResolveExport`, `ResolveImport`), nên agent không phải khám phá.
- Đường tắt: thay đổi là một module độc lập, đặc tả đầy đủ ngay trong description, gần như không phải nối với tầng có sẵn.
- Không bị thổi lên.

## 2. Đủ sequence length không
Không: 11% ngưỡng, thấp nhất trong các task đã rollout. Prechecks dự đoán Orion ~195K, nhưng thực tế còn thấp hơn nhiều.

## 3. Quyết định
< 250K → **Mode A**. Bài học: task "viết một module mới với API đã đặt tên sẵn" không buộc khám phá codebase; G6 (≥ 3 tầng có sẵn phải sửa) không đạt.
