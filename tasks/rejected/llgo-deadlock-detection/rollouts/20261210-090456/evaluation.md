# Đánh giá rollout thử — llgo-deadlock-detection (v1 pilot) — KHÔNG HỢP LỆ

- Run bị ngắt bởi môi trường, không phải agent tự dừng: sau 22 phút Docker Desktop mất kết nối (`failed to connect to the docker API at npipe:////./pipe/dockerDesktopLinuxEngine`), agent thoát exit=127, `workspace.diff` rỗng (không lấy được diff vì container đã mất). Hai lệnh shell trong container báo "out of memory" trước đó (analysis.md, mục Môi trường) → nhiều khả năng VM Docker hết RAM (VM ~8 GB, đang chạy song song 6 container hcv_* của máy).
- Số đo tới lúc ngắt: sequence length **181.220**, 0 compact, 63 tool call / 61 request; read 11, search 5, run 21, build 13, edit 11; sửa lần đầu ở call 29 (46%); đã sửa z_chan.go, lib/runtime/mfinal.go, runtime/z_gc.go và đang thử nghiệm bản deadlock_native.go / time_heap_llgo.go riêng trong /tmp.
- Tín hiệu tích cực: agent chưa dừng, đang ở vòng build→chạy→sửa (13 build, 21 run) — khác hẳn bramble (xanh sau 1–2 phút). Đường cong context vẫn tăng đều (75%: 159K → 181K).

## Kết luận
- Kết quả **không dùng được** để quyết định (không phải FAIL theo ngưỡng). Cần chạy lại khi Docker ổn định, với RAM dư (tắt các container hcv_* trong lúc rollout, hoặc tăng RAM cho VM Docker).
