---
name: task-generator
description: Tạo trọn một task lập trình từ một repo GitHub thật - chọn repo và ý tưởng, tự viết issue (ISSUE.md, không lấy từ GitHub), description (viết tiếng Việt rồi dịch sang tiếng Anh), Dockerfile, test.patch kèm test.sh, solution.patch - rồi tự kiểm như các check của platform (static gate, chạy base/new trong image, review solution và test độc lập có probe và mutant) để task qua mọi check ngay lần đầu. Không còn bước quality check riêng. Chỉ tìm repo và ý tưởng mới khi task trước bị reject (trùng, đã có người làm, bị maintainer từ chối, repo không hợp lệ, quá nhỏ, run quá ngắn); còn lại thì sinh lại description, test và solution theo findings. Dùng khi người dùng nói "tạo task", "generate task", "tìm repo", "tạo issue", "nghĩ ý tưởng task", "viết description", "viết lại description", "viết test", "viết solution", "task bị reject", "sửa task theo lỗi", "quality check", "check chất lượng", "verify tests/solution", "flaky", "test có fair không", "solution có đủ không", "task đã sẵn sàng chưa", hoặc muốn kiểm tra một repo hay ý tưởng có hợp lệ không - kể cả khi không nói "generate".
---

# Task generator

Kết quả: một task đầy đủ, sẵn sàng cho `platform-push`, gồm:
- repo, commit được pin và `ISSUE.md`;
- description, Dockerfile, `test.patch` (gồm `test.sh`), `solution.patch` và `task.json`;
- kết quả tự kiểm PASS trên đúng các file đó.

Skill này vừa viết vừa tự kiểm. Không có stage review riêng, nên mọi thứ platform sẽ bắt phải được bắt ở đây.

Nói chuyện với người dùng bằng ngôn ngữ của họ. Description viết bằng tiếng Việt trước, rồi dịch sang tiếng Anh.

## Task tốt là gì

Người giải chỉ có repo và description. Một task tốt phải:
- **khó**: Orion giải nhiều nhất khoảng 1/4 số run, nhưng phải có model giải được ít nhất một lần;
- **run dài vì phải thử sai nhiều vòng** (≥ 256K cho Orion, ≥ 500K khi rollout local). Agent dừng ngay khi test tự viết của nó xanh, nên run chỉ dài khi bản cài đặt hợp lý đầu tiên vẫn **sai khi chạy**. Agent chỉ phát hiện ra bằng cách build, chạy, đọc kết quả sai rồi sửa, lặp nhiều lần. Đây là yếu tố quyết định; xem P1–P4 trong `references/idea.md`;
- **phạm vi rộng theo kiến trúc**: thay đổi cắt ngang ≥ 3 tầng hoặc hệ con, và không có mẫu sẵn để chép;
- **một mục đích**: không gộp phần không liên quan, không nhồi việc thừa cho dài;
- **công bằng**: mọi hành vi test kiểm đều được nêu trong description hoặc suy ra được từ quy ước của repo, và mọi câu của description đều có test;
- **mới và hợp repo**: chưa ai làm, chưa bị từ chối, repo còn slot;
- **test được offline**, không phụ thuộc thời gian hay ngẫu nhiên.

## Chọn mode

| Tình huống | Mode |
|---|---|
| chưa có task | A |
| task bị reject: trùng, đã có người làm, bị từ chối, repo không hợp lệ, run < 250K, hoặc quá nhỏ mà không có hướng làm sâu hơn | A, với repo hoặc ý tưởng khác |
| task có findings nhưng ý tưởng vẫn giữ được | B |

Nếu task đã có, đọc `CHECK-LOG.md` của task trước. Xử lý mọi finding HIGH và cả MEDIUM, trừ khi nó mâu thuẫn với một finding chặt hơn. Không đưa lại thứ vòng trước đã bỏ. Không chắc một finding có phải là reject hay không thì chọn B và nói lý do.

## Các bước

Mỗi bước có reference riêng; đọc reference trước khi làm bước đó. Thứ tự đi từ rẻ đến đắt: ý tưởng hỏng phải chết trước khi tốn công viết test và solution.

| # | Bước | Reference | Ra |
|---|---|---|---|
| 1 | Chọn repo, ý tưởng, kiểm trùng, cổng G1–G18 (Mode A) | `references/idea.md` | `ISSUE.md`, `TASK.md` |
| 2 | Description pilot, Dockerfile đầy đủ, `task.json` | `references/description.md`, `references/dockerfile.md` | description v1, Dockerfile v1 |
| 3 | Rollout thử (mục bên dưới) | skill `local-rollout` | run + `evaluation.md`; < 250K thì dừng |
| 4 | Test: ma trận đường × trục, rồi test và `test.sh` | `references/tests.md`, `references/languages.md` | `test.patch` |
| 5 | Solution | `references/solution.md` | `solution.patch` |
| 6 | Hoàn thiện description: bảng câu ↔ test, đoạn loại trừ nếu cần | `references/description.md` | description bản cuối |
| 7 | Tự kiểm (6 bước) | `references/self-check.md` | PASS, hoặc quay lại bước 4–6 |
| 8 | Lưu version, ghi log, báo người dùng | mục "Output" | `submission/` |

**Phân công.** Việc máy móc (danh sách repo, kiểm repo, kiểm slot, tìm trùng, static gate, verify) chạy bằng script. Việc cần đọc code giao cho subagent (công cụ Agent) với `model: "opus"`, hoặc `"sonnet"` khi người dùng muốn tiết kiệm:
- đọc repo tìm ý tưởng và viết `ISSUE.md`;
- kiểm trùng số 1 và số 4;
- **review solution và review test ở bước 7**: mỗi review là một subagent độc lập, không thấy cách đọc của mình (brief ở `references/self-check.md`).

Gửi cho subagent: repo, SHA, đường dẫn clone và image, việc cần làm, và yêu cầu trả về đúng phần kết quả.

**Ở bước 4–5, viết theo những gì platform đã bắt**, không viết rồi chờ review: ma trận phủ cả lớp ngay từ đầu, mutant cho từng ô, benchmark cho code không dùng tính năng, build trong image sau mỗi lần sửa. Các lỗi này đã tốn 6 vòng Test Quality và 4–9 vòng Solution Quality ở các task trước (`docs/lessons/2026-12-14-*.md`).

**Ở bước 6**, mọi câu thêm hay sửa làm rollout thử ở bước 3 không còn dùng làm stage 4b được nữa. Chỉ sửa những gì bảng câu ↔ test đòi: thêm từ khoá cho API mà test gọi, nói rõ quy ước có hai hướng, đoạn loại trừ cuối bài. Không viết lại giọng văn của bản đã qua rollout.

## Rollout thử trước khi viết test và solution

Rollout local chỉ cần `task.json`, `description.md`, Dockerfile và bản clone. Nó không dùng test hay solution và không cần platform. Vì vậy chạy nó **ngay sau bước 2**. Bước này bắt buộc, kể cả khi giao việc dựng task cho subagent: brief của subagent phải dừng sau rollout thử và báo kết quả. Đêm 2026-12-10 có 6 task được dựng đủ test và solution, tốn 20 token Scope Gate rồi mới biết là quá ngắn.

1. Dockerfile phải **đầy đủ** như bản sẽ nộp (`references/dockerfile.md`).
2. Chạy skill `local-rollout` (`--model "sonnet[1m]"`), viết `evaluation.md`. Đọc `workspace.diff` để biết agent sửa những file nào, vì `analysis.md` đếm thiếu các file sửa bằng shell.
   - Mỗi lần chỉ chạy một rollout (Docker VM khoảng 8 GB). Repo nặng như llgo cần `ROLLOUT_MEMORY=6g`.
   - Trước khi chạy, xem `docker stats --no-stream`. Docker Desktop sập giữa run thì run không hợp lệ (PARTIAL); mở lại Docker Desktop rồi chạy lại.
   - Sequence length đứng yên > 20 phút trong khi CPU cao là kẹt tài nguyên: báo người dùng và đề xuất huỷ.
3. Đọc `evaluation.md` theo G10: agent có bị test đỏ nhiều vòng không? Bản đầu tiên của agent đã xanh thì đào sâu description cũng không cứu được.
4. Quyết định:
   - < 250K: bỏ ý tưởng (Mode A), không viết test hay solution;
   - 250K–500K: Mode B, đào sâu theo `evaluation.md`, rồi chạy lại pilot;
   - ≥ 500K: sang bước 4.
5. Ghi entry `local rollout (thử trước)` vào `CHECK-LOG.md`. Nếu sau đó description và Dockerfile không đổi thì kết quả này dùng được làm stage 4b; đổi một trong hai thì chạy lại.
6. Giữ `workspace.diff` của run: ở bước 7 nó được chấm bằng test mới để đo độ dễ và tìm test lỏng.

## Mode B: sinh lại theo findings

Giữ nguyên repo, commit và ý tưởng cốt lõi; chuyển mỗi finding thành một thay đổi ở description, test hoặc solution, rồi chạy lại **bước 7 từ đầu**. Nếu phạm vi đổi thì sửa cả `ISSUE.md` và giữ bản cũ thành `ISSUE.vN.md`.

| Finding | Cách sửa |
|---|---|
| TPQ `too_prescriptive` / `ai_generated` | viết lại theo khuôn đã PASS (`description.md`, mục "Giọng văn"); FAIL 2 lần với bản máy viết thì nhờ người dùng tự viết |
| quá nhiều yêu cầu | bỏ hẳn một nhóm (cả test và solution), hoặc gộp các hành vi thành một quy tắc |
| chỉ cách làm, nêu tên chi tiết nội bộ | viết lại thành hành vi cuối |
| Solution Quality | sửa đúng lỗi rồi tìm các lỗi anh em của nó: mọi nhánh, cache và caller cùng lời hứa (`solution.md`); hiệu năng thì benchmark lại |
| Test Quality: lối tắt qua được mọi test | thêm test cho **cả lớp** của ô bị báo, kèm mutant (`tests.md` mục 1–2) |
| test kiểm điều không được nêu, hoặc run fail oan | nêu thành một quy tắc chung nếu nó thuộc về yêu cầu; không thì bỏ test (cả code reference tương ứng) |
| run pass nhưng sai hành vi, hoặc một quy tắc còn mơ hồ | nêu rõ quy tắc, thường bằng cách mở rộng một câu đã có, rồi thêm test |
| description hứa nhiều hơn test | thu hẹp lại |
| Verify / prechecks FAIL | sửa harness theo `tests.md` mục 5–6; thêm trường hợp đó vào static gate nếu kiểm máy được |
| quá dễ, hoặc run 250K–500K | đào sâu chính thay đổi đó theo `evaluation.md`: thêm một trường hợp mà bản cài đặt hiện tại của agent sẽ sai khi chạy (G10) |
| run < 250K | Mode A |
| quá khó | loại trừ khả năng có câu mơ hồ trước; rồi bỏ quy tắc hiếm nhất, hoặc nêu quy tắc khó nhất rõ hơn |

## Output

Trong `tasks/draft/<slug>/` (slug kebab-case; bố cục và lệnh `version.sh` ở `../_shared/task-layout.md`):
- `ISSUE.md`; `desc-vi/description_vi.md` (bản cũ giữ thành `desc-vi/description_vi.vN.md`, N trùng số phiên bản tiếng Anh);
- các phiên bản lưu bằng `version.sh save`: description và Dockerfile `vN`; test và solution `vX.Y.Z` (X = Dockerfile, Y = description). Sau khi tự kiểm PASS thì `version.sh stage` đưa bộ đã kiểm vào `submission/`;
- `submission/task.json` với mã viết thường (`"language": "go"`, `"category": "feature_request"` hoặc `"bugfix"`); `README.md` (repo, commit, ngôn ngữ, category, trạng thái, Challenge ID khi có);
- `TASK.md`: URL repo, SHA đủ 40 ký tự, slot lúc chọn và ngày kiểm, title, bảng kiểm trùng, các tầng phải sửa, ma trận đường × trục của test, bảng câu ↔ test, số benchmark, rủi ro, và (khi sinh lại) từng finding cùng thay đổi đã làm;
- probe, mutant và output review lưu trong `checks/` của task, không để ở scratchpad;
- entry trong `CHECK-LOG.md` theo `references/severity-and-log.md`.

Sau đó báo người dùng các file nằm ở đâu, kết quả tự kiểm, và bước tiếp theo.

## Sau khi tự kiểm PASS

1. Skill `platform-push`: kiểm local, push, prechecks rồi Scope Gate.
2. Rollout local (stage 4b) nếu rollout thử không còn dùng được (description hoặc Dockerfile đã đổi).
3. Build image và quality checks trên platform, rồi rollout trên platform.

Findings từ bất kỳ stage nào đưa task quay lại đây (Mode A hoặc B). Khi platform bắt được điều mà bước tự kiểm bỏ sót, ghi nó vào cuối `CHECK-LOG.md` của task như một mẫu lỗi lặp lại, rồi cập nhật reference tương ứng của skill này.
