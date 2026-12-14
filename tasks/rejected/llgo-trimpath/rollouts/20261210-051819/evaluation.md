# Đánh giá local rollout — llgo-trimpath (v1)

Run `rollouts/20261210-051819`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-llgo-trimpath:a89e24eee0c9` (fbd6cab1f65b).
Sequence length **163.081**, 1 cửa sổ, 0 compact, 75 request, 32 phút, $1,88. FAIL.

## 1. Agent dùng sequence length vào đâu
- 26 call đọc mã và thử build, sửa đầu tiên ở call 27; 16 lần build compiler, 5 lần chạy test. Vòng build đắt (32 phút cho 73 call) nhưng không sinh nhiều token: phần lớn thời gian là chờ build, context tăng đều đến 163K.
- Phạm vi: `workspace.diff` cho thấy 13 file nguồn ở đủ các tầng solution đụng (flags/goflags, internal/build rewriter + fingerprint + collect, `cl/compile.go`, `cl/instr.go`, `ssa/di.go`, `ssa/package.go`) cộng test riêng. Agent tìm ra đúng các điểm đường dẫn thoát khỏi compiler mà không cần nhiều vòng thử sai.
- Dừng vì tự cho là xong (STOPPED_EARLY): test end-to-end tự viết pass. `cl` panic vì tải WASI SDK (mạng bị chặn, 28 request bị proxy từ chối: proxy.golang.org, github.com), và `cmd/llgo` bị timeout 115s; agent không theo đuổi thêm.
- Không có lỗi runtime-only nào kéo agent vào vòng debug, khác với task llgo `//llgo:link` đã accepted.

## 2. Đủ sequence length không
Không: 33% ngưỡng, dưới mốc 250K.

## 3. Quyết định
< 250K → **Mode A**. Vòng build đắt một mình không đủ: task llgo đã accepted dài vì lỗi chỉ lộ khi chạy chương trình (ABI int128), còn trimpath là phép thay chuỗi đường dẫn ở các điểm phát; agent tìm đủ điểm phát bằng grep.
