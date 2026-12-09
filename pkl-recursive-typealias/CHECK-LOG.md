# Check log — pkl-recursive-typealias

Task: apple/pkl @ a094178eea (Java), issue tự viết (`ISSUE.md`). Thư mục task: `pkl-recursive-typealias/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | 1 task-generator (Mode A) | 2026-12-10 | v1 (local) | PASS | 0 | 0 | 0 | — |
| R1 | 2 quality-check (rút gọn: static gate + local prechecks + verify 2 lần) | 2026-12-10 | v1 (local) | PARTIAL | 0 | 2 | 2 | chờ platform |
| R1 | 3 platform prechecks | 2026-12-10 | v1 (platform v0) | PASS (similar_idea 0.847) | 0 | 1 | 1 | |
| R1 | 4b local rollout (pilot) | 2026-12-10 | v1 (platform v0) | FAIL (78K) | 2 | 0 | 0 | |

## Entries

### [R1] task-generator — v1 (local) — 2026-12-10
- Result: PASS
- Mode: A (task mới; ý tưởng do orchestrator chọn sau bước scout: apple/pkl, type alias đệ quy có chặn, issue #268)
- Inputs: `ISSUE.md`, `description_vi.md` → `description.md` (gtx qua `make_description.py`, bản thô ở `desc-vi/description.gtx-raw.md`, các chỗ sửa tay ghi trong `TASK.md`), `TASK.md`, `task.json`
- Run: `REPO-SLOTS.csv` (apple/pkl 3/50, mine 0/12, kiểm 2026-12-09; `slots.sh need apple/pkl` không in gì); kiểm tra trùng 1–8 chạy lại 2026-12-10 (bảng trong `TASK.md`): `gh pr list -R apple/pkl --state all --search` với "cyclic typealias", "recursive typealias", "recursive type", "typealias recursion", "recursive type alias" → không PR nào làm tính năng; issue chỉ #268 (OPEN, milestone Pkl 0.34.0); `gh search code cyclicTypeAlias` → repo Pkl duy nhất là apple/pkl; branch của 20 fork mới push nhất → không liên quan.
- Findings: không có (vòng đầu)
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Phần test/solution: viết mới (`test.sh`, `RecursiveTypeAlias5d8b2cTest.kt`; snippet `cyclicTypeAlias1/2` đổi sang vòng không chặn vì vòng qua `List`/`Set`/`Map` nay hợp lệ; solution sửa `TypeNode.java`, `UnresolvedTypeNode.java`, `TypeAliasNode.java`, `VmTypeAlias.java`, `VmType.java`, `VmLocalContext.java`)
- Ghi chú: description 306 từ, 14 mệnh đề (danh sách trong `TASK.md`). Rollout thử trước khi viết test (mục "Rollout thử" của skill) không chạy: orchestrator yêu cầu dựng đủ v1 trong một lượt.
- Next: stage 2 (quality-check)
- Reference result:
- Agreement:

### [R1] quality-check (rút gọn) — v1 (local) — 2026-12-10 04:45
- Result: PARTIAL (chạy: static gate, local prechecks, verify base/new có và không có solution với `--network none`, user không phải root; chưa chạy: review đầy đủ check 4–7 bằng probe/mutant)
- Inputs: `description.md` (306 từ), `test.patch` (test.sh 100755, `RecursiveTypeAlias5d8b2cTest.kt` 20 test, sửa snippet `cyclicTypeAlias1/2`), `solution.patch` (6 file pkl-core, +278/−90), `Dockerfile`
- Image: `olympus-task-pkl-recursive-typealias:01466721d6ff`, id `sha256:b53d8267f5ae…` (`image.json`). Image **không** dựng bằng `docker build`: hai lần BuildKit build làm sập VM Docker Desktop dùng chung (02:42, 03:03), nên dựng bằng `docker run --memory 2500m` + `docker commit` với đúng các bước của Dockerfile (`work/build_image_manual.sh`, `work/build_stage2.sh`) rồi gắn tag theo key của `task_image.sh`.
- Run: `verify.sh pkl-recursive-typealias --repeat 1` → `checks/verify-2026-12-10-0429/`: tests-only base exit 0 (1788 test, 0 fail, 3 skip), new exit 1 (20/20 fail, đều "Type alias definitions must not be cyclic."); with solution base exit 0 (0 fail, 3 skip, không thêm skip), new exit 0 (20/20 pass). Lặp lại lần 2 (`checks/verify-2026-12-10-0444/`): kết quả giống hệt, 0 flaky. Lượt đầu (`verify-2026-12-10-0415`) bắt được 5 test vòng không chặn đã pass ở base → ghép mỗi test với bản có chặn tương ứng rồi chạy lại. `static_gate.sh`: không FAIL. `local_prechecks.sh`: chỉ 2 FAIL language/category viết thường (lỗi script đã biết).
- Findings:
  - [MEDIUM] check 4 — test.patch sửa test có sẵn `cyclicTypeAlias1/2` (vòng qua `List`/`Set`/`Map` nay hợp lệ nên output cũ sai) — evidence: `static_gate.sh` "WARN test.patch modifies an existing file" — fix: giữ, vì hành vi cũ bị đảo có chủ đích; input đổi sang vòng không chặn và output lỗi giữ nguyên dạng (chạy trong base, pass cả trước và sau solution). Reviewer có thể hỏi.
  - [MEDIUM] check 6 — solution chưa làm cho export schema (`PType.Alias`, `Evaluator.evaluateSchema`), `VmReference` và codegen chạy được với alias đệ quy (`VmType.AliasType.export()` vẫn đệ quy vô hạn qua `TypeAlias.export()`) — evidence: `solution.patch` chỉ sửa `getAliasedType()`/`equals`/`hashCode`/`reify` — fix: description không hứa các phần này; nếu Trial QA/Solution Quality bắt thì thêm export lười hoặc nêu rõ phạm vi.
  - [LOW] check 5 — ranh giới "type argument của alias generic" (`typealias Box<T> = Listing<T>; typealias A = Box<A>`) không nêu và không test; reference báo cyclic — evidence: `UnresolvedTypeNode.Parameterized` chỉ tăng độ sâu ở nhánh class — fix: để nguyên (không test), hoặc nêu rõ nếu run bị chấm sai.
  - [LOW] check 7 — description còn câu "For example, `typealias A = String|A`, ..." dạng liệt kê; rủi ro `ai_generated` thấp-trung bình — evidence: `description.md` đoạn cuối — fix: theo dõi kết quả Task Prompt Quality.
- Counts: HIGH 0, MEDIUM 2, LOW 2
- Next: stage 3 (platform-push: prechecks + Scope Gate). Theo skill task-generator nên chạy rollout local trước khi tốn token platform.
- Reference result:
- Agreement:

### [R1] stage 3 Platform prechecks — v1 (platform v0) — 2026-12-10
- Result: PASS
- Inputs: challenge `kh7eqtaektqh82m3wytkve7g3d8kr8zp`; `checks/prechecks-2026-12-10.json`, `checks/checks-view-2026-12-10.json`; 5 file pull về khớp byte với local.
- Findings:
  - [MEDIUM] Plagiarism Review (dedup) xếp `similar_idea` 0.847 với một task khác — evidence: llm_dedup "similar_idea 0.847 ['Recursive alias such as typealias Json = Null|Boolean|Number|String|Listing<Json>|Mapping<String, Json> is accepted rather than raising 'Type alias definitions must not be cyclic.'' …]"; plagiarism_review vẫn PASS. Rủi ro Scope Gate drop (tiền lệ goawk).
  - [LOW] sequence_length_prediction chỉ PASS ở mức 200K — evidence: "Orion runs on this task are not predicted to fall under 200K tokens."
- Counts: HIGH 0, MEDIUM 1, LOW 1
- Next: rollout local thử (pilot) trước khi tốn 4 token Scope Gate, vì similar_idea cao.

### [R1] stage 4b Local rollout (pilot, trước Scope Gate) — v1 (platform v0) — 2026-12-10
- Result: FAIL
- Inputs: model `sonnet[1m]` (Claude Code 2.1.340), image `olympus-task-pkl-recursive-typealias:01466721d6ff` (b53d8267f5ae), run `pkl-recursive-typealias/rollouts/20261210-050044/` (`evaluation.md`).
- Số liệu: sequence length 78.211 (ngưỡng 500.000), cửa sổ [78211], 0 compact, 23 request, 8 phút, $0,60.
- Findings:
  - [HIGH] quá ngắn — 16% ngưỡng — evidence: `summary.txt` "KẾT QUẢ: FAIL"; `analysis.md` SHORT.
  - [HIGH] agent giải bằng một bộ đếm độ sâu type-argument trong VmContext rồi tự dừng sau một lần chạy full test xanh — evidence: `analysis.md` STOPPED_EARLY; lời cuối "Recursive type aliases now work as you described, and the full `pkl-core` test suite passes."
- Counts: HIGH 2, MEDIUM 0, LOW 0
- Next: quay về task-generator, Mode A. Không chạy Scope Gate (đỡ 4 token).
- Reference result:
- Agreement:
