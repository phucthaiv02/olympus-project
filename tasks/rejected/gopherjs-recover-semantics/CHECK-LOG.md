# Check log — gopherjs-recover-semantics

Task: gopherjs/gopherjs @ c70ca09561 (Go), thư mục task: `gopherjs-recover-semantics/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS | 0 | 4 | 1 | |
| R1 | local rollout (thử trước) | 2026-12-18 | v1 pilot | FAIL (168.524 < 250K) → Mode A | 1 | 1 | 1 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 02:45
- Result: PASS
- Mode: A (task mới, theo `_scout/creator-brief-2026-12-18.md`; repo gopherjs/gopherjs được giao).
- Inputs: repo gopherjs/gopherjs @ c70ca09561b7238dcd075e70118536113ab34acb (master mới nhất, `git ls-remote` 2026-12-18; BSD-2-Clause); slot 4/50 toàn platform, 0/12 của mình, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need gopherjs/gopherjs` không in). Clone đầy đủ `gopherjs/` (`core.autocrlf=false`).
- Run: probe 5 khái niệm trong image (container `--memory 1200m --cpus 2`, `go run` vs `gopherjs run`, diff; `probes/`, output `probes/out/`): float32, kiểu cục bộ trong hàm generic, copy struct/array, NaN trong key map, panic/recover. Chọn panic/recover (`ideation-report.md`); 4 cái còn lại bị loại (G13 hook chung, G3 PR #669 mở, P1 hẹp). Kiểm trùng 8 bước (`dup/`: `code_check.sh` 6 từ khoá, `dup_search.sh` 10 cụm, `pr_code_check.sh` 300 PR trên prelude/natives reflect, `issue_check.sh show` #1126 #1127, nhánh `origin/*`, 3 task gopherjs của project). Viết `ISSUE.md`, `description_vi.md`, `description.md`, `TASK.md` (G1–G15), `task.json` (`go`, `bugfix`, `junit_xml`), `Dockerfile` (byte-identical với `gopherjs-runtime-errors/Dockerfile`: Go 1.21.13 vì `compiler/version_check.go` `GoVersion = 21`, node có sẵn, wrapper stack size, `go install .`). Image `olympus-task-gopherjs-recover-semantics:ef680c509d91` (id `sha256:b54f6b0f85c8…`, `image.json`); kiểm trong image: gopherjs build/chạy được, `gopherjs test` 3 test deferblock PASS. Không viết test/solution, không rollout, không push, không đụng GitHub.
- Findings:
  - [MEDIUM] G13/P4 — rủi ro có hook chung: mọi ngữ cảnh đi qua `$recover`/`$callDeferred` (`compiler/prelude/goroutines.js:10-126`); nếu agent tìm ra cách nhận diện frame tổng quát thì các wrapper còn lại ít, run có thể ngắn như runtime-errors (142K) — evidence: 13/32 probe sai ở 8 đường code khác nhau (`TASK.md` bảng "Hành vi hiện tại"); mẹo `$stackDepthOffset--` có sẵn ở `prelude.js:237,256` — fix: không; rollout thử quyết định (< 250K → Mode A).
  - [MEDIUM] G3/G4 — trùng một phần: PR #1222 OPEN (2023, 1 dòng trong `delegatedCall`) sửa `defer recover()` (#1127); issue #1126 (double panic) mở, không PR; bài ẩn 4/50 có thể nhắm vào hai issue này — evidence: `gh pr view 1222`, `git show f81b87cb` (`origin/fix1127`), `dup/dup_search.txt` — fix: không ở v1; nếu Scope Gate báo derivative thì bỏ ngữ cảnh `defer recover()` trước.
  - [MEDIUM] P3/G14 — vòng thử ở mức vừa, ~35 s (go install 10,9 s + gopherjs run sau rebuild 21,6 s + go run 2,0 s), ngắn hơn khuôn llgo (phút) — evidence: đo trong image cuối, `TASK.md` G14 — fix: không; ghi nhận cho đánh giá rollout.
  - [MEDIUM] Viết description — `description.md` dịch tay, không qua gtx: `make_description.py` nhận HTTP 429 liên tục (>15 lần, 02:10–02:45), curl nhận trang "Sorry..." với mọi query có dấu — evidence: `dup/make_description.log`; gate `--no-translate`: 308 từ, ~13 câu, 0 flag — fix: dịch lại bằng gtx khi endpoint mở (nếu bản gtx khác nghĩa thì giữ bản nào sát `description_vi.md` hơn và ghi lại); TPQ có thể bắt `ai_generated` với bản người viết.
  - [LOW] Fairness — gc không recover qua `reflect.Value.Call` nhưng có qua `reflect.MakeFunc`; description chỉ liệt kê MakeFunc trong danh sách và để phần còn lại cho câu "in giống `go run`" — evidence: `probes/rc_reflectcall`, `probes/rc_makefunc` (output gc trong `probes/out/`) — fix: nếu test kiểm `reflect.Value.Call` và check báo không công bằng thì nêu rõ hoặc bỏ test đó.
- Ghi chú môi trường: trong lúc làm (khoảng 02:20–02:31), Docker engine trả 500 vài phút (nhiều builder của agent khác chạy cùng lúc); sau khi engine lên lại, container `rollout-jpype-generic-conversions-1241` và `rollout-llgo-c-bitfields-1099` không còn trong `docker ps`. Lần build image đầu của task này hỏng vì sự cố đó (`image-build.log` cũ), build lại thành công.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 4, LOW 1
- Next: rollout thử (`local-rollout`, `--model "sonnet[1m]"`) trước khi viết test/solution; < 250K thì quay về task-generator Mode A.
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-18 03:37
- Result: FAIL (168.524 < 250K)
- Run: `bash _scout/queued-rollout.sh gopherjs-recover-semantics gopherjs-recover-semantics/gopherjs` (sonnet[1m], 180 phút, ROLLOUT_MEMORY=1800m, ROLLOUT_CPUS=4); thư mục `rollouts/20261218-030649/`; image `olympus-task-gopherjs-recover-semantics:ef680c509d91`; description dịch tay (gtx 429).
- Số liệu: sequence length 168.524, cửa sổ [168.524], 0 compact, 79 request, 29 phút, 2,54 USD; agent tự kết thúc.
- Findings:
  - [HIGH] có hook chung: một cơ chế đánh dấu frame defer trong prelude phủ hết các ngữ cảnh — evidence: `workspace.diff` `compiler/prelude/goroutines.js | 123`, các file khác ≤ 16 dòng; lời cuối "recover() ... now follows the same rules as gc for every deferred-call form".
  - [MEDIUM] oracle gc dùng như fuzz, 0 lần test đỏ — evidence: `analysis.md` "Chạy test 3 lần, 0 lần có lỗi"; lời cuối "compared ... on four large programs, about 600 lines of output".
  - [LOW] user model không ghi được `/opt/go/bin/gopherjs` — evidence: lời cuối "permission denied"; agent dùng `/tmp/gjs`. Sửa Dockerfile nếu dùng lại.
- Đánh giá: `rollouts/20261218-030649/evaluation.md`.
- Next: Mode A.
