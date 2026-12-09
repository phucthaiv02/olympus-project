# Check log — fastjsonschema-unevaluated

Task: horejsek/python-fastjsonschema @ 4109bd87ed (Python), issue tự viết (`ISSUE.md`). Thư mục task: `fastjsonschema-unevaluated/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | 1 task-generator (Mode A) | 2026-12-09 | v1 (local) | PASS | 0 | 0 | 0 | — |
| R1 | 2 local checks (nhẹ, chưa chạy quality-check đầy đủ) | 2026-12-09 | v1 (local) | PARTIAL | 0 | 0 | 2 | — |
| R1 | 3 platform prechecks | 2026-12-09 | v1 (platform v0) | PASS | 0 | 0 | 3 | — |
| R1 | 4 Scope Gate | 2026-12-09 | v1 (platform v0) | FAIL (drop) | 1 | 0 | 0 | — |

## Entries

### [R1] task-generator — v1 — 2026-12-09
- Result: PASS
- Mode: A (task mới; repo và ý tưởng do người dùng chọn sau vòng research).
- Inputs: repo horejsek/python-fastjsonschema @ `4109bd87ed42de30ed22d601310560e6dee84a76`, slot 0/50 (của mình 0/12, `slots.sh usable` 2026-12-09; `slots.sh need` không in repo).
- Run: kiểm lại upstream 2026-12-09 (`gh pr list --state all --limit 30`, `gh search prs unevaluated`, `gh search issues unevaluated`): không có PR mới về unevaluated*/draft 2019 annotation. Viết `ISSUE.md`, `description_vi.md`, `description.md`, `TASK.md` (bảng trùng 8 bước), `task.json`.
- Description: viết tiếng Việt rồi **dịch tay** sang tiếng Anh theo chỉ thị của người dùng ngày 2026-12-09 (không dùng `make_description.py`). 291 từ tính cả title, ~13 mệnh đề, 3 đoạn, không URL/list/code block.
- Findings: không có (vòng đầu).
- Rủi ro ghi nhận: fork công khai vEpiphyte/python-fastjsonschema#1 cài đặt cùng tính năng (chưa đọc, không chép) → Scope Gate có thể đánh publicly-solved; `$ref` cạnh keyword khác vẫn bị ghi đè (giới hạn có sẵn, 4 test case suite bị bỏ); PR #254 đang mở sửa vùng anyOf/oneOf.
- Test/solution: viết mới (v1): `test.sh`, `tests/test_unevaluated_e41b7d.py` (20 test), `tests/json_schema/test_draft2019_unevaluated_e41b7d.py` (43 test case suite ở new, 16 ở base), sửa comment trong ignore list của `tests/json_schema/test_draft2019.py`; solution ở `fastjsonschema/draft2019.py`, `fastjsonschema/generator.py`, `CHANGELOG.txt`.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: stage 2 (theo quyết định của người dùng: chỉ kiểm nhẹ local, quality-check đầy đủ để sau).
- Reference result:
- Agreement:

### [R1] local checks (stage 2, bản nhẹ) — v1 — 2026-12-09 12:40
- Result: PARTIAL — theo quyết định của người dùng chỉ chạy kiểm nhẹ ở local; skill `quality-check` đầy đủ (check 4–7: fairness, prompt/test khớp, solution đầy đủ, prompt sạch) **chưa chạy**, để sau.
- Inputs: `description.md` (291 từ tính cả title), `test.patch`, `solution.patch`, `Dockerfile`, `task.json`; sha256 trong `checks/local-2026-12-09.txt`.
- Run:
  - `local_prechecks.sh <task> <clone tuyệt đối>`: mọi mục PASS (lượt đầu FAIL 2 mục: regex "pytest" trên dòng `RUN pip install` → tách package xuống dòng riêng như Dockerfile của jedi/myst; clone truyền bằng đường dẫn tương đối → dùng đường dẫn tuyệt đối).
  - `static_gate.sh`: PASS, 2 WARN (xem findings).
  - `verify.sh --repeat 2`: chạy bằng bản sao `work/verify-win.sh` (chỉ đổi `-v` sang `cygpath -w` và clone với `core.autocrlf=false`, vì Git Bash trên Windows làm hỏng `-v "$OUT:/out"` và CRLF làm `git apply` fail). Kết quả `checks/verify-2026-12-09.txt`: build PASS; base không solution 7718 test, 0 fail; new không solution 63/63 fail (2 lượt); base có solution 0 fail; new có solution 63/63 pass; base/new tách rời; 0 flaky. Artifacts `checks/verify-2026-12-09-1208/`.
  - Thêm (venv local): PYTHONHASHSEED 0–3 cho 79 test mới/suite: đều pass; từng unit test chạy riêng: pass. Mutant (`work/mutate.py`): anyOf short-circuit → 3 fail; không gom riêng nhánh thử → 2 fail; `$ref` không trả annotation → 3 fail; không cộng unevaluated lồng cho cha → 1 fail; `not` có đóng góp → tương đương (nhánh not chỉ cộng khi pass, mà khi đó schema đã invalid).
  - Hiệu năng: code sinh cho 1.622 schema của suite (không có unevaluated*) giống hệt base (md5, `work/gen-*.json`); FHIR schema 126 MB code: sinh 18.2s base / 17.6s solution, cùng độ dài.
- Findings:
  - [LOW] static gate — test.patch sửa file test có sẵn `tests/json_schema/test_draft2019.py` — evidence: `checks/local-2026-12-09.txt` WARN "test.patch modifies an existing file" — fix: chấp nhận: chỉ chuyển 2 file unevaluated*.json xuống một comment mới trong ignore list (vẫn xfail như cũ), để file này thuộc test patch và bản sửa của agent không làm hỏng base.
  - [LOW] static gate — `test_draft2019.py` không có hậu tố hash — evidence: WARN "new test path without a random hash suffix" — fix: không cần, đây là file có sẵn của repo.
- Counts: HIGH 0, MEDIUM 0, LOW 2
- Next: stage 3 platform prechecks (người dùng cho phép push khi kiểm nhẹ pass); quality-check đầy đủ vẫn còn nợ trước stage 6.
- Reference result:
- Agreement:

### [R1] platform prechecks — v1 (platform v0, challenge kh75qkem4vm5fgpq9mhr73m04x8ks6d7) — 2026-12-09 12:50
- Result: PASS (1 WARNING, không chặn)
- Inputs: challenge `kh75qkem4vm5fgpq9mhr73m04x8ks6d7`. `problems pull` về `work/pulled/`: description.md, Dockerfile, test.patch, solution.patch giống hệt bản local (cmp).
- Run: `shipd problems create -d <task> --json` trả "Server Error" 2 lần (Request ID 214799c07c6b1e79, e3668a4e5d8d301b), `problems list` xác nhận không tạo gì. Tạo bằng `--title` → id trên; `problems push -d` cũng Server Error. Đẩy từng field: chỉ `--language=Python` và `--category=Feature Request` lỗi; CLI v0.4.3 nhận mã `python` / `feature_request`. Đã đổi `task.json` local theo mã đó (skill platform-push còn ghi "Python"/"Feature Request": cần sửa skill). Sau đó `shipd checks run-prechecks --json` → `checks/prechecks-2026-12-09.json`, chi tiết ở `checks/checks-view-after-prechecks-2026-12-09.json`.
- Kết quả từng precheck: GitHub Repository PASS; Problem Description & Tests PASS; Plagiarism Review PASS; Dockerfile WARNING; Solution Patch PASS.
- Findings:
  - [LOW] Dockerfile — clone submodule qua mạng khi build context thiếu — evidence: "[repository_setup] WARNING: The RUN step fetches the external repository https://github.com/json-schema-org/JSON-Schema-Test-Suite.git via 'git clone -q ...' inside 'if [ ! -f JSON-Schema-Test-Suite/tests/draft2019-09/unevaluatedProperties.json ]' when the submodule is missing from the build context. Fix: ensure the submodule is initialized before docker build (git submodule update --init) so it is copied with COPY . ., and remove the network clone fallback." — fix: giữ nguyên (chưa biết build context của platform có submodule không; fallback chỉ chạy khi thiếu, commit được pin). Xem lại khi build image ở stage 5.
  - [LOW] Dockerfile — `--no-deps` — evidence: "[dependencies_installed] WARNING: The line 'RUN pip install --no-cache-dir --no-deps -e .' skips the project's declared dependencies because of --no-deps" — fix: không cần, fastjsonschema không có dependency runtime (setup.py chỉ có extras `devel`).
  - [LOW] Dockerfile — editable install — evidence: "[dependencies_installed] WARNING (Python build guidance): The line 'RUN pip install --no-cache-dir --no-deps -e .' is an explicit project build/install command (pip install -e .). Fix: remove it unless an editable install is required" — fix: giữ, check `editable_install_guidance` của chính platform PASS ("Project is installed editably — agent edits to /app are live everywhere").
- Ghi chú rủi ro (không phải finding của precheck): Plagiarism Review "distinct" nhưng liệt kê 4 submission cũ hơn (`isOlder: true`, similarity 0.74–0.80) có tóm tắt là cùng tính năng trên cùng repo ("Adds unevaluatedProperties and unevaluatedItems support for draft 2019-09 in the Python code generator ..."). Rủi ro Scope Gate đánh trùng.
- Counts: HIGH 0, MEDIUM 0, LOW 3
- Next: stage 4 Scope Gate.
- Reference result:
- Agreement:

### [R1] Scope Gate — v1 (platform v0, challenge kh75qkem4vm5fgpq9mhr73m04x8ks6d7) — 2026-12-09 13:00
- Result: FAIL — verdict `drop`, confidence `high` (job `nx702sha7e0b7m2zesa3arxaw98ks9je`, 213 s). JSON đầy đủ: `checks/scope-gate-2026-12-09.json`.
- Summary (nguyên văn): "An open PR in a fork of this very repository already contains working draft-2019-09 implementations of both unevaluated keywords and their annotation tracking."
- Findings:
  - [HIGH] Scope Gate — publicly-solved: PR mở trên fork vEpiphyte/python-fastjsonschema#1 cài đặt cả hai keyword — evidence: category "publicly-solved", severity "Blocker", claim "The target-repository fork's open PR https://github.com/vEpiphyte/python-fastjsonschema/pull/1 publicly implements both draft-2019-09 unevaluated keywords; its code covers at least 43 of the hidden NEW mode's 63 graded tests."; whyItMatters "The PR implements annotation-producing property/item keywords and passing-branch scope isolation, reference propagation, and the final leftover validation. Its 43 official-suite cases alone exceed the half-tests exclusivity threshold; merge status and the remaining bespoke compatibility work do not restore exclusivity."; loadBearingCheck "Read fastjsonschema/draft04.py, draft2019.py, draft06.py, draft07.py and generator.py at PR head 647f4e26f8d72bd4efd6c3cda1c7c8a72fa4e75c; fork's draft2019 test file runs both official unevaluated fixture files." — fix: không sửa được bằng câu chữ; đổi ý tưởng (Mode A). Rủi ro này đã ghi trong TASK.md từ stage 1 (bảng trùng, dòng 7).
- Ghi chú: Scope Gate coi 4 submission cũ mà Plagiarism Review liệt kê là "distinct" (codebase khác, 0% dòng solution trùng); lý do drop chỉ là fork công khai. Fork của chính repo được tính là cùng codebase; PR chưa merge vẫn tính.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: quay về task-generator Mode A (repo/ý tưởng khác). Không chọn lại ý tưởng có bản cài đặt công khai trên fork của chính repo; khi kiểm trùng bước 7 phải coi PR mở trên fork là chặn, không chỉ là rủi ro.
- Reference result:
- Agreement:
