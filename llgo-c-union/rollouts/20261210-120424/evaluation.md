# Đánh giá rollout thử — llgo-c-union (description v2, không đoạn loại trừ)

- Model sonnet[1m], Claude Code 2.1.340, `ROLLOUT_MEMORY=6g`. Sequence length **259.330** (ngưỡng pilot 250K: ĐẠT; ngưỡng 4b 500K: chưa), 0 compact, 133 request / 128 tool call, 77 phút, 4,34 USD. Agent tự dừng (exit 0). RAM tối đa ~2,2 GB.
- Agent làm gì: run 78, build 21 (build lại llgo), test 10 (4 lần đỏ), read 7, edit 7; sửa lần đầu ở call 46 (36%). Diff 2.284 dòng ở 26 file: cl/{compile,import,static_init,union}.go, ssa/{type,type_layout,datastruct,expr,globals,memory,abitype,package*,union}.go, ssa/abi/{abi,map,type}.go, runtime/abi/type.go, reflect/call_bridge_ffi.go, doc, cộng test riêng (test/union với wrap.c so với clang).
- So với các pilot trước: đây là pilot đầu tiên có vòng thử đắt thật (21 lần build lại compiler, 78 lần chạy chương trình) và có test đỏ nhiều vòng. Đúng khuôn P1–P4.
- Môi trường: 18 request ra github.com bị chặn — `go test ./cl/...` có test (`TestRunAndTestFromTestgo`, `TestSIMDMidwayCodegen`) tự tải WASI SDK và panic khi không có mạng, làm agent không chạy hết `cl`. Dockerfile (bản sao llgo-trimpath) chưa tải sẵn WASI SDK. Không ảnh hưởng test ẩn nếu `test.sh` không chạy các test đó, nhưng làm agent mất vài vòng; cân nhắc tải sẵn hoặc ghi chú trong Dockerfile khi viết bản nộp.
- Lời cuối: agent tự báo còn "gaps listed earlier" (chưa đọc hết) — nghĩa là bản của Sonnet chưa phủ hết ngữ cảnh: tốt cho độ khó.

## Kết luận
- 250K ≤ 259K < 500K → theo bảng quyết định: Mode B đào sâu hoặc viết test. Người dùng quyết định đi tiếp: viết test + solution (đang chạy), quality-check, rồi push đè lên draft llgo-trimpath.
- Trên platform Orion compact ở ~240K nên một run 259K của Sonnet tương ứng ≥ 1 cửa sổ compact của Orion; vẫn cần đo thật sau khi có test.
