# Check log — prolog-coroutining

Task: ichiban/prolog @ 6375564ab3 (Go), thư mục task: `prolog-coroutining/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A) | 2026-12-09 | v1 | PARTIAL | 0 | 2 | 1 | |
| R1 | build v1 + verify local | 2026-12-09 | v1 | PASS | 0 | 1 | 1 | |
| R1 | platform prechecks | 2026-12-09 | v1 (platform v0, kh7b3cj7gekp269ey5kq7xjq4s8krca9) | FAIL | 1 | 0 | 0 | |

## Entries

### [R1] task-generator (Mode A) — v1 — 2026-12-09
- Result: PARTIAL (chưa chạy: test, solution, Dockerfile; chưa xác nhận bản dịch tay)
- Inputs: repo ichiban/prolog @ 6375564ab31421106e3e1d727e4c0274750cfcd7, ý tưởng từ chính repo (test comment-out freeze/2, `env.go:37`), không lấy từ GitHub issue. Subagent opus đọc code và kiểm trùng 1–8; ứng viên khác đã loại: go-ruleguard (Parent/SinkType), ichiban/prolog `setup_call_cleanup/3` (dự phòng); jsonnet chưa có báo cáo.
- Run: slot (1/50, 2026-12-09) từ `slots.sh usable`; kiểm trùng 1–8 sạch (xem `TASK.md`); description tiếng Việt → tiếng Anh.
- Findings:
  - [MEDIUM] description — gtx dịch sai nghĩa và bỏ nửa câu (kể cả khi chia câu ngắn) — evidence: `desc-vi/description.gtx-raw.md` (vd "merge spell", câu về head unification bị cụt) — fix: bản tiếng Anh viết tay từ bản tiếng Việt; cần người dùng đồng ý (giống bramble-defer).
  - [MEDIUM] độ khó — `freeze/2` riêng lẻ có thể quá dễ — evidence: ước lượng của subagent, chưa chạy — fix: giữ `dif/2`, wake-up khi unify fact, `frozen/2` đúng dạng, `copy_term/2`; rollout local quyết định.
  - [LOW] repo — `main` đứng yên từ 2024-10, nhánh `v2` đang viết lại engine — evidence: lịch sử nhánh — fix: pin vào `main`; theo dõi Scope Gate.
- Counts: HIGH 0, MEDIUM 2, LOW 1
- Next: viết test + solution + Dockerfile (kiểm trong Docker, vì Go bị chặn trên máy), rồi quality-check từ đầu.
- Reference result:
- Agreement:

### [R1] build v1 + verify local (test, solution, Dockerfile) — v1 — 2026-12-09
- Result: PASS (quality-check đầy đủ chưa chạy: checks 4–7 chưa làm; chưa platform)
- Inputs: `test.patch` (`coroutine_7c2e41_test.go` 22 test + `test.sh` 100755), `solution.patch` (`engine/coroutine.go` mới 245 dòng + sửa `env.go`, `vm.go`, `builtin.go`, `interpreter.go`; 277 dòng thêm, 6 xoá), `Dockerfile` (base olympus-base-go), `task.json` (`go`, `feature_request`). Image `olympus-task-prolog-coroutining:v1` build bằng tay (không qua `task_image.sh`), image id chưa ghi.
- Run (Docker, `--network none`, `-u 1000:1000`, `ulimit -s unlimited`, base image local không có user `model`; Go cài trên máy ngày này: go1.27.4):
  - không solution, mode base: 3314 pass, exit 0;
  - không solution, mode new: 22 fail, exit 1 (mọi test mới fail ở base);
  - có solution, mode new: 22 pass, exit 0; mode base: 3314 pass, không hồi quy;
  - `go test -count=5` và `GOMAXPROCS=1 -count=3 -race` trên test mới: ổn định; `go vet`, `gofmt` sạch; `static_gate.sh`: PASS (description 314 từ; tay đếm 14 mệnh đề).
- Findings:
  - [MEDIUM] môi trường — chạy với quyền root thì `TestOpen` (test có sẵn, kiểm quyền file) fail ở base — evidence: `docker run` mặc định root, `fail .../engine TestOpen`; không fail khi `-u 1000:1000` — fix: không cần sửa task; verify phải chạy non-root như platform (user `model`).
  - [LOW] solution — chưa rà đủ nhánh: `findall/3`, `assert` không sao chép goal hoãn (renamedCopy dùng chung), tôi không đặt vào description và không test — evidence: `engine/builtin.go` FindAll dùng `renamedCopy` thuần — fix: để nguyên; ghi để solutionQuality không bất ngờ.
- Counts: HIGH 0, MEDIUM 1, LOW 1
- Next: quality-check đầy đủ (skill `quality-check`: prompt/tests/solution agree, probe từng câu description, mutant), rồi `platform-push` (prechecks, Scope Gate), rồi local-rollout (mục tiêu ≥500K).
- Reference result:
- Agreement:

### [R1] platform prechecks — v1 (platform v0, challenge kh7b3cj7gekp269ey5kq7xjq4s8krca9) — 2026-12-09
- Result: FAIL
- Inputs: `shipd problems create` (draft tạo, 5 file giống bản local sau `problems pull`). `quality-check` đầy đủ chưa chạy (người dùng yêu cầu push luôn); local_prechecks có 2 FAIL giả đã biết (mã `go`/`feature_request` viết thường, CHECKLIST mục 9).
- Run: `shipd checks run-prechecks`: dockerfile PASS, plagiarism_review PASS, problem_and_tests PASS, solution_patch PASS, **github_setup FAIL**. Scope Gate không chạy (prechecks chưa pass).
- Findings:
  - [HIGH] repo — repository_compliance FAIL "No commits in the past year" — evidence: `checks/prechecks-view-2026-12-09.json` (`activeMaintenance: fail`, stars 742, license mit, commit 6375564 ngày 2024-10-15); `gh api repos/ichiban/prolog/commits` mới nhất 2024-10-15 — fix: không sửa được trong repo này (không có commit mới trên `main`); đổi repo (Mode A).
  - Nguyên nhân gốc: bước chọn repo bỏ qua `repo_check.sh` vì repo nằm trong `slots.sh usable`; `repo_check.sh` báo đúng `no commit since 2025-12-09`. Đã thêm bước bắt buộc vào task-generator SKILL.md và CHECKLIST.md; rà 20 repo còn lại trong REPO-SLOTS.csv: đều có commit trong 12 tháng.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: quay về task-generator Mode A với repo khác (ý tưởng go-ruleguard đã scout, quasilyte/go-ruleguard @ 711735fb, commit cuối 2026-11-10). Bỏ ichiban/prolog; test, solution và Dockerfile của task này không dùng lại được cho repo khác.
- Reference result:
- Agreement:
