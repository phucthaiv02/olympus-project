# Đánh giá rollout thử — sonic-inline-fields (description v1, pilot)

- Model sonnet[1m], Claude Code 2.1.340. Sequence length **270.671** (pilot 250K: ĐẠT sát; 500K: chưa, 54%), 0 compact, 90 request / 90 tool call, **17 phút**, 3,78 USD. Agent tự dừng (exit 0, tự báo xong). 0 request bị chặn.
- Agent làm gì: run 52, test 20 (9 lần đỏ, lần cuối sạch), build 12, edit 5, read 1; sửa đầu tiên ở call 30 (33%). Diff 1.668 dòng thêm / 23 file: `internal/resolver/{fields,inline,resolver}.go`, `internal/decoder/{inline,jitdec,optdec}/…` (kể cả assembler JIT amd64), `internal/encoder/{compiler,ir/op,vm/vm,x86/assembler_regabi_amd64,prim}.go`, `internal/caching/fcache.go`, test `inline_*_test.go` (~150 ca so `ConfigStd` với `encoding/json` dưới jsonv2), README.
- Vòng thử rẻ: oracle (encoding/json jsonv2) nằm sẵn trong image, `go test` vài giây → agent viết bảng ca so sánh rồi chạy đến khi khớp (giống brython 248K). Phần lớn context là output lệnh `run`.
- Làm tắt / quyết định đáng chú ý: JIT decoder giải các field đã biết trước rồi **quét lại object lần hai** cho member chưa khớp (không làm trong assembler); thêm `json:",unknown"` và inline cho struct (ngoài yêu cầu); tag inline sai bị bỏ qua im lặng như jsonv2.
- Phủ ngữ cảnh: tự báo cả ba đường (default, OPTDEC, VM), embedded/pointer-embedded, DisallowUnknownFields, Encoder/Decoder. Chưa chạy arm64.

## Kết luận
- 270K, nhưng chỉ 17 phút và tự dừng: thiếu P3 (vòng thử rẻ, oracle trong image). Mode B khó tăng đáng kể vì mọi yêu cầu thêm vẫn đo bằng cùng oracle rẻ (bài học brython).
- Đề xuất: **Mode A (bỏ ý tưởng)**; giữ slot sonic cho ý tưởng có vòng thử đắt hơn nếu có.
