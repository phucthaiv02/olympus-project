# Check log — bramble-serial-mutations

Task: movio/bramble @ 9d65ab4084 (Go), thư mục task: `bramble-serial-mutations/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot, chưa có test/solution) | PASS | 0 | 3 | 1 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | FAIL (39.920 < 250K) | 1 | 1 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10
- Result: PASS
- Inputs: repo movio/bramble @ 9d65ab408436f0c99fa86fcfbae9b1beb337e90a; slot 4/50 (của mình 0/12, kiểm 2026-12-09, `slots.sh need movio/bramble` không in gì 2026-12-10); `repo_check.sh movio/bramble` OK (513 stars, MIT, commit cuối 2026-11-23). Ý tưởng "mutation field ở nhiều service không chạy tuần tự theo thứ tự trong document" (bugfix) từ research chưa kiểm; mọi claim đã kiểm lại trong code (bảng "Claims verified" trong `TASK.md`). Pilot song song cùng repo: `bramble-partial-errors/` (phạm vi tách biệt: không đổi cách báo lỗi/error path).
- Run: Mode A. Viết `ISSUE.md`, `description_vi.md` → `description.md` (`make_description.py`, chạy bằng `python` vì máy không có `uv`; 253 từ; gtx thô ở `desc-vi/description.gtx-raw.md`, 2 chỗ sửa tay ghi trong `TASK.md`), `TASK.md` (8 bước kiểm trùng, G1–G12), `task.json` (go / bugfix / junit_xml), `Dockerfile` (bản sao `bramble-defer/Dockerfile`). Kiểm trùng: `code_check.sh`, `dup_search.sh` (8 cụm từ), `pr_code_check.sh` (~300 PR, 65 chồng file, 0 hit liên quan), 80 issue, 30 fork mới nhất (19 fork có push được fetch, 138 commit riêng, 0 hit), `gh search code`, grep TASK.md trong project; output thô ở `work/`. Probe Go ở local không chạy được: Windows Application Control chặn binary test ("An Application Control policy has blocked this file"); file probe đã xoá, clone sạch. Không viết test.patch/solution.patch, không docker, không platform.
- Findings:
  - [MEDIUM] G11/độ dài run — thay đổi có lẽ 150–300 dòng trong plan.go + execution.go; bramble-defer cùng repo chỉ được 170K; ước lượng thật lòng 100–250K — evidence: `TASK.md` mục Gates G10/G11, bảng bài học trong SKILL.md (bramble-defer 170K) — fix: rollout thử quyết định; < 250K thì bỏ ý tưởng (Mode A).
  - [MEDIUM] G6 — 3 tầng thật (planner, plan shape, executor), tầng merge có thể không cần sửa; cả ba trong một package Go — evidence: execution_result.go:15-55 + executable_schema.go:663 `mergeMaps` đã gộp được map namespace lồng — fix: giữ, ghi rủi ro; không thêm việc cho đủ tầng.
  - [MEDIUM] mệnh đề lỗi — field non-null lỗi làm `data` thành null (bubbleUpNullValuesInPlace, executable_schema.go:290) nên "kết quả của các field sau vẫn có trong response" chỉ đúng với field nullable — evidence: `description.md` đoạn 4 — fix: test ca lỗi dùng field nullable; nếu reviewer bắt thì thêm "nullable" vào câu.
  - [LOW] G4 — 4/50 slot đã dùng, các bài ẩn đã biết đều là `@defer`; không loại trừ được bài ẩn về thứ tự mutation — evidence: `bramble-defer/CHECK-LOG.md` prechecks plagiarism list — fix: không; Scope Gate sẽ đo.
- Gates: G1 PASS, G2 RISK (khái niệm `Sequence` của Apollo query planner, khác kiến trúc), G3 PASS, G4 RISK, G5 RISK, G6 RISK, G7 PASS (~9 mệnh đề, 253 từ), G8 PASS, G9 PASS, G10 RISK (không DROP: bản ngây thơ vẫn sai ở ≥3 chỗ chỉ lộ khi chạy — `errgroup.Wait` huỷ `q.ctx`, deadlock channel không buffer, child boundary step đua với mutation sau), G11 PASS (có rủi ro), G12 n/a.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 3, LOW 1
- Next: rollout thử (local-rollout) trước khi viết test/solution.
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: FAIL (sequence length 39.920 < 250K)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-bramble-serial-mutations:c4142ad7b15f` (254d1ed5a005); model sonnet[1m]; Claude Code 2.1.340; mạng chỉ api.anthropic.com.
- Run: `rollout.sh bramble-serial-mutations bramble-serial-mutations/bramble --model "sonnet[1m]"` → `rollouts/20261210-085148/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [HIGH] độ dài run — 39.920 seq, 0 compact, 6 tool call, 1 phút, 0,19 USD; agent đọc 3 file, sửa plan.go + execution.go (124 dòng diff), go test 2 lần rồi dừng — evidence: `rollouts/20261210-085148/summary.txt`, `analysis.md` tín hiệu SHORT/STOPPED_EARLY — fix: không sửa được bằng description; bỏ ý tưởng.
  - [MEDIUM] G10 sai — agent viết đường thực thi riêng cho mutation (`planMutation`, `executeMutation`) nên né cả ba bẫy runtime dự kiến — evidence: `workspace.diff`, lời cuối trong `stream.jsonl` — fix: bài học cho task-generator.
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: quay về task-generator **Mode A** (bỏ ý tưởng; không viết test/solution; draft bramble-defer trên platform không bị đụng).
- Reference result:
- Agreement:
