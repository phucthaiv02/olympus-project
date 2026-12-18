# Đánh giá rollout thử — gopherjs-recover-semantics v1 — 2026-12-18 03:07–03:37

- Model sonnet[1m], 1,8 GB RAM / 4 CPU (song song với llgo-c-bitfields). Agent tự kết thúc (success).
- Sequence length 168.524, 0 compact, 79 request, 29 phút, 2,54 USD.

## 1. Agent dùng sequence length vào đâu
- Sửa từ call 8; 16 lần build gopherjs, 42 lần chạy (phần lớn so `gopherjs run` với `go run`). 8 file: lõi ở `compiler/prelude/goroutines.js` (+123/−) và `prelude.js`, phần còn lại vài dòng (`expressions.go`, `functions.go`, `package.go`, `types.js`, natives `reflect`, `runtime`); thêm `tests/recover_test.go` 233 dòng.
- Agent thay cách quyết định "recover gọi trực tiếp" bằng một cơ chế chung (đánh dấu frame defer thay vì đo độ sâu stack JS), nên các ngữ cảnh P1 (method qua interface, promoted, generic, method value/expression, MakeFunc) đều được phủ một lượt — đúng rủi ro #1 trong TASK.md.
- Tự kiểm bằng 4 chương trình lớn (~600 dòng output, có bảng 280 dòng method kind × call form) + `test/recover*.go` của Go: oracle gc trong image dùng như fuzz, giống brython.
- 3 lần test, 0 lần đỏ. Dừng: tự cho là xong.
- Môi trường: không ghi được `/opt/go/bin/gopherjs` (permission denied), agent build ra `/tmp/gjs` — [LOW], không ảnh hưởng độ dài.

## 2. Có đủ sequence length không
- Không: 168K < 250K.

## 3. Quyết định: Mode A
- Có một hook chung (cơ chế nhận diện frame defer trong prelude) → G13 fail trên thực tế; vòng thử ~35 s chưa đủ đắt; oracle gc dễ fuzz.
