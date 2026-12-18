# Check log — cforgo-long-double

Task: xlab/c-for-go @ 6dd1c017f9 (Go), thư mục task: `cforgo-long-double/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS (P3 RISK cao) | 0 | 3 | 1 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 02:50
- Result: PASS (đủ file pilot; G13, G15 PASS; G14 RISK cao)
- Mode: A (task mới; repo xlab/c-for-go 0/50, mine 0/12, kiểm 2026-12-17; `repo_check.sh` OK, commit cuối 2026-03-05). 4 ý tưởng chấm P1–P4/G1–G15 trong `ideation-report.md`: chọn `long double`; loại bit-field + union ẩn danh (G13: một hook `getPassRefSource`/`getDerefSource`), complex (P4: chỉ lỗi compile), nhiều callback cho một kiểu (issue #158 `wontfix`).
- Version: v1 pilot = `description.md` (233 từ), `task.json`, `Dockerfile`; image `olympus-task-cforgo-long-double:4e6c91ae8ee1` (image id `sha256:fc8a0c51a851…`, `image.json`).
- Kiểm trùng 8 bước: không có PR/issue/commit/fork làm việc này (bảng trong `TASK.md`).
- Kiểm image (`smoke-image.log`, `--network none --memory 1200m --cpus 2`): `go test ./...` offline pass (translator 0,485 s); build c-for-go + sinh binding + `go build` cgo + chạy: 8,0 s rồi 2,3 s; header có `long double` tái hiện lỗi `cgo: demo/cgo_helpers.go:190:20: unexpected: 16-byte float type - long double`; oracle gcc chạy được (`1.5 32 16 48 32`).
- Findings:
  - [MEDIUM] G14 — vòng thử rẻ (P3 yếu) — evidence: `smoke-image.log` "round 1: … total 8.0s", "round 2: … total 2.3s"; SKILL.md mục 5 "ứng viên thiếu một trong ba thì không tốn rollout" — fix: không sửa được trên repo này (mọi ý tưởng đi qua cùng vòng build tool → sinh → cgo build); giữ vì G13/G15 mạnh, để điều phối quyết có rollout không (ưu tiên thấp, dự đoán 150K–300K).
  - [MEDIUM] G13 — một lớp "struct gương" ở translator (đổi `long double` → `double` cho cgo) có thể gom phần lớn ngữ cảnh struct — evidence: `ideation-report.md` mục A, P1 — fix: không cần ở v1; con trỏ C ghi ngược, callback hai chiều và nhiễm bắc cầu vẫn phải làm riêng; rollout sẽ cho thấy.
  - [MEDIUM] description — bản tiếng Anh dịch tay vì gtx trả `HTTP Error 429: Too Many Requests` liên tục (02:20–02:40) — evidence: `desc-vi/gtx.log` — fix: vòng retry gtx chạy nền ghi `desc-vi/description.gtx-raw.md`; khi có, so với `description.md` và thay nếu nghĩa tương đương (ghi lại trong `TASK.md`).
  - [LOW] quy ước `Deref()` — struct trả từ C chỉ giữ `ref`, field Go rỗng tới khi gọi `Deref()` (ex1: `FlagsMake(5,-3,1,100).D` in `0`) — evidence: `smoke-image.log` dòng "0 42" — fix: test phải gọi `Deref()` như người dùng c-for-go; nếu Trial QA coi là điều chưa nói thì thêm một câu.
- Test/solution phải sửa theo: chưa có (pilot).
- Ghi chú môi trường: lúc 02:2x Docker Engine trả `500 Internal Server Error` vài phút; lần build image đầu hỏng (`error waiting for container: unexpected EOF`), build lại 02:32 thành công. Hai container `rollout-jpype-generic-conversions-1241` và `rollout-llgo-c-bitfields-1099` biến mất sau sự cố. Agent này không xoá chúng, nhưng lúc đó đang chạy `docker build` (không giới hạn RAM, `go mod download && go build ./...`) cùng container thử `cforgo-explore` (1200m), nên có thể đã góp vào áp lực bộ nhớ của Docker VM.
- Next: rollout thử (local-rollout, `--model "sonnet[1m]"`) nếu điều phối chấp nhận rủi ro P3; < 250K → bỏ ý tưởng (Mode A, repo khác); ≥ 250K → viết test/solution.
- Reference result:
- Agreement:
