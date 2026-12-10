# Check log — brython-exception-context

Task: brython-dev/brython @ 39de706d93 (Python repo, code in JavaScript `www/src/`), thư mục task: `brython-exception-context/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot, chưa có test/solution) | PASS | 0 | 4 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | FAIL cận ngưỡng (247.547 < 250K) | 1 | 1 | 0 | |
| R1 | build v1 tests/solution | 2026-12-10 | v1 (test.patch + solution.patch) | PASS | 0 | 2 | 3 | |
| R1 | platform prechecks | 2026-12-10 | v1 (kd79q4bb…) | PASS sau khi đổi tên test (1 WARN) | 0 | 1 | 1 | |
| R1 | Scope Gate | 2026-12-10 | v1 (platform v0) | PASS (high; overlap 32–33% với 2 bài khác, distinct) | 0 | 3 | 0 | |
| R1 | platform TPQ (descriptionQuality) | 2026-12-10 | v1 (platform v0) | FAIL (too_prescriptive, major) | 1 | 0 | 0 | |
| R2 | description ×10 vòng + TPQ | 2026-12-10 | r1–r10 | FAIL 10/10 (too_prescriptive) | 1 | 1 | 0 | |
| R2 | quyết định | 2026-12-10 | — | DROPPED (người dùng bỏ task) | 0 | 1 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10
- Result: PASS
- Inputs: repo brython-dev/brython @ 39de706d93c5d064621e25f6ea9098cbac151f69 (BSD-3-Clause, 6.606 stars, commit cuối 2026-12-09; `git ls-remote` 2026-12-10: master = pin); slot 1/50 toàn platform, 0/12 của mình, kiểm 2026-12-10 (`slots.sh usable`; `slots.sh need` không in ra repo; `repo_check.sh` OK). Ý tưởng bugfix "implicit exception chaining và trạng thái exception đang xử lý giống CPython ở mọi ngữ cảnh" do orchestrator đưa từ research; từng khẳng định đã đọc lại trong code và chạy probe (`TASK.md`, mục "Verified facts").
- Run: Mode A. Clone đầy đủ vào `brython/` (`core.autocrlf=false`, checkout pin; `.gitignore` cục bộ). Viết loader Node chung `env/brython-run` (nạp `www/src/*.js` theo `scripts/core_scripts.py` + `brython_stdlib.js`), chạy 72 probe (`work/probes/ctx.py`, `ctx2.py`) trên Brython và CPython 3.12.10 của host: 32/46 và 20/35 dòng khác CPython. Đo một "lần thử đầu" 10 dòng (`work/naive-first-attempt.diff`): còn 12 + 13 dòng khác ở ≥ 8 đường code (G10). Kiểm trùng 8 bước: `code_check.sh` 6 từ khoá, `dup_search.sh` 12 cụm, `pr_code_check.sh` (300 PR, 4 file, 5 grep, 0 trùng), `issue_check.sh show` #1860 #930 #2940, 30 fork mới nhất + compare 13 fork, 643 nhánh của fgallaire (lọc, fetch 18, lưu 7 diff `dup/fg-*.diff`), áp lại logic `handler-restores-exception` bằng tay và chạy probe. Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx bằng Python hệ thống, 3 lượt: lượt 0 cắt mất câu generator và đảo nghĩa câu traceback, lượt 1 vẫn cắt; lượt 2 đủ; 13 chỗ sửa tay ghi trong `TASK.md`; bản thô `desc-vi/description.gtx-raw*.md`), 322 từ, 15 mệnh đề, không có đoạn loại trừ, không đưa output mong đợi; `TASK.md` (G1–G15, tầng, hành vi cần test, rủi ro); `task.json` (`python`, `bugfix`, `junit_xml`); `Dockerfile` (base python: Node 24 có sẵn, CPython 3.15.3 build từ tarball sha256 đã kiểm, `brython-run` nhúng bằng `COPY <<'EOF'`). Không viết test.patch/solution.patch, không chạy Docker, không đụng platform hay GitHub.
- Findings:
  - [MEDIUM] G14 — vòng thử rất rẻ: sửa một file `www/src/*.js` rồi `brython-run prog.py` ≈ 1,1 s, không có bước build — evidence: `time node env/brython-run --root brython work/probes/ctx.py` → real 0m1.099s — fix: không; giữ vì G13/G15 mạnh và G10 đo được ≥ 8 chỗ sai chỉ lộ khi chạy; rollout thử quyết định (< 250K → Mode A).
  - [MEDIUM] G13 — có một hook chung một phần: `get_exc` đi qua mọi frame + gán `__context__` trong `$B.RAISE` sửa 20/32 dòng probe lô 1 chỉ với 10 dòng — evidence: `work/naive-first-attempt.diff`, `work/probes/ctx.naive` (12 dòng còn khác) — fix: không; các ngữ cảnh còn lại (finally, with, generator, except*, exec/eval, traceback không bắt) đều nêu trong description.
  - [MEDIUM] G3 — fgallaire có 2 nhánh chưa merge, chưa PR chạm một phần: `handler-restores-exception` (ce51faa5, khôi phục exception của handler ngoài sau try lồng; sửa 2/32 dòng probe) và `except-star-group` (59903a74, lưu/khôi phục quanh `except*`) — evidence: `dup/fg-handler-restores-exception.diff`, `dup/fg-except-star-group.diff`, `work/probes/ctx.fg1` — fix: không DROP (chỉ 1–2 ngữ cảnh, ~6% probe); test sau này phải rộng để phần trùng nhỏ; kiểm lại trước Scope Gate xem đã merge chưa.
  - [MEDIUM] G5 — bộ test của CPython (`Lib/test/test_raise.py` TestContext, `test_exceptions.py`, `test_generators.py`) có trong image (CPython 3.15.3) làm oracle sẵn cho nhiều ngữ cảnh — evidence: Dockerfile cài CPython 3.15.3 đầy đủ — fix: không; không chép được thành bản cài đặt.
  - [LOW] oracle trên host là CPython 3.12.10, không phải 3.15 (tải bản Windows 3.15 bị chặn) — evidence: `python --version` → 3.12.10; `work/probes/*.cpy` — fix: chạy lại mọi probe bằng `python3.15` trong image trước khi viết test.
  - [LOW] description nêu tên lệnh môi trường `brython-run`; Task Prompt Quality có thể coi là chi tiết môi trường — evidence: `description.md` câu cuối — fix: không; lý do trong `TASK.md` mục Environment.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 4, LOW 2
- Next: rollout thử (local-rollout) trước khi viết test/solution
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: FAIL (cận ngưỡng: 247.547 < 250K)
- Inputs: `description.md`, `Dockerfile` v1 (không có test/solution); image `olympus-task-brython-exception-context` (b1e9daed60d8); model sonnet[1m]; Claude Code 2.1.340; RAM 3 GB; mạng chỉ api.anthropic.com.
- Run: `rollout.sh brython-exception-context brython-exception-context/brython --model "sonnet[1m]"` → `rollouts/20261210-135135/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [HIGH] độ dài run — 247.547 seq, 0 compact, 142 tool call (run 77, edit 57), 51 phút, 4,65 USD; thiếu ~2.500 so với ngưỡng pilot — evidence: `rollouts/20261210-135135/summary.txt`, `analysis.md` — fix: người dùng quyết bỏ (Mode A) hay Mode B đào sâu rồi chạy lại.
  - [MEDIUM] P3 yếu + oracle trong image — agent tự fuzz ~400 chương trình so với `python3.15` tới khi khớp; mỗi vòng ~1 s — evidence: lời cuối trong `stream.jsonl`, `workspace.diff` (5 file, 1.451 dòng) — fix: bài học cho task-generator.
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: chờ người dùng quyết (Mode A hoặc Mode B).
- Reference result:
- Agreement:

### [R1] build v1 tests/solution — v1 — 2026-12-10
- Result: PASS
- Inputs: `description.md` (không sửa), `Dockerfile` v1; image `olympus-task-brython-exception-context:1b38a2d30d9f` (id `sha256:b1e9daed60d8…`, `image.json`); repo @ 39de706d93; worktree `work/sol`; pilot `rollouts/20261210-135135/workspace.diff`.
- Run: viết `solution.patch` (5 file `www/src`: `py_exceptions.js`, `ast_to_js.js`, `py_generator.js`, `py_utils.js`, `builtin_modules.js`; +286/−151; không đụng `brython.js`/bundle) và `test.patch` (`test.sh` 100755 + `www/tests/exc_ctx_4b9e21/`: `compare.py`, `test_exception_context.py` 33 test (23 chương trình + 10 traceback không bắt), `test_brython_suite.py` 26 test (22 script `www/tests` + 4 chương trình đã khớp CPython ở base)); so sánh từng chương trình với `python3.15` trong image; chi tiết hành vi ở `TASK.md` mục "Behaviours covered by the tests". Kiểm trong container mới, `--network none`, `--memory 3g`: base trên base `26 passed`; new trên base `33 failed` (cả 33 fail đúng lý do: output khác CPython); có solution: base `26 passed`, new 3 lần `33 passed` ×3 (11 s/lần); new dưới user `nobody` với `--output_path` tương đối: `33 passed`, xml được ghi. `static_gate.sh`: PASS (patch áp được, 322 từ). Log: `work/verify/out2/*.log`.
- Findings:
  - [MEDIUM] độ chặt so với pilot — pilot Sonnet (247K) chỉ fail 1/33 test new (`test_raise_from_and_suppress_context`: gán `__cause__` phải bật `__suppress_context__`, `cause_sets_suppress False` / `preset_cause ... suppress=False`) và làm hỏng 1 test base (`test_script[test_itertools]`: `RuntimeError: generator raised StopIteration` trong `itertools.groupby`) — evidence: `work/verify/out2/new_on_pilot.log`, `base_on_pilot.log` — fix: không sửa test (mọi assertion đều theo description); độ khó phải đến từ rollout trên platform, Orion giải ≤ 25% chưa chắc.
  - [MEDIUM] `except*` của Brython còn lỗi riêng ngoài phạm vi: exception raise trong mệnh đề `except*` không được gói vào `ExceptionGroup` mới, exception trần không khớp bị ném lại dưới dạng group — evidence: probe `work/scratch/q2.py`, bản cũ `work/scratch/p/t06_except_star.py` (base: `C` thoát ra trực tiếp) — fix: test `except*` chỉ kiểm context/trạng thái bên trong mệnh đề và sau câu lệnh, không để exception thoát khỏi mệnh đề `except*`; solution chỉ sửa phần cần cho `sys.exception()` (chạy mệnh đề một lần với subgroup khớp, group bọc `''`).
  - [LOW] traceback không bắt chỉ so các dòng exception và câu nối, không so dòng frame/tên file — evidence: `compare.py` `chain_lines`; Brython in `prog.py#__main__` và thêm frame trong traceback của exception context (`work/scratch/p/t13_raise_forms.py` lần đầu) — fix: không; đúng phạm vi câu "show all the exceptions in the chain, in the same order and with the same linking sentences".
  - [LOW] chỉ so stdout, không so stderr của chương trình thường — evidence: CPython 3.15 in `SyntaxWarning: 'return' in a 'finally' block` (PEP 765) cho `finally_propagating.py` — fix: không.
  - [LOW] các ca bỏ khỏi test vì là lỗi Brython khác, không thuộc description: `from sys import no_such_name` cho `ModuleNotFoundError` thay vì `ImportError` (`work/scratch/p/t01_runtime.py` lần đầu) — evidence: `/tmp/cmp/t01_runtime.diff` (log phiên) — fix: không.
- Phần test và solution phải sửa theo: không.
- Counts: HIGH 0, MEDIUM 2, LOW 3
- Next: stage 2 quality-check trên v1 (chưa chạy rollout lại; độ dài rollout pilot 247.547 < 250K vẫn chờ người dùng quyết).
- Reference result:
- Agreement:

### [R1] platform prechecks — v1 (platform version kd79q4bbpdf31pe76hh4n3cfb98kth8s) — 2026-12-10
- Result: PASS (sau một lần FAIL đã sửa; 1 WARNING)
- Inputs: challenge mới `kh756bqj618amgqq467vvpqf918kvk0s` (`shipd problems create`, người dùng yêu cầu push; bỏ qua quality-check local). Local: `local_prechecks.sh` + `static_gate.sh` → `checks/local-2026-12-10.txt` (FAIL language/category là báo nhầm của script; "không checkout được" do clone có worktree; patch apply sạch). Pull về khớp byte cả 5 file.
- Lần 1 — FAIL: `problem_and_tests` / `predictable_test_names` — nguyên văn: "Some new test files use predictable names that an implementer would also pick ... Colliding files: - \"www/tests/exc_ctx_4b9e21/test_exception_context.py\" test file may cause test name collisions". Kèm `test_patch_format` WARNING: "Base mode runs www/tests/exc_ctx_4b9e21/test_brython_suite.py, which is itself a newly added file ... The rubric expects base mode to run existing baseline tests ..." — JSON `checks/checks-view-2026-12-10.json`.
- Sửa: đổi tên `test_exception_context.py` → `test_exception_context_7d3f19.py`, `test_brython_suite.py` → `test_brython_suite_7d3f19.py` trong `test.patch` (bản cũ `work/test.v1-predictable.patch`). Verify lại trong Docker (`work/verify/verify.sh`, image 1b38a2d30d9f, --network none, 3g): base-on-base 26/26 pass; new-on-base 33/33 fail; base-on-sol pass; new-on-sol 33/33 pass ×3.
- Lần 2 — PASS: github_setup PASS, plagiarism_review PASS, problem_and_tests PASS, solution_patch PASS (sequence_length_prediction: "Orion runs on this task are not predicted to fall under 200K tokens."). JSON `checks/checks-view2-2026-12-10.json`.
- Findings:
  - [LOW] Dockerfile WARNING [dependencies_installed]: "No dependency installation step is present in the Dockerfile (no pip, uv, or npm install). Confirm this is intentional ..." — fix: chấp nhận (Brython thuần JS/Python, không có requirements; Dockerfile đã cài CPython 3.15 và kiểm node).
  - [MEDIUM] (từ build v1) bản pilot của Sonnet pass 32/33 test new → nguy cơ quá dễ cho Orion (≤25%) — evidence: entry build v1 — fix: chờ rollout platform; cân nhắc trước khi tốn Scope Gate.
- Counts: HIGH 0, MEDIUM 1, LOW 1
- Next: Scope Gate (4 token) khi người dùng đồng ý.
- Reference result:
- Agreement:

### [R1] Scope Gate — v1 (platform v0, kd79q4bbpdf31pe76hh4n3cfb98kth8s) — 2026-12-10
- Result: PASS — verdict `pass`, confidence `high` (job `nx70phbrctdkb0axa13g843rns8kte3h`). JSON: `checks/scope-gate-2026-12-10.json`.
- Summary (nguyên văn): "The task is distinct from the older submissions and fits Brython’s CPython-compatibility goals. No public solution, capability-level rejection, or removal was confirmed."
- Findings:
  - [MEDIUM] overlap — "distinct [another submission]: partial same-repository overlap in handled-exception state during generator operations, 85/264 discounted subject lines (32.2%); the older task’s generator/coroutine protocol is a different core."
  - [MEDIUM] overlap — "distinct [another submission]: partial same-repository overlap in handler state and active-frame lookup, 88/264 discounted subject lines (33.3%); the older tracing/monitoring engine is independent."
  - [MEDIUM] upstream-ahead — "Upstream `master` is 5 commit(s) ahead of `39de706` and touches 1 file(s) the solution patch also modifies."
- Counts: HIGH 0, MEDIUM 3, LOW 0
- Next: image build (song song, xong 16:10) → TPQ.
- Reference result:
- Agreement:

### [R1] platform quality check: Task Prompt Quality (descriptionQuality) — v1 (platform v0) — 2026-12-10
- Result: FAIL
- Inputs: image build trên platform xong (job `nx7cv22w1snxq2ng8wp68fxdyn8kv0km`, 16:10); TPQ job `nx72kqajpr6a61709739hvbeyn8kt8xb`. JSON: `checks/tpq-2026-12-10.json`.
- Findings:
  - [HIGH] too_prescriptive (major) — quote: "Please fix Brython so that implicit exception chaining and the state of the exception being handled behave identically to CPython."; summary: "The description is too prescriptive — focus on behavior instead of implementation details, and write it like how you would prompt an LLM." — fix: như llgo-c-union (4 lần FAIL với bản gtx, PASS với bản người dùng tự viết): người dùng viết lại bằng tiếng Anh, mở bằng "Fix …", liệt kê ngữ cảnh ở mức nhóm.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: dừng theo yêu cầu người dùng; khi tiếp tục: viết lại description (người dùng tự viết), push, chạy lại TPQ.
- Reference result:
- Agreement:

### [R2] description: 10 vòng viết lại + platform TPQ — 2026-12-10
- Result: FAIL (10/10 vòng FAIL `too_prescriptive`, major)
- Inputs: theo yêu cầu người dùng: mỗi vòng viết lại toàn bộ (không sửa theo câu TPQ trích), push đè version `kd79q4bbpdf31pe76hh4n3cfb98kth8s`, chỉ chạy `descriptionQuality`, dừng khi PASS hoặc sau 10 vòng. Script: scratchpad `tpq_round.sh`. Mỗi bản ở `desc-rounds/r1.md`…`r10.md`, JSON ở `checks/tpq-r1.json`…`tpq-r10.json`. Bản trên platform hiện là r10.
- Các vòng (kiểu viết → câu bị trích):
  - r1 bản người dùng (đã sửa lỗi gõ) → "For example, a function called from within an `except KeyError:` block raises a `ValueError`, and that `ValueError` isn't caught."
  - r2 mở bằng hành vi phải có, ví dụ `int("x")` → "In Brython, an exception raised while another exception is being handled must keep that exception as its `__context__`, the same way CPython does."
  - r3 giọng ngắn gọn, ít liệt kê → "Make Brython chain exceptions the way CPython does."
  - r4 khuôn int128/union (Fix … so that …; would give you; We need; For the user … intact everywhere) → "Fix implicit exception chaining in Brython so that an exception raised while another exception is being handled keeps it as its `__context__`."
  - r5 khuôn llgo, tiếng Việt → gtx (tách câu để gtx không cắt) → "Fix default exception hooking mechanism in Brython."
  - r6 câu mở nêu thứ quan sát được (`__context__`, traceback) → "Fix the `__context__` that Brython gives to exceptions raised inside an exception handler."
  - r7 bỏ danh sách ngữ cảnh như union v6 → câu 2: "For example, `int("x")` called inside an `except KeyError:` block will give you a `ValueError` whose `__context__` is that `KeyError`."
  - r8 giọng người dùng ngôi "I" → "Fix how Brython links exceptions together when one is raised while another is being handled."
  - r9 câu mệnh lệnh cho agent, không ngôi "I/we" → "Make Brython set `__context__` on exceptions the same way CPython 3.15 does."
  - r10 mở ngắn "…does not match CPython. Fix it." → "Exception chaining in Brython does not match CPython."
- Findings:
  - [HIGH] TPQ FAIL 10/10 — evidence: `checks/tpq-r1.json`…`tpq-r10.json` — fix: các bản do orchestrator viết (tiếng Anh trực tiếp hoặc qua gtx) đều bị flag; union chỉ PASS với bản người dùng tự viết. Cần người dùng tự viết bản tiếng Anh.
  - [MEDIUM] câu "`python3.15` … in the environment" và lệnh `brython-run` là thông tin của môi trường task (Dockerfile tự build CPython 3.15.3 và thêm loader `brython-run`), không có sẵn trong repo; cần giữ để test so output công bằng — evidence: `Dockerfile` dòng 12–27, 29–126.
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: người dùng tự viết description; push; chạy TPQ.
- Reference result:
- Agreement:

### [R2] quyết định — bỏ task — 2026-12-10
- Result: DROPPED (người dùng quyết định bỏ task)
- Inputs: trạng thái lúc bỏ: challenge `kh756bqj618amgqq467vvpqf918kvk0s` (version `kd79q4bbpdf31pe76hh4n3cfb98kth8s`) — prechecks PASS, Scope Gate PASS (high), image đã build, TPQ FAIL 10/10 vòng (+ bản r11/r12 push nhưng chưa chạy TPQ). Description cuối: `description.md` = `desc-rounds/r12.md`.
- Findings:
  - [MEDIUM] lý do còn treo khi bỏ: TPQ không qua với các bản do orchestrator viết; bản pilot của Sonnet pass 32/33 test new (nguy cơ quá dễ cho Orion); pilot rollout 247.547 < 250K — evidence: các entry trước trong log này.
- Counts: HIGH 0, MEDIUM 1, LOW 0
- Next: không làm tiếp. Draft trên platform vẫn còn (chưa archive); người dùng tự archive nếu muốn, hoặc dùng lại draft này cho task khác.
- Reference result:
- Agreement:
