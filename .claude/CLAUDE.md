# Project Memory

Instructions here apply to this project and are shared with team members.

## Context

Bố cục repo: `docs/` (tài liệu platform, checklist, ghi chú), `tasks/{draft,accepted,rejected}/<slug>/` (mỗi task một thư mục), `misc/` (dữ liệu và công cụ phụ không phải tài liệu), `REPO-SLOTS.csv` ở gốc (skill `slot-check` dùng). Trong một task: `submission/` là bộ file push lên platform (mọi skill đọc file từ đây), `version/` chứa mọi phiên bản đã đánh số (Dockerfile, description: `vN`; test, solution: `vX.Y.Z` với X = Dockerfile, Y = description), `README.md` là thông tin task. Chi tiết và lệnh `version.sh`: `.claude/skills/_shared/task-layout.md`.

## Workflow

Mỗi task đi qua pipeline theo thứ tự, mỗi stage phải PASS mới sang stage sau:

Quy trình theo docs platform cập nhật ngày 2026-12-09 (`docs/OLYMPUS.md` = trang Creating Challenges, `docs/PROCESS.md` = trang The Process). Platform chạy theo thứ tự: Prechecks → Scope Gate → Build → Quality checks (3 bước) → Agent rollouts → Trial QA → Submit. Không còn FP check riêng, Auto Review hay review của người: submit xong là được chấp nhận và trả tiền ngay, nên mọi thứ phải đúng trước khi submit.

| # | Stage | Ai chạy | PASS khi | Ghi vào log |
|---|---|---|---|---|
| 1 | Task generator (gồm test, solution, Dockerfile và tự kiểm chất lượng) | skill `task-generator` | có repo, commit, `ISSUE.md` (issue do skill tự viết, không lấy từ GitHub, không đăng lên GitHub), title, description (tiếng Việt rồi dịch sang tiếng Anh); repo có license trong danh sách cho phép (không có thì bỏ luôn); repo nằm trong `slots.sh usable` (đọc từ `REPO-SLOTS.csv`: toàn platform ≤ 5/50, kiểm trong 5 ngày, skill `slot-check`); đã tự kiểm R1–R4 và P1–P7 (không có PR open/merged/closed, không bị maintainer từ chối trong issue/Discussions, không trùng task khác); rollout thử ≥ 250K trước khi viết test và solution; có `test.patch`, `solution.patch`, Dockerfile, và tự kiểm (`references/self-check.md`: static gate, chạy base/new trong image `--network none`, review solution và test độc lập có probe và mutant) không còn finding HIGH | mode (A tìm mới / B sinh lại), findings đã xử lý, version mới, file đã đổi, kết quả từng bước tự kiểm |
| 3 | Platform prechecks | skill `platform-push` (kiểm local rồi `shipd problems create/push`, `shipd checks run-prechecks`) | mọi precheck pass (warning không chặn nhưng phải đọc và ghi lại) | từng precheck: PASS/WARN/FAIL, nguyên văn lý do |
| 4 | Scope Gate | skill `platform-push` (`shipd checks run-scope-gate`, `checks wait`, `checks view`) | verdict pass | verdict, nguyên văn lý do. Drop = phải đổi ý tưởng (Mode A), không chỉ viết lại câu chữ |
| 4b | Local rollout | skill `local-rollout` (build image từ Dockerfile, Claude Code + Sonnet trong image, prompt như platform, auto-compact) | sequence length ≥ 500K (không xét pass/fail) | model, sequence length, số lần compact, chi phí, đánh giá (sửa description hay đổi task), thư mục run |
| 5 | Build image | chạy trên platform | build xanh | lỗi build nếu có |
| 6 | Platform quality checks | chạy trên platform | cả 3 bước đều pass: (1) Verify Tests, Verify Solution, Verify Flakiness, Task Prompt Quality; (2) Solution Quality, Reward Hacking; (3) Test Quality | từng check: PASS/FAIL, nguyên văn lý do khi fail, mức độ |
| 7 | Platform agent runs | chạy trên platform | đạt Submission criteria (xem bên dưới) | từng run: model, kết quả, số test pass, tỉ lệ pass, sequence length, đường dẫn thư mục run |
| 8 | FP check (local) | skill `fp-check` | không còn run bị chấm sai mức HIGH: run pass mà không đúng task (wrong pass), hoặc run fail vì test đòi điều task không nói (unfair fail) | entry đầy đủ của skill |
| 9 | Trial QA | chạy trên platform | criterion "Trial QA" xanh, đã review hết mọi rollout | verdict, nguyên văn từng finding, rollout nào bị chấm sai |
| 10 | Submit | người dùng | đã nộp (được chấp nhận ngay) | version id, ngày |

Submission criteria (stage 7), chỉ tính run unhinted trên đúng version và đúng line-up agent hiện tại:
- Ít nhất 4 run hoàn thành trên **mỗi** model Orion và Vega. Nova không bắt buộc.
- Orion giải ≤25% số run của nó. Vega giải bao nhiêu cũng được.
- Orion hoặc Vega giải ít nhất 1 run.
- Mọi run Orion giải được phải có sequence length ≥256K. Nếu Orion không giải run nào thì run Orion ngắn nhất phải ≥256K. Tiền thưởng tăng theo sequence length trung bình của các run Orion giải được, từ 256K đến 768K.
- Không có ngưỡng số dòng code.

Chi phí Trial QA: 30 token cho tối đa 12 rollout, thêm 5 token cho mỗi rollout sau đó. Thêm rollout thì Trial QA chỉ review phần mới; sửa task thì mọi kết quả đều stale. Không có nút Contest: check hay run sai thì sửa theo report rồi chạy lại (chỉ admin mới override được).

Quy tắc chạy:
- Không bắt đầu stage sau khi stage trước chưa PASS và còn mới. Stage 7 tốn nhiều nhất, nên chỉ chạy khi stage 1 đến 6 đã PASS trên đúng version hiện tại. Bắt đầu bằng quick check (1 run) trước khi chạy full batch, và chỉ chạy một batch mỗi lần.
- **Fail ở bất kỳ stage nào thì ghi entry (Result FAIL, findings có mức độ và bằng chứng) rồi quay về stage 1.** Task generator đọc log, tự quyết Mode A (task bị reject, tìm repo/issue mới) hay Mode B (sinh lại description, test và solution theo findings), rồi ghi entry stage 1 của vòng mới (Round + 1).
- Sau khi sinh lại, mọi stage từ 3 trở đi chạy lại từ đầu trên version mới; không dùng lại kết quả PASS cũ, vì mọi chỉnh sửa làm kết quả cũ hết hiệu lực.
- Mỗi version của task có **một image duy nhất**, như platform (build một lần, dùng cho mọi check và mọi rollout). Mọi skill chạy code (task-generator khi tự kiểm, fp-check, local-rollout) lấy image qua `.claude/skills/_shared/task_image.sh`: tag `olympus-task-<slug>:<key>`, key tính từ commit, Dockerfile và base image; Dockerfile đổi thì tự build image mới và xoá image cũ. Entry stage 1 (tự kiểm), 4b và 8 ghi tag và image id (lấy từ `image.json`); nếu image id khác với stage trước thì kết quả stage trước hết hiệu lực.
- Không còn stage quality check riêng (gộp vào stage 1 từ 2026-12-14; số stage giữ nguyên để khớp log cũ, nơi stage 2 là entry `quality-check`). Task generator tự sửa test và solution theo findings (ví dụ bỏ một nhóm tính năng thì bỏ luôn test và solution tương ứng) rồi tự kiểm lại.

## Check log

- Mỗi task có một file log riêng, đặt trong thư mục của task: `<thư-mục-task>/CHECK-LOG.md` (ví dụ `tasks/draft/gopy-func-values/CHECK-LOG.md`). Không gộp nhiều task vào một file. Chưa có file thì tạo theo `.claude/skills/_shared/check-log.md`.
- **Mọi stage đều ghi log**, kể cả stage do người hoặc platform chạy, và kể cả lượt bị bỏ dở (ghi rõ phần chưa chạy). Mỗi lượt là một entry ở cuối mục "Entries" kèm một dòng trong bảng tóm tắt; entry có Round (vòng), tên stage, version, Result (PASS / FAIL / PARTIAL), Next (sang stage nào hoặc quay về task generator vì lý do gì). Agent chạy skill hoặc stage nào thì agent đó ghi entry; stage do người chạy thì agent ghi hộ từ kết quả người dùng đưa.
- Mỗi finding có đúng một mức độ HIGH / MEDIUM / LOW và một dòng bằng chứng (lệnh, file:dòng, probe id, câu trích hoặc nguyên văn từ platform). Không ghi finding không có bằng chứng. Với kết quả platform, quy đổi mức độ của platform sang HIGH/MEDIUM/LOW và giữ nguyên văn gốc trong phần bằng chứng.
- Không sửa entry cũ. Chỉ điền hai dòng `Reference result` và `Agreement` (và cột "Đối chiếu" trong bảng) khi có kết quả độc lập để đối chiếu: stage 6 đối chiếu phần tự kiểm của stage 1, stage 9 (Trial QA) đối chiếu stage 8.
- Khi đối chiếu, gắn từng finding là: match / skill-only (báo nhầm) / reference-only (skill bỏ sót). Các mục skill-only và reference-only là đầu vào để cải thiện skill; cuối mỗi đợt, ghi lại mẫu lỗi lặp lại vào cuối file log của task.
- Stage và kết quả platform của từng task chỉ ghi trong `CHECK-LOG.md` của task đó. Bài học rút ra cho nhiều task thì đưa vào `docs/lessons/` và reference của skill tương ứng (task-generator mô phỏng các check của platform nên reference của nó dẫn kết quả platform làm bằng chứng).
