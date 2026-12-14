---
name: platform-push
description: Đẩy một task đã xong v1 (description, Dockerfile, test.patch, solution.patch) lên platform Olympus bằng CLI shipd, rồi chạy prechecks và Scope Gate. Trước khi push luôn kiểm ở local (local_prechecks.sh, static gate, verify base/new). Dùng khi người dùng nói "push lên platform", "đẩy task lên", "chạy prechecks", "chạy scope gate", "tạo draft trên platform", "upload task", hoặc sau khi một task vừa hoàn thiện v1.
---

# Platform push

Mọi bước đều là lệnh script hoặc CLI `shipd` (`npm install -g @shipd-ai/cli`), không cần đọc code. Chạy trong thư mục task. Bộ file push nằm ở `<task-dir>/submission/`; bố cục và cách đánh số phiên bản: `../_shared/task-layout.md`.

## 0. Điều kiện trước khi push

- Thư mục task có `TASK.md`, `description.md` (tiếng Anh), `Dockerfile`, `test.patch` (gồm cả `test.sh`) và `solution.patch`.
- Entry mới nhất của `task-generator` trong `CHECK-LOG.md` có phần tự kiểm PASS (không còn HIGH), và được chạy trên đúng các file hiện tại. Nếu sau lần đó có file nào bị sửa, chạy lại bước tự kiểm của `task-generator` (`references/self-check.md`).

## 1. Tạo `task.json`

Lấy thông tin từ `TASK.md`:

```json
{
  "title": "<title>",
  "language": "<python|typescript|javascript|go|rust|cpp|java>",
  "category": "<feature_request|bugfix|refactor>",
  "githubRepoUrl": "https://github.com/owner/repo",
  "githubCommitHash": "<40 ký tự>",
  "testOutputMode": "junit_xml"
}
```

Không ghi `githubIssueUrl`, vì issue là `ISSUE.md` ở local. CLI chỉ đọc đúng các tên file `task.json`, `description.md`, `Dockerfile`, `test.patch`, `solution.patch`; các file khác trong thư mục bị bỏ qua. Các file này nằm trong `<task-dir>/submission/` (chọn bằng `version.sh stage`), và `task.json` cũng ở đó.

## 2. Kiểm ở local (phải PASS hết)

```bash
P=.claude/skills/platform-push/scripts; Q=.claude/skills/task-generator/scripts
bash $P/local_prechecks.sh <task-dir> <clone-tại-commit> [--existing]   # thêm --existing nếu task đã có Challenge ID
bash $Q/static_gate.sh <task-dir>
bash $Q/verify.sh <task-dir> --repeat 3                                  # base pass / new fail; có solution thì cả hai pass
```

- `local_prechecks.sh` mô phỏng prechecks của platform:
  - `task.json` hợp lệ, và repo còn slot (task mới thì thiếu slot là FAIL);
  - description dưới 1.000 từ tính cả title, không có URL, danh sách, code block hay chữ lộ quest;
  - patch dưới 6 MB, có `test.sh` với hai mode `base`/`new` và `--output_path`, không có cờ fail-fast, không cài đặt hay tải gì qua mạng;
  - hai patch không sửa chung file, và không có tên lộ quest;
  - Dockerfile dùng base image olympus, `WORKDIR /app`, kết thúc bằng `CMD ["/bin/bash"]`, không chạy test;
  - hai patch apply sạch tại commit.
- Có FAIL thì sửa rồi chạy lại cả ba lệnh. Không push khi còn FAIL. WARN thì đọc và ghi lý do chấp nhận vào log.
- Lưu output vào `checks/local-<YYYY-MM-DD>.txt`, kèm `sha256sum` của 5 file trong `submission/` và các phiên bản ghi trong `submission/README.md`, để chứng minh nội dung push đúng là nội dung đã kiểm.

## 3. Đăng nhập

Chạy `shipd whoami`. Nếu chưa đăng nhập, dừng lại và nhờ người dùng tự chạy `! shipd login` (token là của họ: không tự nhập, không đọc file credentials).

## 4. Push

- Nếu `TASK.md` chưa có Challenge ID: `shipd problems create -d <task-dir>/submission --json`. Ghi `Challenge ID` và URL `https://shipd.ai/quests/olympus/challenges/<id>` vào `TASK.md`.
- Nếu đã có: `shipd problems push <id> -d <task-dir>/submission --json`. Nếu bị từ chối vì version đã khóa, báo người dùng và dừng. Push xong chạy `bash .claude/skills/_shared/version.sh pushed <task-dir> <platform-version-id>`.
- Kiểm tra lại nội dung trên platform: `shipd problems pull <id> -d <thư-mục-tạm>`, rồi `diff` 5 file với `submission/`. Phải giống hệt nhau.

## 5. Prechecks

```bash
shipd checks run-prechecks <id> --json > checks/prechecks-<YYYY-MM-DD>.json
```

- **FAIL:** ghi entry stage "Platform prechecks" (FAIL, nguyên văn lý do) vào `CHECK-LOG.md`. Thêm lỗi đó vào `local_prechecks.sh` nếu script có thể bắt được, rồi quay về sửa. Không chạy Scope Gate.
- **WARN:** đọc từng cảnh báo và ghi vào log; warning không chặn.

## 6. Scope Gate (tốn 4 token)

Chỉ chạy khi prechecks vừa PASS trên đúng version này.

```bash
shipd checks run-scope-gate <id>
shipd checks wait <id> --timeout 60
shipd checks view <id> --json > checks/scope-gate-<YYYY-MM-DD>.json
```

- **pass:** xong bước này. Bước tiếp theo (không thuộc skill này) là skill `local-rollout`, (ngưỡng ở skill đó). Pass thì mới `shipd image build <id>` và chạy quality checks trên platform.
- **drop:** ý tưởng phải làm lại từ đầu. Ghi entry FAIL kèm nguyên văn lý do và findings, rồi quay về `task-generator` Mode A.

## 7. Ghi log và báo cáo

Thêm hai entry vào `CHECK-LOG.md` ("Platform prechecks" và "Scope Gate"), gồm:
- version;
- Result;
- nguyên văn kết quả;
- Next.

Báo người dùng:
- Challenge ID và URL;
- kết quả kiểm local;
- kết quả prechecks và verdict của Scope Gate;
- số token đã dùng.
