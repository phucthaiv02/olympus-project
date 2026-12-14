---
name: task-generator
description: Tạo trọn một task lập trình từ một repo GitHub thật - chọn repo và ý tưởng, tự viết issue (ISSUE.md, không lấy từ GitHub), description (viết tiếng Việt rồi dịch sang tiếng Anh), Dockerfile, test.patch kèm test.sh, solution.patch - rồi tự kiểm như các check của platform (static gate, chạy base/new trong image, review solution và test độc lập có probe và mutant). Không có bước quality check riêng. Chỉ tìm repo và ý tưởng mới khi task trước bị reject; còn lại thì sinh lại description, test và solution theo findings. Dùng khi người dùng nói "tạo task", "generate task", "tìm repo", "tạo issue", "nghĩ ý tưởng task", "viết description", "viết test", "viết solution", "task bị reject", "sửa task theo lỗi", "quality check", "check chất lượng", "verify tests/solution", "flaky", "test có fair không", "task đã sẵn sàng chưa", hoặc muốn kiểm tra một repo hay ý tưởng có hợp lệ không - kể cả khi không nói "generate".
---

# Task generator

Kết quả: một task sẵn sàng cho `platform-push`, gồm repo, commit được pin, `ISSUE.md`, description, Dockerfile, `test.patch` (có `test.sh`), `solution.patch`, `task.json`, và kết quả tự kiểm PASS trên đúng các file đó. Skill vừa viết vừa tự kiểm, nên mọi thứ platform sẽ bắt phải được bắt ở đây.

Nói chuyện với người dùng bằng ngôn ngữ của họ. Description viết bằng tiếng Việt trước, rồi dịch sang tiếng Anh.

## Task tốt

Người giải chỉ có repo và description. Một task tốt phải:
- **khó**: model mạnh nhất giải khoảng ≤ 1/4 số run, và có ít nhất một run giải được;
- **dài vì phải thử sai**: bản cài đặt hợp lý đầu tiên vẫn sai khi chạy, và chỉ lộ ra khi build, chạy rồi so với một oracle ngoài repo (xem P1–P4 trong `references/idea.md`);
- **một mục đích**, cắt ngang ≥ 3 tầng, không có mẫu sẵn để chép;
- **công bằng hai chiều**: mọi assertion có câu trong description biện minh, và mọi câu có test;
- **mới**: chưa ai làm, repo còn slot;
- **offline và tất định**.

## Mode

- **A**, tìm repo hoặc ý tưởng mới: khi chưa có task, hoặc khi task bị reject (trùng, đã có lời giải công khai, repo không hợp lệ, run quá ngắn).
- **B**, sinh lại theo findings: giữ repo, commit và ý tưởng; mỗi finding thành một thay đổi ở description, test hoặc solution, rồi tự kiểm lại từ đầu.

Có task rồi thì đọc `CHECK-LOG.md` trước. Xử lý mọi HIGH và MEDIUM; không đưa lại thứ vòng trước đã bỏ.

## Các bước

| # | Bước | Đọc | Ra |
|---|---|---|---|
| 1 | Chọn repo và ý tưởng, kiểm trùng, qua cổng (Mode A) | `references/idea.md` | `ISSUE.md`, `TASK.md` |
| 2 | Description pilot, Dockerfile đầy đủ, `task.json` | `references/description.md`, `references/dockerfile.md` | description v1, Dockerfile v1 |
| 3 | Rollout thử (skill `local-rollout`) | mục bên dưới | dưới 250K thì dừng, về Mode A |
| 4 | Test | `references/tests.md`, `references/languages.md` | `test.patch` |
| 5 | Solution | `references/solution.md` | `solution.patch` |
| 6 | Hoàn thiện description theo bảng câu ↔ test | `references/description.md` | description bản cuối |
| 7 | Tự kiểm | `references/self-check.md` | PASS, hoặc quay lại bước 4–6 |
| 8 | Lưu version, ghi log | mục "Output" | `submission/` |

Việc máy móc (kiểm repo, slot, trùng, static gate, verify) chạy bằng script. Việc cần đọc code (tìm ý tưởng, kiểm trùng theo code, hai review ở bước 7) giao cho subagent `model: "opus"` (hoặc `"sonnet"` khi người dùng muốn tiết kiệm). Gửi kèm repo, SHA, đường dẫn clone và image, và yêu cầu trả về đúng phần kết quả.

Ở bước 6 chỉ sửa những gì bảng câu ↔ test đòi. Đổi description hoặc Dockerfile thì rollout thử không còn dùng làm stage 4b được nữa.

## Rollout thử

Chạy ngay sau bước 2, trước khi viết test và solution, vì rollout chỉ cần description, Dockerfile và bản clone. Bước này bắt buộc, kể cả khi giao việc dựng task cho subagent: subagent phải dừng sau rollout thử và báo kết quả.

1. Chạy `local-rollout` với `--model "sonnet[1m]"`, mỗi lần một rollout; repo nặng thì tăng `ROLLOUT_MEMORY`.
2. Đọc `evaluation.md` và `workspace.diff`: agent có bị đỏ nhiều vòng không, và nó sửa những file nào.
3. Quyết định: < 250K thì bỏ ý tưởng; 250K–500K thì Mode B, đào sâu đúng chỗ agent làm đúng ngay lần đầu, rồi chạy lại; ≥ 500K thì sang bước 4.
4. Ghi entry `local rollout (thử trước)` vào log. Giữ `workspace.diff`: bước 7 chấm nó bằng test mới.

## Output

Trong `tasks/draft/<slug>/` (bố cục và lệnh `version.sh`: `../_shared/task-layout.md`):
- `ISSUE.md`; `desc-vi/description_vi.md` (bản cũ giữ thành `desc-vi/description_vi.vN.md`);
- các phiên bản lưu bằng `version.sh save`: Dockerfile và description `vN`, test và solution `vX.Y.Z`. Tự kiểm PASS thì `version.sh stage` đưa bộ đó vào `submission/`;
- `submission/task.json` dùng mã viết thường (`go`, `python`, `feature_request`, `bugfix`); `README.md` của task;
- `TASK.md`: repo, SHA đủ 40 ký tự, slot và ngày kiểm, bảng kiểm trùng, các tầng phải sửa, ma trận test, bảng câu ↔ test, số benchmark, rủi ro, và từng finding đã xử lý;
- probe, mutant và output review trong `checks/` của task;
- entry `CHECK-LOG.md` theo `references/severity-and-log.md`.

Sau đó báo người dùng các file nằm ở đâu, kết quả tự kiểm, và bước tiếp theo: `platform-push` (prechecks, Scope Gate), rồi rollout local nếu cần, rồi quality checks và rollout trên platform. Findings ở bất kỳ stage nào đưa task quay lại đây. Khi platform bắt được điều mà bước tự kiểm bỏ sót, rút nó thành quy tắc chung rồi đưa vào reference tương ứng.
