# Check log — networknt-draft3

Task: networknt/json-schema-validator @ 11e95d5f92 (Java), thư mục task: `networknt-draft3/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A) | 2026-12-09 | v1 | PASS | 0 | 1 | 1 | |
| R1 | stage 2 local checks (rút gọn) | 2026-12-09 | v1 | PARTIAL | 0 | 0 | 2 | |
| R1 | stage 3 platform prechecks | 2026-12-09 | v1 (platform v0) | PASS | 0 | 0 | 0 | |
| R1 | stage 4 Scope Gate | 2026-12-09 | v1 (platform v0) | PASS | 0 | 0 | 0 | |
| R1 | sửa môi trường sau Scope Gate (CRLF) | 2026-12-09 | v1.1 (platform v0) | PARTIAL | 1 | 0 | 0 | |
| R1 | stage 4b local rollout | 2026-12-09 | v1.1 | FAIL | 1 | 1 | 1 | |

## Entries

### [R1] task-generator (Mode A) — v1 — 2026-12-09
- Result: PASS
- Inputs: repo networknt/json-schema-validator @ 11e95d5f920d910da86f8a79cd2d5e3b0b543df0 (ý tưởng và repo do người dùng chọn sau vòng research), slot 3/50 (của mình 0/12, kiểm 2026-12-09, `slots.sh need` không in repo).
- Run: viết `ISSUE.md`, `description_vi.md` → `description.md` (dịch tay theo chỉ thị người dùng 2026-12-09, không dùng `make_description.py`), `TASK.md` (bảng kiểm tra trùng 8 bước, chạy lại `dup_search.sh` và `gh pr list --state open`), `task.json`; viết solution và test (test.patch, solution.patch, Dockerfile).
- Findings:
  - [LOW] description — IRI `http://json-schema.org/draft-03/schema#` không ghi nguyên văn được vì precheck cấm URL — evidence: `local_prechecks.sh` lần 1 "FAIL description có URL" — fix: mô tả là IRI meta-schema Draft 3 trên json-schema.org (`draft-03/schema#`) cùng dạng id Draft 4.
  - [MEDIUM] độ khó — phần lớn suite draft3 pass ngay khi có dialect sao từ Draft 4 (lần chạy đầu: 537/549 case pass, chỉ fail host-name/time/lookbehind) — evidence: `JsonSchemaTestSuiteTest` thử với solution sớm — fix: chưa làm; để rollout quyết định.
- Counts: HIGH 0, MEDIUM 1, LOW 1
- Phần test/solution: test giữ 1 case loại trừ (lookbehind, regex JDK), sửa 2 test có sẵn do thay đổi hành vi hợp lệ (xem TASK.md mục Test).
- Next: stage 2 (local checks theo lựa chọn của người dùng).
- Reference result:
- Agreement:

### [R1] stage 2 local checks (rút gọn) — v1 — 2026-12-09
- Result: PARTIAL (chỉ chạy các check nhẹ theo quyết định của người dùng; skill `quality-check` đầy đủ — review fairness/prompt-test alignment/solution completeness — CHƯA chạy, hoãn theo quyết định của người dùng)
- Inputs: task.json, description.md, Dockerfile, test.patch, solution.patch (sha256 ở cuối `checks/local-prechecks-2026-12-09.txt`).
- Run: `local_prechecks.sh`, `static_gate.sh` → `checks/local-prechecks-2026-12-09.txt`; `verify.sh --repeat 2 --new-pkg Draft3` → `checks/verify-2026-12-09.txt` + `checks/verify-2026-12-09-1304/`. Chạy bằng bản sao `work/verify-win.sh` (đường dẫn volume dạng Windows, `core.autocrlf=false`), không sửa file skill; 4 lần chạy hỏng vì môi trường Git Bash giữ lại ở `checks/verify-2026-12-09-attempt*.txt`.
- Kết quả verify (exit=0): docker build PASS; base không solution 11372 test, 0 fail, 47 skip; new không solution 0/554 pass; base có solution 0 fail; new có solution 554/554 pass; base/new rời nhau; 0 duplicate; flakiness 0/11372, 0/554, 0/11378, 0/554 qua 2 lần lặp.
- Sửa trong lượt này: test.sh bỏ identity hash (`DefaultNodeReader@77e5c765`) khỏi tên test vì đổi mỗi lần chạy (lần đầu 92 tên base biến mất sau khi áp solution); sau khi sửa 0 tên base biến mất, 6 tên mới là `UniqueItemsApplicabilityTest ... DRAFT_3` (thêm hợp lệ). task.json đổi sang `"language": "java"`, `"category": "feature_request"` vì CLI shipd 0.4.3 từ chối giá trị viết hoa.
- Findings:
  - [LOW] local_prechecks.sh — báo FAIL với `java`/`feature_request` dù đây là mã CLI chấp nhận — evidence: "FAIL  language 'java' không thuộc Python/TypeScript/JavaScript/Go/Rust/C++/Java" — fix: bỏ qua (script cũ hơn CLI); platform precheck PASS.
  - [LOW] static_gate — tên file test không có hash, sửa 3 file test có sẵn — evidence: "WARN  test.patch modifies an existing file" — fix: không cần; sửa có lý do (Draft 3 không có not/oneOf; draft-03 nay được nhận diện), precheck `predictable_test_names` PASS.
- Counts: HIGH 0, MEDIUM 0, LOW 2
- Next: stage 3 platform prechecks.
- Reference result:
- Agreement:

### [R1] stage 3 platform prechecks — v1 (platform version kd732afyn7jwh42ehxvsm0ph218ks1b7) — 2026-12-09
- Result: PASS
- Inputs: `shipd problems create -d . --json` → challenge `kh70p73ewxzgghs9qzkwssa9r58krjwb`; pull lại, 5 file giống hệt local.
- Run: `shipd checks run-prechecks kh70p73ewxzgghs9qzkwssa9r58krjwb --json` → `checks/prechecks-2026-12-09.json`; chi tiết `checks/view-after-prechecks-2026-12-09.json`.
- Từng precheck: GitHub Repository PASS ("Repository networknt/json-schema-validator meets all compliance requirements"); Problem Description & Tests PASS (description_word_count "Word count: 273/1000", utf8_validation, valid_test_patch, description_formatting, category_alignment, description_technical, predictable_test_names, plagiarism, test_patch_format, sequence_length_prediction "Orion runs on this task are not predicted to fall under 200K tokens."); Plagiarism Review PASS; Dockerfile PASS; Solution Patch PASS. Không có WARN.
- Findings: không có.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: stage 4 Scope Gate.
- Reference result:
- Agreement:

### [R1] stage 4 Scope Gate — v1 (platform v0) — 2026-12-09
- Result: PASS
- Inputs: job `nx78enwgwmf61a6b5qptzsx1918krsvv`, confidence "med", promptVersion 17, 56 lệnh gh.
- Run: `shipd checks run-scope-gate`, `checks wait`, `checks view --json` → `checks/scope-gate-2026-12-09.json`.
- Verdict: pass. Summary nguyên văn: "Keep the task: no corpus part-source, public implementation, maintainer rejection, removal, or repo-goal conflict was established."
- Reasoning nguyên văn: "I adopt the pairwise distinct rulings: their recorded 0/301 shared authored non-blank lines (0%) agree with the stated 487-line subject total after deducting 141 lines of published meta-schema, 30 repeated license-header lines, and 15 pre-existing license-header lines. The three candidates with common filenames contribute no corresponding Draft 3 implementation; the other seven contribute no shared authored block. Across the slate there is neither a major part-source nor a recurring implementation kit, so union coverage is also 0/301 and leaves the Draft 3 dialect and legacy validators to build. The prior 0.744 similarity to [another submission] has not fallen; its Python OpenAPI work is not a source for this Java dialect. I checked the histories of all touched production paths, including the new Draft3, disallow, extends, divisibleBy, and bundled meta-schema paths, searched issues and PRs for Draft 3, draft-03, dialect, and legacy-schema terms, and checked the repository's other active branch trees. I found no working same-repo Draft 3 implementation, capability-level rejection, or removal. The Python Draft3Validator mentioned by the repository's vendored test-suite helper is a test-only reference to another codebase, not code on the graded Java path or a demonstrated transplant; it supplies no counted coverage. The README describes a JSON Schema validator with extensible dialects, so adding an older standard dialect is consistent with the repository's purpose."
- Kiểm thêm trước Scope Gate: 32 fork push sau 2026-06-01, không branch nào có tên draft/v3/dialect; `gh search code` cho DRAFT_3/draft-03 trong code Java không ra kết quả.
- Findings: không có.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: dừng theo chỉ thị (stage 4b local rollout / stage 5+ chưa được phép chạy).
- Reference result:
- Agreement:

### [R1] sửa môi trường sau Scope Gate: patch mất CR — v1.1 (platform v0) — 2026-12-09
- Result: PARTIAL (đã sửa và push; prechecks và Scope Gate chưa chạy lại theo quyết định của người dùng, nên trên platform đang stale)
- Diễn biến: `lastDraftEditedAt` 2026-12-09T06:27:33Z, sau khi Scope Gate xong (06:24:51Z); `checks view` báo mọi precheck `stale: true`, Scope Gate `staleReason: "content"`. Agent khẳng định không push gì sau Scope Gate (chỉ `checks wait`/`checks view`). Khả năng cao trình soạn thảo web tự lưu khi trang challenge được mở.
- Findings:
  - [HIGH] solution.patch trên platform mất toàn bộ `\r` — evidence: bản pull lúc tạo 38726 byte, 158 dòng `\r\n` (sha 14cb91ea…); bản pull sau 06:27Z 38568 byte, 0 dòng `\r\n` (sha 82eb2ca2…); repo có 243 file `i/crlf` (`git ls-files --eol`), trong đó SpecificationVersionRange.java, DialectId.java, Dialects.java; `git apply --check` bản platform: "error: patch failed: src/main/java/com/networknt/schema/SpecificationVersionRange.java:8". Push lại bản gốc bằng `--solution-patch-file` không khôi phục được (pull vẫn ra bản mất CR). — fix: Dockerfile thêm `RUN git config --system apply.ignoreWhitespace change`; kiểm local: `git apply --check --ignore-whitespace` bản mất CR → OK. Lấy bản trên platform làm `solution.patch` chuẩn (bản cũ giữ ở `solution.patch.v1-crlf`).
- Run: `shipd problems push kh70p73ewxzgghs9qzkwssa9r58krjwb --dockerfile-file Dockerfile`; pull lại: 5 file giống hệt local; hash ở `checks/sha256-after-crlf-fix-2026-12-09.txt`.
- Chưa chạy: verify.sh với Dockerfile mới (image sẽ được build và kiểm khi chạy local rollout), prechecks, Scope Gate.
- Counts: HIGH 1 (đã sửa), MEDIUM 0, LOW 0
- Next: stage 4b local rollout (Sonnet, ngưỡng 500K). Trước khi build image / quality checks trên platform phải chạy lại prechecks + Scope Gate trên nội dung hiện tại.
- Reference result:
- Agreement:

### [R1] stage 4b local rollout — v1.1 (platform v0) — 2026-12-09
- Result: FAIL
- Model: sonnet[1m]; sequence length 125852 (ngưỡng 500000); cửa sổ [125852]; compact 0; 34 request; 10 phút; chi phí 1.09 USD.
- Run: `bash .claude/skills/local-rollout/scripts/rollout.sh networknt-draft3 networknt-draft3/json-schema-validator --model "sonnet[1m]"` → `rollouts/20261209-134618/` (summary.txt, seqlen.json, analysis.md, evaluation.md).
- Findings:
  - [HIGH] Run quá ngắn, agent tự dừng sau khi làm gần đủ phạm vi — evidence: seqlen.json sequenceLength 125852; analysis.md "STOPPED_EARLY"; bỏ nhiễu CRLF, agent sửa 20 file main, trùng 18/20 file của solution.patch, suite draft3 vendored pass ("the full test suite passes (about 11,900 tests, including the vendored Draft 3 test suite)").
  - [MEDIUM] Đường tắt từ code có sẵn: dialect Draft 4 (`Dialect.builder`, `KeywordType`/`SpecificationVersionRange`) chép gần nguyên, cộng suite `src/test/suite/tests/draft3` có sẵn để tự kiểm — evidence: diễn tiến calls 5–12 đọc Draft4/Dialects/KeywordType, sửa từ call 14 (41%).
  - [LOW] Nhiễu môi trường rollout local: workspace.diff 1112 file vì clone Windows autocrlf → working tree CRLF trong container — evidence: diffstat LICENSE/README/pom.xml đổi toàn file; đã sửa rollout.sh (`git clone -c core.autocrlf=false`). Không ảnh hưởng platform.
- Counts: HIGH 1, MEDIUM 1, LOW 1
- Next: quay về task-generator Mode A (< 250K và có đường tắt; xem rollouts/20261209-134618/evaluation.md). Không chạy build/quality checks trên platform cho challenge kh70p73ewxzgghs9qzkwssa9r58krjwb.
- Reference result:
- Agreement:
