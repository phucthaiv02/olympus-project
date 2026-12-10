# Check log — bramble-partial-errors

Task: movio/bramble @ 9d65ab4084 (Go), thư mục task: `bramble-partial-errors/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot: description + task.json + Dockerfile) | PASS | 0 | 3 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | FAIL (52.271 < 250K) | 1 | 1 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10 09:00
- Result: PASS
- Inputs: repo movio/bramble @ 9d65ab408436f0c99fa86fcfbae9b1beb337e90a (cùng commit với `bramble-defer/`); slot 4/50, của mình 0/12 (kiểm 2026-12-09, `slots.sh need movio/bramble` không in gì ngày 2026-12-10); `repo_check.sh`: OK, commit cuối `main` 2026-11-23. Ý tưởng lấy từ research đọc-only chưa kiểm, đã kiểm lại từng claim trong code (bảng trong `TASK.md`).
- Run: Mode A (task mới, pilot). Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx qua `make_description.py` chạy bằng `python` vì máy không có `uv`; bản gtx thô `desc-vi/description.gtx-raw.md`, 4 chỗ sửa tay ghi trong `TASK.md`), `TASK.md` (8 bước kiểm trùng, G1–G12), `task.json` (`go`, `bugfix`), `Dockerfile` (bản sao của `bramble-defer/Dockerfile`). Output kiểm trùng ở `work/dup/`. Không viết test.patch/solution.patch, không docker, không platform.
- Findings:
  - [MEDIUM] độ dài run (G10/G11) — cùng repo với bramble-defer (rollout local 170K); vòng build/test Go chỉ vài giây; một phần bẫy (list index, lỗi lặp theo vị trí, hop lồng nhau) thấy được ngay từ ví dụ trong description — evidence: `bramble-defer/CHECK-LOG.md` stage 4b "FAIL (170K)"; TASK.md mục Gates G10 — fix: rollout thử trước khi viết test/solution; < 250K thì bỏ ý tưởng (Mode A).
  - [MEDIUM] phạm vi đã thu hẹp so với brief — bỏ tầng "không thêm lỗi 'got a null response' trùng path" vì đó là quy ước có sẵn được `TestQueryError` ghim (cả hai lỗi cùng path `["movie"]`) và issue #262 chấp nhận; giữ lại sẽ buộc sửa test có sẵn — evidence: execution_test.go:153-172 — fix: không đưa vào description; test chỉ dùng field nullable cho lỗi chính và không assert số lỗi chính xác ở ca non-null.
  - [MEDIUM] claim sai trong brief — client không làm mất `data`: `Response{Data: out}` decode vào con trỏ của caller trước khi trả lỗi; mất data thật sự nằm ở `executeBoundaryQuery` nhánh một id (`return nil, err`) — evidence: client.go:190, 203; execution.go:238-241 — fix: tầng client bỏ khỏi danh sách tầng; tầng batching một id được thêm vào.
  - [LOW] không chạy được probe local — Windows Application Control chặn file `.test.exe` (cả trong %TEMP% lẫn thư mục project); docker bị cấm ở stage này — evidence: `go test` → "An Application Control policy has blocked this file."; `./probe.test.exe` → "Permission denied" — fix: probe `work/zz_probe_test.go` để dành cho stage sau (chạy trong image).
  - [LOW] G4 — repo đã có 4 bài nộp ẩn, đều là `@defer`; ý tưởng này khác hành vi — evidence: `bramble-defer/CHECK-LOG.md` prechecks Plagiarism Review — fix: không cần; Scope Gate đo theo dòng code.
- Description: 330 từ (+12 title), 12 mệnh đề yêu cầu (liệt kê trong `TASK.md`).
- Phần test và solution phải sửa theo: chưa có (pilot; chỉ viết sau khi rollout thử ≥ 250K).
- Counts: HIGH 0, MEDIUM 3, LOW 2
- Next: rollout thử (local-rollout) trước khi viết test/solution.
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: FAIL (sequence length 52.271 < 250K)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-bramble-partial-errors:c4142ad7b15f` (a163c56e7911); model sonnet[1m]; Claude Code 2.1.340; mạng chỉ api.anthropic.com.
- Run: `rollout.sh bramble-partial-errors bramble-partial-errors/bramble --model "sonnet[1m]"` → `rollouts/20261210-085655/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [HIGH] độ dài run — 52.271 seq, 0 compact, 13 tool call, 2 phút, 0,34 USD; agent sửa execution.go + tự viết test theo ví dụ của description, 6 lần chạy test (2 đỏ) rồi dừng — evidence: `rollouts/20261210-085655/summary.txt`, `analysis.md` tín hiệu SHORT/STOPPED_EARLY — fix: không sửa được bằng description; bỏ ý tưởng.
  - [MEDIUM] G10 — các bẫy runtime dự kiến lộ ngay trong vòng `go test` vài giây; ví dụ đầy đủ trong description thành oracle cho agent — evidence: `workspace.diff` (`partial_errors_test.go`), lời cuối trong `stream.jsonl` — fix: bài học cho task-generator.
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: quay về task-generator **Mode A** (bỏ ý tưởng; không viết test/solution; draft bramble-defer trên platform không bị đụng).
- Reference result:
- Agreement:
