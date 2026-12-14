# Check log — gotreesitter-injection-ranges

Task: odvcencio/gotreesitter @ 37963aee13 (Go), thư mục task: `gotreesitter-injection-ranges/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A) | 2026-12-10 | v1 | PASS | 0 | 3 | 2 | |
| R1 | quality-check (rút gọn) | 2026-12-10 | v1 | PASS | 0 | 0 | 4 | |
| R1 | 3 platform prechecks | 2026-12-10 | v1 | PASS (sau khi đổi category → bugfix) | 1 | 0 | 1 | |
| R1 | 4 Scope Gate | 2026-12-10 | v1 | PASS (high, 0/436) | 0 | 0 | 0 | |
| R1 | 4b local rollout | 2026-12-10 | v1 | FAIL (98K) | 2 | 0 | 1 | |

## Entries

### [R1] task-generator (Mode A) — v1 — 2026-12-10 02:30
- Result: PASS
- Inputs: repo odvcencio/gotreesitter @ 37963aee13a16d7b2c57e7795e595ec759ffb902 (MIT), ý tưởng "injection ranges theo tree-sitter (bỏ node con, include-children, combined, #offset!) cho InjectionParser và Highlighter" do orchestrator chọn (scout đã kiểm trùng); slot 5/50 (của mình 0/12, kiểm 2026-12-09).
- Run: Mode A (task mới). Kiểm trong Docker/host trước khi viết test: blockquote fence `> ```go` cho `code_fence_content (block_continuation) (block_continuation)`, cây Go hiện có 2 `ERROR`, highlighter tô `>` là `operator` (đúng như ý tưởng). Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx `desc-vi/description.gtx-raw.md` cắt mất đoạn đầu sau 3 từ, nên dịch tay từng câu), `TASK.md` (bảng trùng 5 bước, chạy lại `gh pr/issue list`, `gh search code`, so fork), `task.json`, `Dockerfile`, `test.patch` (`test.sh` 100755 + `roottest/injection/injection_ranges_6e2b9d_test.go`, 11 test, package riêng để `RegisterHighlighterInjection("html", …)` không ảnh hưởng test khác), `solution.patch` (`internal/engine/injection_ranges.go` mới + sửa `injection.go`, `highlight_injections_exec.go`, `grammars/markdown_injection_register.go`, và thêm `(#set! injection.include-children)` vào query của 3 file test engine có sẵn).
- Findings:
  - [MEDIUM] độ dài run — solution khoảng 470 dòng thêm, thuật toán `intersect_ranges` của tree-sitter-highlight là thứ đã biết; agent mạnh có thể xong dưới 500K — evidence: `solution.patch` (866 dòng diff, 1 file mới + 3 file nguồn) — fix: chưa; local rollout quyết định.
  - [MEDIUM] solution sửa test có sẵn — ngôn ngữ giả `content -> TEXT` của engine có một node con có tên phủ hết nội dung, nên quy tắc mặc định làm `TestInjectionParserBasic` và 9 test khác ra 0 injection — evidence: `go test ./internal/engine -run Inject` trước khi sửa: "expected 1 injection, got 0" (10 test) — fix: thêm `(#set! injection.include-children)` vào query của các test đó (local_prechecks WARN "solution.patch sửa 3 file trông như file test").
  - [MEDIUM] "named children" khác upstream (upstream bỏ mọi node con) — grammar markdown ở đây cho `code_fence_content` các node con ẩn danh `:`/`=`, bỏ chúng sẽ làm hỏng `:=` — evidence: probe in cây: `code_fence_content [10,28) … : [12,13) = [13,14) block_continuation [17,19)` — fix: description ghi rõ "named children".
  - [LOW] description 344 từ (mục tiêu 330), khoảng 14 mệnh đề — evidence: `make_description.py --no-translate`: "words: 344" — fix: giữ; nếu Scope Gate/descriptionQuality chê thì bỏ câu list item hoặc câu UTF-16.
  - [LOW] test có sẵn `roottest/parse TestReleaseTokenInvariantFallbackLongestMatch` fail trên host Windows cả khi chưa có solution? (chưa xác nhận trên host vì git stash bị chặn) — evidence: host `go test ./roottest/parse` với solution: "real edit bypassed reparsing" — fix: xem kết quả base trong Docker (entry quality-check).
- Phần test và solution phải sửa theo: không (v1). Đã sửa trong lúc làm: giữ injection cho node nội dung rỗng (MISSING) như trước, vì `TestInjectionParseEmptySpanDoesNotReuseTree` yêu cầu một range rỗng.
- Counts: HIGH 0, MEDIUM 3, LOW 2
- Next: stage 2 quality-check (rút gọn: static gate + verify + local prechecks).
- Reference result:
- Agreement:

### [R1] quality-check (rút gọn) — v1 — 2026-12-10 05:02
- Result: PASS (chỉ check 1–3; checks 4–7 không chạy theo chỉ thị; base Docker chỉ chạy 1 lần mỗi ca)
- Inputs: description.md (344 từ, sha256 169f0468be6e…), test.patch (78763745f509…), solution.patch (9e74b7674891…), Dockerfile (83005a5026cb…), image `olympus-task-gotreesitter-injection-ranges:c25e439e6dda` (id 11f714b9d907).
- Run: `static_gate.sh` PASS (WARN 344 từ); `local_prechecks.sh` PASS trừ 2 FAIL đã biết của script (language/category viết thường) và 2 WARN (352 từ kèm title; solution sửa 3 file test). verify.sh bị Docker Desktop sập giữa chừng (03:00 và 03:25, thiếu RAM khi nhiều agent cùng chạy), nên chạy tay tuần tự bằng `work/run_verify.sh` (`--network none`, user `model`, `--memory 2500m --cpus 2 GOMAXPROCS=2`, dưới `dlock.sh`). Artifacts: `checks/verify-manual-0342/`, `checks/verify-manual-0407/`, log host ở `work/host-*.log`.
- Kết quả verify:
  - Docker, new không solution: 0 pass / 11 fail (2 lần); new có solution: 11/11 pass (2 lần); junit 11 testcase mỗi file.
  - Docker, base với `test.sh` cuối (`-p 1`, skip 2 test fail sẵn + 8 invariant gate, không có `grammars`): không solution 1272 pass / 0 fail / 16 skip (exit 0, 234 s), có solution 1272 / 0 / 16 (exit 0, 285 s) — `checks/verify-manual-0407/summary.txt`.
  - Docker, base bản trước (`-p 1`, chưa skip invariant gate): không solution và có solution giống hệt nhau, 1253 pass / 0 fail / 15 skip; `.`, `internal/query`, `roottest/highlight`, `roottest/parse`, `roottest/query` ok; `internal/engine` bị OOM-kill (`signal: killed`) ở `TestIncrementalInvariantGatePython/python_large_indent.py` ở cả hai lượt.
  - Host Windows (Go 1.27), base đủ 7 package kể cả `grammars` và `internal/engine` không giới hạn RAM: không solution và có solution đều 1903 pass, chỉ fail 2 test có sẵn của roottest/parse (`TestRustLineCommentTextEditUsesInvariantReuse`, `TestReleaseTokenInvariantFallbackLongestMatch`); new 11/11 với solution.
- Findings:
  - [LOW] check 3 — base trong Docker chỉ chạy 1 lần mỗi ca (new chạy 2 lần, ổn định) vì hàng đợi khoá Docker — evidence: `checks/verify-manual-0407/summary.txt` — fix: lặp thêm khi rảnh; host Windows cho cùng kết quả.
  - [LOW] check 2 — base bỏ `grammars` và skip 8 invariant gate + 2 test fail sẵn để vừa 2,5 GB — evidence: `checks/verify-manual-0335/tests-base-1.log` và `verify-manual-0342/tests-base-1.log` `signal: killed` — fix: đã ghi trong TASK.md; nếu platform có nhiều RAM hơn có thể bỏ skip invariant gate.
  - [LOW] check 1 — mọi test mới fail ở base vì đúng lý do (range gộp một khối, `>` tô `operator`, không có highlight lồng) — evidence: `checks/verify-manual-0342/tests-new-1.log`.
  - [LOW] môi trường — Docker Desktop sập hai lần lúc lượt base đầu tiên chạy không giới hạn RAM — evidence: `checks/verify-manual-0243/tests-base-1.log` "error waiting for container: unexpected EOF" — fix: luôn chạy với `--memory 2500m` và dưới `dlock.sh`.
- Counts: HIGH 0, MEDIUM 0, LOW 4
- Next: stage 3 platform-push (prechecks) nếu orchestrator cho phép.
- Reference result:
- Agreement:

### [R1] stage 3 Platform prechecks — v1 (platform v0 → v1) — 2026-12-10
- Result: PASS (sau một lượt FAIL)
- Inputs: challenge `kh7d4eth7kzf5647659tb4wrn98kr7qr`; `checks/prechecks-2026-12-10.json`, `checks/checks-view-2026-12-10.json`; 5 file pull về khớp byte với local.
- Findings:
  - [HIGH, đã sửa] category_alignment FAIL lượt đầu — evidence: "Suggested category: bugfix. The primary goal is correcting wrong behavior. The description's own example says the `> ` prefixes are currently treated as Go code…". Đã đổi `task.json` category `feature_request` → `bugfix`, push lại: mọi precheck PASS.
  - [LOW] sequence_length_prediction chỉ PASS ở mức 200K — evidence: "Orion runs on this task are not predicted to fall under 200K tokens."
- Ghi chú: llm_dedup overall "distinct" (cao nhất 0.606).
- Counts: HIGH 1 (đã sửa), MEDIUM 0, LOW 1
- Next: stage 4 Scope Gate.

### [R1] stage 4 Scope Gate — v1 — 2026-12-10
- Result: PASS
- Inputs: job `nx72e5a3erh9kh7bsdgczq4y598ks1yq`; `checks/scope-gate-2026-12-10.json`. 4 token.
- Findings: không có finding chặn. Nguyên văn: "Pass: no candidate or candidate set covers the authored core; no qualifying public fix, rejection, removal, or repo-goal conflict was found." Confidence high; ứng viên gần nhất 0/436 dòng trùng.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: stage 4b local rollout.

### [R1] stage 4b Local rollout — v1 — 2026-12-10
- Result: FAIL
- Inputs: model `sonnet[1m]` (Claude Code 2.1.340), image `olympus-task-gotreesitter-injection-ranges:c25e439e6dda` (11f714b9d907), container giới hạn 3 GB, run `gotreesitter-injection-ranges/rollouts/20261210-055146/` (`evaluation.md`).
- Số liệu: sequence length 98.188 (ngưỡng 500.000), cửa sổ [98188], 0 compact, 26 request, 7 phút, $0,82.
- Findings:
  - [HIGH] quá ngắn — 20% ngưỡng — evidence: `summary.txt` "KẾT QUẢ: FAIL"; `analysis.md` SHORT.
  - [HIGH] agent viết một hàm vùng dùng chung theo thuật toán upstream rồi tự dừng — evidence: `analysis.md` STOPPED_EARLY; `workspace.diff` thêm `internal/engine/injection_regions.go`; lời cuối "both users of injection queries now share one detection function".
  - [LOW] `analysis.md` báo NO_EDIT nhầm (agent sửa qua shell) — evidence: `workspace.diff` có 8 file.
- Counts: HIGH 2, MEDIUM 0, LOW 1
- Next: quay về task-generator, Mode A.
- Reference result:
- Agreement:
