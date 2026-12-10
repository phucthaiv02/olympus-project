# Check log — llgo-deadlock-detection

Task: xgo-dev/llgo @ 03fc93dd4e (Go), thư mục task: `llgo-deadlock-detection/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot, chưa có test/solution) | PASS | 0 | 2 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | PARTIAL (Docker sập ở phút 22; 181.220 tới lúc ngắt) | 1 | 0 | 1 | |
| R1 | local rollout (thử trước, lần 2) | 2026-12-10 | v1 pilot | PARTIAL (huỷ: kẹt ở giới hạn 3 GB; 125.764 tới lúc huỷ) | 1 | 0 | 1 | |
| R1 | local rollout (thử trước, lần 3) | 2026-12-10 | v1 pilot | FAIL (181.475 < 250K) | 1 | 1 | 1 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10
- Result: PASS
- Inputs: repo xgo-dev/llgo @ 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (Apache-2.0, 869 stars, commit cuối 2026-12-09, `repo_check.sh` OK); slot 1/50 toàn platform, 1/12 của mình, kiểm 2026-12-10 (`slots.sh usable`, `slots.sh need` không in ra repo). Ý tưởng bugfix "chương trình native treo thay vì báo `fatal error: all goroutines are asleep - deadlock!`" do orchestrator đưa từ research chỉ đọc; mọi khẳng định đã được đọc lại trong code (xem `TASK.md`, mục "Verified facts").
- Run: Mode A. Clone đầy đủ vào `llgo/` (`core.autocrlf=false`, checkout pin; thêm `.gitignore` cục bộ `llgo/` trong thư mục task vì không sửa file ngoài thư mục). Kiểm trùng 8 bước bằng `code_check.sh`, `dup_search.sh`, `pr_code_check.sh`, `issue_check.sh show` (#2780, #2676), rà 40 fork mới nhất + nhánh của 12 fork mới push, `gh search code`, grep task trong project: sạch (bảng trong `TASK.md`). Phần lịch sử của `code_check.sh` (`git log -S` toàn repo) chưa xong trong phiên, thay bằng `git log -S` giới hạn `runtime dev`. Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx; `uv` không có trên PATH nên chạy `make_description.py` bằng Python 3.12 hệ thống; 2 lượt gtx đầu cắt mất câu dài nên chia câu rồi dịch lại; sửa tay 11 chỗ nghĩa, ghi trong `TASK.md`; bản thô `desc-vi/description.gtx-raw.md`), `TASK.md` (G1–G12, tầng, hành vi cần test, 14 mệnh đề), `task.json` (`go`, `bugfix`, `junit_xml`), `Dockerfile` (bản sao byte-identical của `llgo-trimpath/Dockerfile`, cùng commit). Không viết test.patch/solution.patch, không chạy Docker, không đụng platform hay GitHub.
- Findings:
  - [MEDIUM] G1 — có mẫu một phần để chép: accounting "durably blocked" của `testing/synctest` đã gắn Block/Wake ở chính các chỗ chờ channel, select, Cond, WaitGroup — evidence: `runtime/internal/runtime/synctest.go:15-18,82-130`, `z_chan.go:327,920`, `lib/runtime/sema_llgo.go:221`, `synctest_sema_llgo.go:39` — fix: chưa; mutex, timer thật, trigger khi goroutine cuối thoát và fast path không có mẫu. Rollout thử quyết định.
  - [MEDIUM] G10 — độ dài run chưa đo; dự đoán độ dài đã sai 9/9 lần — evidence: bảng bài học trong `.claude/skills/task-generator/SKILL.md` (llgo-trimpath 163K cùng repo) — fix: chạy `local-rollout` (`sonnet[1m]`) trước khi viết test/solution; < 250K thì bỏ (Mode A).
  - [LOW] hành vi ở base chưa chạy thật (suy ra từ code: `chanBlockForever` lặp `park()` vô hạn, `semaAcquire` chờ futex, không có kiểm tra nào) — evidence: `chan_sync_hosted.go:74-82`, `chan_sync_address.go:455-463`, `proc.go:131-139` — fix: xác nhận khi viết test (base phải treo/timeout với 4 ví dụ trong `ISSUE.md`).
  - [LOW] PR mở #3317 (2026-12-09) viết lại select trong `z_chan.go` (+186/−289), khác cơ chế — evidence: `gh pr view 3317 --json files`; diff chỉ chạm các dòng synctest có sẵn — fix: không cần; kiểm lại trùng ngay trước Scope Gate.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 2, LOW 2
- Next: rollout thử (local-rollout) trước khi viết test/solution
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: PARTIAL (run bị ngắt do môi trường; số đo không dùng để quyết định)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-llgo-deadlock-detection:a89e24eee0c9` (9bb27713b5cf); model sonnet[1m]; Claude Code 2.1.340; mạng chỉ api.anthropic.com.
- Run: `rollout.sh llgo-deadlock-detection llgo-deadlock-detection/llgo --model "sonnet[1m]"` → `rollouts/20261210-090456/` (summary.txt, analysis.md, evaluation.md; workspace.diff rỗng).
- Findings:
  - [HIGH] môi trường — Docker Desktop mất kết nối sau 22 phút, agent exit=127, diff không lấy được; trước đó 2 lệnh trong container báo "out of memory" — evidence: `rollout-run.log` ("failed to connect to the docker API at npipe:////./pipe/dockerDesktopLinuxEngine"), `rollouts/20261210-090456/analysis.md` mục Môi trường — fix: chạy lại khi Docker ổn định và đủ RAM (tắt container khác).
  - [LOW] số đo tới lúc ngắt — 181.220 seq, 0 compact, 63 tool call (build 13, run 21, edit 11), sửa đầu ở call 29, agent vẫn đang lặp build→chạy→sửa — evidence: `analysis.md` mục Con số/Diễn tiến — fix: không; chỉ là tín hiệu.
- Counts: HIGH 1, MEDIUM 0, LOW 1
- Next: tạm dừng theo yêu cầu người dùng; khi tiếp tục thì chạy lại rollout thử (stage này) trên cùng description và Dockerfile.
- Reference result:
- Agreement:

### [R1] local rollout (thử trước, lần 2) — v1 — 2026-12-10
- Result: PARTIAL (huỷ do container kẹt ở giới hạn RAM 3 GB; số đo không dùng để quyết định)
- Inputs: như lần 1; image `olympus-task-llgo-deadlock-detection:a89e24eee0c9` (9bb27713b5cf); `ROLLOUT_MEMORY` mặc định 3g.
- Run: `rollout.sh llgo-deadlock-detection llgo-deadlock-detection/llgo --model "sonnet[1m]"` → `rollouts/20261210-094555/` (summary.txt, analysis.md, evaluation.md).
- Findings:
  - [HIGH] môi trường — container 2,974 GiB / 3 GiB, CPU 812%, 544 pid, `docker exec` treo > 120 s; không có request mới từ ~10:19 đến 11:05 — evidence: `docker stats --no-stream` lúc 11:06, `rollouts/20261210-094555/stream.jsonl` (lệnh cuối "did not complete within its 200s timeout and was moved to the background") — fix: người dùng đồng ý huỷ và chạy lại với `ROLLOUT_MEMORY=6g`.
  - [LOW] số đo tới lúc huỷ — 125.764 seq, 0 compact, 47 tool call (run 23, edit 13, build 5) — evidence: `analysis.md` mục Con số — fix: không.
- Counts: HIGH 1, MEDIUM 0, LOW 1
- Next: chạy lại rollout thử với `ROLLOUT_MEMORY=6g` (lần 3).
- Reference result:
- Agreement:

### [R1] local rollout (thử trước, lần 3) — v1 — 2026-12-10
- Result: FAIL (sequence length 181.475 < 250K)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-llgo-deadlock-detection:a89e24eee0c9` (bb27713b5cf); model sonnet[1m]; Claude Code 2.1.340; `ROLLOUT_MEMORY=6g` (người dùng đồng ý; lần 2 kẹt ở 3 GB); mạng chỉ api.anthropic.com.
- Run: `ROLLOUT_MEMORY=6g rollout.sh llgo-deadlock-detection llgo-deadlock-detection/llgo --model "sonnet[1m]"` → `rollouts/20261210-110935/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [HIGH] độ dài run — 181.475 seq, 0 compact, 72 tool call (run 39, build 13, edit 12), 34 phút, 2,33 USD; agent tự dừng, diff 986 dòng / 14 file đúng các tầng dự kiến, 3 lần chạy test không đỏ — evidence: `rollouts/20261210-110935/summary.txt`, `analysis.md`, `workspace.diff` — fix: không sửa được bằng description; bỏ ý tưởng.
  - [MEDIUM] G10 — các bẫy dự kiến (hand-off, timer, AfterFunc, goroutine thoát cuối) được agent xử lý ngay khi viết, không qua vòng đỏ; vòng thử chỉ build chương trình, không build lại compiler — evidence: `analysis.md` (Chạy test 3 lần, 0 lần có lỗi) — fix: bài học cho task-generator.
  - [LOW] ba lần chạy (181K ngắt, 126K huỷ, 181K xong) cùng một hướng, số đo ổn định — evidence: các entry rollout trước trong log này.
- Counts: HIGH 1, MEDIUM 1, LOW 1
- Next: quay về task-generator **Mode A** (bỏ ý tưởng; không viết test/solution; draft llgo-trimpath trên platform không bị đụng). Ứng viên kế: llgo C union / bit-field.
- Reference result:
- Agreement:
