# Đánh giá rollout thử — llgo-deadlock-detection (v1 pilot, lần 2) — KHÔNG HỢP LỆ (huỷ)

- Container giới hạn 3 GB bị kẹt ở sát giới hạn (2,974 GiB / 3 GiB, CPU 812%, 544 pid; `docker exec` không trả lời trong 120 s). Lệnh cuối của agent vượt timeout 200 s, bị chuyển ra nền, agent chờ; từ ~10:19 đến 11:05 không có request mới. Người dùng đồng ý huỷ (11:08) và chạy lại với `ROLLOUT_MEMORY=6g`.
- Số đo tới lúc huỷ: sequence length **125.764**, 0 compact, 47 tool call (run 23, edit 13, build 5); sửa đầu ở call 23; đã sửa time_heap_common_llgo.go, time_heap_llgo.go, proc_atomic.go, proc.go và đang thử bản deadlock_native.go trong /tmp.
- Kết luận: không dùng để quyết định. Giới hạn 3 GB làm méo số đo với llgo (build compiler + runtime + chương trình test nhiều goroutine).
