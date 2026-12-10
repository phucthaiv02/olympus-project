# Đánh giá rollout thử — llgo-deadlock-detection (v1 pilot, lần 3, ROLLOUT_MEMORY=6g)

- Model sonnet[1m], Claude Code 2.1.340. Sequence length **181.475** (ngưỡng pilot 250K), 0 compact, 73 request / 72 tool call, 34 phút, 2,33 USD. Agent tự dừng (exit 0), môi trường ổn (6 GB đủ; 2 request ra github.com bị chặn, không ảnh hưởng).
- Agent làm gì: run 39, build 13, edit 12, read 3; sửa lần đầu ở call 20 (28%). Diff 986 dòng ở 14 file: z_chan.go (park/wake), proc.go/proc_pthread.go/proc_atomic.go (đếm G), deadlock_native.go/deadlock_stub.go (mới), sema_llgo.go + sema_deadlock_llgo.go + synctest_sema_llgo.go (Mutex/WaitGroup/Cond), time_heap_*.go (timer), mfinal.go, z_gc.go (system G), và tự viết test/llgoext/deadlock_native_test.go. 3 lần chạy test, không lần nào đỏ.
- So với 2 lần trước (bị ngắt ở 181K và 126K): cả ba lần đều đi cùng một hướng và cùng tầm ~180K, nên con số này ổn định.
- Phạm vi đúng như dự kiến (5 hệ con, đúng các tầng trong TASK.md), nhưng agent viết được bộ đếm G toàn cục và các điểm hook ngay từ đầu; các bẫy G10 (hand-off, timer, AfterFunc, goroutine thoát cuối) được xử lý trong lúc viết, không phải qua nhiều vòng đỏ. Vòng build-chạy (llgo build chương trình nhỏ) không đắt bằng int128 (không phải build lại compiler).

## Kết luận
- 181K < 250K → **bỏ ý tưởng (Mode A)** theo bảng quyết định; không viết test/solution.
- Bài học: thay đổi chỉ ở runtime (không chạm compiler/codegen) thì vòng thử rẻ hơn int128 và agent thấy được toàn bộ phạm vi bằng cách đọc `runtime/` — dài hơn bramble 3–4 lần nhưng vẫn dưới ngưỡng. Ứng viên tiếp theo nên chạm compiler + runtime + reflect + ABI như int128 (ví dụ C union / bit-field).
