# Check log — gopherjs-runtime-errors

Task: gopherjs/gopherjs @ c60e599cb2 (Go), thư mục task: `gopherjs-runtime-errors/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot, chưa có test/solution) | PASS | 0 | 3 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | FAIL (142.054 < 250K) | 1 | 1 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10
- Result: PASS
- Inputs: repo gopherjs/gopherjs @ c60e599cb24a9b47c5a11ada704aa1e573a869f2 (BSD-2-Clause, 13.2K stars, commit cuối 2026-12-01; `git ls-remote` 2026-12-10: master = pin); slot 4/50 toàn platform, 0/12 của mình, kiểm 2026-12-10 (`slots.sh usable`; `slots.sh need` không in ra repo; `repo_check.sh` OK). Ý tưởng bugfix "run-time panic của GopherJS phải là runtime.Error giống gc" do orchestrator đưa từ research chỉ đọc; từng khẳng định đã đọc lại trong code (`TASK.md`, mục "Verified facts"), thêm hai gap mới tìm thấy (plainError: nil map / channel không có tiền tố `runtime error: `; type assertion luôn in "interface"), loại các case đã khớp gc (chia cho 0, nil deref của PR #1435, gọi func nil, gọi method trực tiếp trên interface nil, so sánh uncomparable).
- Run: Mode A. Clone đầy đủ vào `gopherjs/` (`core.autocrlf=false`, checkout pin; `.gitignore` cục bộ). Kiểm trùng 8 bước: `code_check.sh` 8 từ khoá, `dup_search.sh` 10 cụm, `pr_code_check.sh` (400 PR, 4 đường dẫn, 7 grep), `gh pr diff 1435/1462`, `issue_check.sh show` #543 #732 #563 #323 #856 #1415, 30 fork mới nhất + compare 9 fork + nhánh 5 fork, so với 2 task gopherjs cũ; kết quả trong `dup/` và bảng `TASK.md`: không có bản cài đặt hay PR nào, #563 và #323 còn mở, maintainer coi #563 là bug. Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx bằng Python hệ thống, lượt 2 dịch đủ, 7 chỗ sửa tay ghi trong `TASK.md`, bản thô `desc-vi/description.gtx-raw.md`), 275 từ, 15 mệnh đề, không có đoạn loại trừ, không nêu chuỗi lỗi; `TASK.md` (G1–G15, tầng, hành vi cần test, rủi ro); `task.json` (`go`, `bugfix`, `junit_xml`); `Dockerfile` byte-identical với `gopherjs-pointer-conversions/Dockerfile` (`cmp` khớp; `go.mod` vẫn `go 1.21`, `compiler/version_check.go` `Version = "1.21.0+go1.21.13"`, `GoVersion = 21` nên giữ go1.21.13). Không viết test.patch/solution.patch, không chạy Docker, không đụng platform hay GitHub.
- Findings:
  - [MEDIUM] G4/G5 — gap nằm trong danh sách known-fail của `tests/gorepo/run.go` (issue19113, issue30116, issue51521) nên là "chỗ thiếu hiển nhiên"; 4/50 bài nộp ẩn trên repo có thể đã nhắm vào đây — evidence: `tests/gorepo/run.go:106,110,111,143`; `slots.sh usable` `4,50` — fix: không; Scope Gate quyết định.
  - [MEDIUM] G2 — định dạng thông báo (boundsError, plainError) chép được từ `runtime/error.go` trong GOROOT của image — evidence: Go 1.21 runtime có sẵn ở `/usr/local/go1.21/src/runtime/error.go` (Dockerfile) — fix: không; phần lõi (điểm phát ở compiler, prelude, channel nil, hash) không có mẫu.
  - [MEDIUM] G10/G14 — độ dài run chưa đo; vòng thử ước lượng 1–2 phút (go install + biên dịch lại stdlib sang JS vì cache theo mtime của binary, `build/build.go:1194`), chưa đo — evidence: bảng bài học trong `.claude/skills/task-generator/SKILL.md` — fix: rollout thử trước khi viết test/solution; < 250K thì Mode A.
  - [LOW] 15 mệnh đề, đúng giới hạn — evidence: `TASK.md` mục "Requirement clauses" — fix: nếu descriptionQuality báo "too many requirements" thì bỏ type assertion và method value trước.
  - [LOW] hành vi ở base chưa chạy thật (host chặn binary go test, không dùng Docker ở stage này); mọi khẳng định "không panic" suy từ code — evidence: `compiler/expressions.go:549`, `compiler/prelude/goroutines.js:287-291`, `compiler/prelude/types.js:41-46` — fix: xác nhận trong image trước khi viết test.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 3, LOW 2
- Next: rollout thử (local-rollout) trước khi viết test/solution
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: FAIL (sequence length 142.054 < 250K)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-gopherjs-runtime-errors` (c624c15c72b1); model sonnet[1m]; Claude Code 2.1.340; RAM 3 GB; mạng chỉ api.anthropic.com.
- Run: `rollout.sh gopherjs-runtime-errors gopherjs-runtime-errors/gopherjs --model "sonnet[1m]"` → `rollouts/20261210-132648/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [HIGH] độ dài run — 142.054 seq, 0 compact, 66 tool call (run 33, build 12, edit 10, test 3 với 1 lần đỏ), 22 phút, 1,79 USD; agent tự dừng sau khi so với `go run` — evidence: `rollouts/20261210-132648/summary.txt`, `analysis.md` — fix: không sửa được bằng description; bỏ ý tưởng.
  - [MEDIUM] G13/G2 — các ngữ cảnh là điểm phát lỗi tìm được bằng grep, thông báo gc có sẵn trong GOROOT `runtime/error.go`; agent sửa 7 file trong một lượt — evidence: `workspace.diff` — fix: bài học cho task-generator.
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: quay về task-generator **Mode A** (bỏ ý tưởng; không viết test/solution).
- Reference result:
- Agreement:
