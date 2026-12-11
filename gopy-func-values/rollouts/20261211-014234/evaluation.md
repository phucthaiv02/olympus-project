# Đánh giá rollout thử — gopy-func-values (description v1, pilot)

- Model sonnet[1m], Claude Code 2.1.340. Sequence length **293.622** (ngưỡng pilot 250K: ĐẠT; 500K: chưa, 59%), 0 compact, 106 request / 107 tool call, **180 phút — hết giờ (exit 124)**, agent chưa xong. Cost không ghi được (run bị kill).
- Agent làm gì: test 26 (11 lần đỏ, lần cuối vẫn đỏ), build 23, read 21, run 14, edit 11; sửa đầu tiên ở call 30 (28%). Diff 1.498 dòng thêm / 29 file: `bind/{symbols,gen,gen_varconst,gen_struct,gen_funcval,callback,plainc,pybind11_build}.go`, `_examples/funcvals/` (Go + test.py + gocheck so với chương trình Go), README.
- Vòng thử rất đắt: chạy cả bộ `go test .` cho 4–5 backend (`GOPY_BACKEND=capi/cffi/pybind11/nanobind/pybindgen`, `-timeout 60m`), biên dịch C++ (pybind11/nanobind) mỗi example; agent phải `pkill` các vòng test cũ, rồi chuyển sang `-run 'TestBindCallbacks|...'` với `timeout 110`. Tốc độ token thấp (~100K/giờ) vì thời gian chủ yếu là chờ build/test.
- Lời cuối khi bị cắt: "Needs a `const_cast`; fixing." — đang sửa lỗi biên dịch C++ của backend pybind11/nanobind. Tức là còn việc thật, không phải tự dừng.
- Làm tắt: không thấy; có `git checkout bind/callback_test.go` (hoàn lại test có sẵn, không sửa test để pass).

## Kết luận
- 293K ≥ 250K nhưng bị giới hạn thời gian, không phải hết việc → chưa kết luận được về độ dài thật. Theo bảng quyết định thì 250–500K → Mode B; nhưng ở đây vấn đề là thời gian/vòng thử quá đắt chứ không thiếu việc.
- Rủi ro platform: nếu harness có giới hạn thời gian (chưa rõ) thì run Orion/Vega có thể bị cắt trước khi xong → không giải được. Cần đo lại với timeout dài hơn (≥ 300 phút), hoặc Mode B làm vòng thử rẻ hơn (Dockerfile build sẵn cache C++/pybind11; description giữ 5 backend).
