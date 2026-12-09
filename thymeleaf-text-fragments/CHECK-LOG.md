# Check log — thymeleaf-text-fragments

Task: thymeleaf/thymeleaf @ b721edd426 (Java), issue tự viết (`ISSUE.md`). Thư mục task: `thymeleaf-text-fragments/`. Log này nằm trong thư mục task và chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A) | 2026-12-09 | v1 | PASS | 0 | 0 | 0 | |
| R1 | quality-check (nhẹ: local_prechecks, static_gate, verify) | 2026-12-09 | v1 | PARTIAL | 0 | 1 | 3 | |
| R1 | platform prechecks | 2026-12-09 | v1 / kd732j5… | PASS (1 WARNING) | 0 | 1 | 0 | |
| R1 | Scope Gate | 2026-12-09 | v1 / kd732j5… | PASS | 0 | 0 | 1 | |
| R1 | stage 4b local rollout | 2026-12-09 | v1 (platform v0) | FAIL | 1 | 1 | 0 | |

## Entries

### [R1] task-generator — v1 — 2026-12-09
- Result: PASS
- Mode: A (task mới; ý tưởng và repo do người dùng chọn từ nghiên cứu trước)
- Inputs: repo thymeleaf/thymeleaf (Apache-2.0), commit `b721edd42673cf87b41a32362d47655428831da4` (3.1-master); slot 5/50 toàn platform, 0/12 của mình, kiểm 2026-12-09 (`slots.sh usable`; `slots.sh need` không in repo)
- Run: viết `ISSUE.md`, `description_vi.md` → `description.md` (**dịch tay**, không dùng `make_description.py`, theo chỉ thị người dùng 2026-12-09), `TASK.md` (bảng kiểm trùng 8 bước, `checks/dup_search-2026-12-09.txt`); tự kiểm R1–R4, P1–P7: không có PR/issue/discussion trùng, không bị maintainer từ chối, tránh vùng #1125–#1132 (#1126 về chữ ký fragment, không đụng)
- Findings: (vòng đầu, chưa có finding nào để xử lý)
- Version mới: v1 — title "Fragment selection in TEXT, JAVASCRIPT and CSS templates", description 315 từ (+8 từ title), ≈14 mệnh đề
- File đã đổi: ISSUE.md, description_vi.md, description.md, TASK.md, task.json; test.patch + solution.patch + Dockerfile viết cùng vòng
- Next: chạy quality check (người dùng chọn chỉ chạy check nhẹ trước: local_prechecks, static_gate, verify)
- Reference result:
- Agreement:

### [R1] quality-check (chỉ check nhẹ) — v1 — 2026-12-09
- Result: PARTIAL (người dùng quyết định hoãn full `quality-check`; chưa chạy check 4–7: review fairness, prompt↔tests, solution completeness, prompt clean)
- Inputs: description.md (315 từ + 8 từ title), test.patch (test.sh + TextualFragmentsTest + 22 .thtest + sửa include43), solution.patch (3 file), Dockerfile; sha256 trong `checks/local-2026-12-09.txt`
- Run: `local_prechecks.sh` (`checks/local_prechecks-2026-12-09.txt`), `static_gate.sh` (`checks/static_gate-2026-12-09.txt`), `verify.sh --repeat 2` qua bản sao `work/verify.sh` (MSYS_NO_PATHCONV + `cygpath -w` cho volume, clone với core.autocrlf=false; không sửa file skill) → `checks/verify-2026-12-09.txt`, artifacts `checks/verify-2026-12-09-1312/`. Thêm 2 mutant tay: khớp tiền tố (`startsWith(selector)`) → textfrag04 KO; bỏ processor th:fragment TEXT → textfrag07 KO.
- Kết quả verify: build PASS; base không solution 1232/1232 pass; new không solution 0/84 pass; base có solution 0 fail; new có solution 84/84; base/new tách rời; 0 tên trùng; 0 flaky (2 lần lặp mỗi ca); base ≈ 7 phút.
- Findings:
  - [LOW] local_prechecks — FAIL `language 'java'` / `category 'feature_request'` — evidence: `checks/local_prechecks-2026-12-09.txt` — fix: không sửa; CLI shipd v0.4.3 chỉ nhận mã chữ thường (thông tin từ task khác), script còn kiểm nhãn cũ. Platform precheck sau đó PASS category_alignment.
  - [MEDIUM] static_gate — test.patch sửa test có sẵn `attrprocessors/include/include43.thtest` (bỏ `%EXCEPTION_MESSAGE_PATTERN ... Template\ selectors\ cannot\ be\ specified`) — evidence: `checks/static_gate-2026-12-09.txt` WARN — fix: giữ; test này ghim đúng hạn chế mà task gỡ bỏ, vẫn giữ `%EXCEPTION TemplateProcessingException` nên pass cả base lẫn solution. Không sửa thì solution làm fail include43, và vì `isAllOK` dồn trạng thái nên 10 class engine fail theo (đã thấy ở lần chạy base đầu, 1754 s).
  - [LOW] static_gate — đường dẫn test mới không có hash ngẫu nhiên — evidence: WARN ×24 — fix: không sửa; đặt trong package riêng `textualfragments`, platform precheck "Test file names don't collide" PASS.
  - [LOW] Dockerfile — local regex báo `mvn ... tests/...` là "chạy test trong RUN" (khớp nhầm đường dẫn `tests/`) — evidence: lần chạy local_prechecks đầu — fix: đã đổi sang `-pl :thymeleaf-tests-core` và phase `process-test-classes`; lần chạy sau PASS.
- Counts: HIGH 0, MEDIUM 1, LOW 3
- Next: platform prechecks (stage 3). Full quality-check (check 4–7) vẫn nợ, phải chạy trước stage 5–7.
- Reference result:
- Agreement:

### [R1] platform-prechecks — v1 (version kd732j5me9jr26zkk1f8fdwk4h8ksx43) — 2026-12-09
- Result: PASS (1 WARNING, không chặn)
- Inputs: challenge `kh7f44exp5vrjy3jpn2kw8g8f98kskmp` tạo bằng `shipd problems create -d . --json`; `shipd problems pull` về so 5 file: giống hệt. Mọi file patch đụng tới là i/lf, patch không có `\r`.
- Run: `shipd checks run-prechecks --json` → `checks/prechecks-2026-12-09.json`; chi tiết `checks/checks-view-after-prechecks-2026-12-09.json`
- Kết quả: GitHub Repository PASS; Problem Description & Tests WARNING; Plagiarism Review PASS; Dockerfile PASS ("No errors or warnings."); Solution Patch PASS. Trong Problem Description & Tests: word count 323/1000 PASS, description_formatting PASS, category_alignment PASS (feature_request), description_technical PASS, test file names PASS.
- Findings:
  - [MEDIUM] Test patch sanity — no_irrelevant_changes warning — evidence (nguyên văn): "WARNING (no_irrelevant_changes): The patch modifies the existing baseline test resource tests/thymeleaf-tests-core/src/test/resources/templateengine/attrprocessors/include/include43.thtest by deleting the line \"%EXCEPTION_MESSAGE_PATTERN (.*?)Template\\ selectors\\ cannot\\ be\\ specified(.*?)\". This removes an exception-message assertion from an existing test that is not related to the new TextualFragmentsTest class or the test.sh logic. It should be confirmed as intentional and related to the problem." — fix: cố ý (xem entry quality-check); có thể bị Test Quality hỏi lại ở stage 6.
- Counts: HIGH 0, MEDIUM 1, LOW 0
- Next: Scope Gate (stage 4)
- Reference result:
- Agreement:

### [R1] scope-gate — v1 (version kd732j5me9jr26zkk1f8fdwk4h8ksx43) — 2026-12-09
- Result: PASS
- Inputs: challenge `kh7f44exp5vrjy3jpn2kw8g8f98kskmp`, prechecks PASS cùng version
- Run: `shipd checks run-scope-gate` (job `nx77wz8abmfykr215rhsdvxj0h8ks8dt`, ≈240 s), `checks wait`, `checks view --json` → `checks/scope-gate-2026-12-09.json`
- Verdict: pass, confidence med. Summary (nguyên văn): "Textual fragment selection is a distinct, on-scope extension; no disqualifying upstream implementation, removal, or rejection was found."
- Reasoning (trích nguyên văn): "each of the seven same-repo candidates has summed N=0 of 126 discounted subject-authored non-blank lines (0%; ...)" ... "For upstream, GitHub searches for fragment, textual fragment, text fragment, TEXT fragment, and selector terms found no implementation of named TEXT/JAVASCRIPT/CSS fragment selection" ... "The base's explicit prohibition on textual selectors describes its present limitation, not a maintainer's won't-have."
- Findings:
  - [LOW] overlap — nguyên văn: "distinct [another submission]: both concern fragments, but the older task's slot/content projection does not supply textual fragment selection (0 of 126 discounted subject lines, 0%)." (platform severity Low) — evidence: `checks/scope-gate-2026-12-09.json` .scopeGate.current.output.findings[0] — fix: không cần
- Counts: HIGH 0, MEDIUM 0, LOW 1
- Next: dừng theo chỉ thị (không push gì thêm, không mở editor web). Bước sau: full `quality-check` (check 4–7 đang nợ) rồi `local-rollout` (cần ≥500K) trước khi build image / chạy check trên platform.
- Reference result:
- Agreement:

### [R1] stage 4b local rollout — v1 (platform v0) — 2026-12-09
- Result: FAIL
- Model: sonnet[1m]; sequence length 80508 (ngưỡng 500000); cửa sổ [80508]; compact 0; 29 request; 31 phút; chi phí 0.60 USD.
- Run: rollout.sh (bản snapshot trong scratchpad: HEAD + sửa đường dẫn Windows + clone autocrlf=false, vì skill gốc bị sửa giữa lúc chạy làm lượt đầu crash) → `rollouts/20261209-142823/` (summary.txt, seqlen.json, analysis.md, evaluation.md).
- Findings:
  - [HIGH] Run quá ngắn và agent làm đủ phạm vi — evidence: seqlen.json sequenceLength 80508; analysis.md "STOPPED_EARLY"; workspace.diff sửa đúng 3 file main của solution.patch + include43.thtest.
  - [MEDIUM] Đường tắt từ code có sẵn: phần chọn fragment của markup (resolver tham chiếu markup) làm mẫu cho handler text — evidence: diễn tiến calls 4–9 đọc rồi sửa từ call 10 (34%).
- Counts: HIGH 1, MEDIUM 1, LOW 0
- Next: quay về task-generator Mode A (< 250K; xem rollouts/20261209-142823/evaluation.md). Không build/quality checks trên platform.
- Reference result:
- Agreement:
