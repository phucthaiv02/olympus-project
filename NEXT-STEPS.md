# Việc cần làm tiếp (cập nhật 2026-12-09)

## Trạng thái các task

| Task | Challenge | Trạng thái | Việc tiếp theo |
|---|---|---|---|
| bramble-defer | `kh74j10v2fjt9ek3s8ndj2wh8x8krj54` | Scope Gate PASS (high) | rollout local; sửa mode `test.sh` |
| icalendar-vtimezone-resolution | `kh72jdv7wv3bafq3j4ntfwcqq98krsbh` | Scope Gate PASS (med); prechecks dự đoán Orion ~199K | rollout local |
| globstar-module-resolution | `kh7c15yfemams6bv99b9yb3a6d8ks3se` | Scope Gate PASS (med); prechecks dự đoán Orion ~195K | rollout local |
| networknt-draft3 | `kh70p73ewxzgghs9qzkwssa9r58krjwb` | rollout local FAIL (126K) | bỏ (Mode A); prechecks/Scope Gate trên platform đang stale |
| thymeleaf-text-fragments | `kh7f44exp5vrjy3jpn2kw8g8f98kskmp` | rollout local FAIL (81K) | bỏ (Mode A) |
| pkl-codegen-self-types | `kh7fydzthy47h505xbw58tp9r58ksy92` | rollout local FAIL (109K) | bỏ (Mode A) |
| fastjsonschema-unevaluated | `kh75qkem4vm5fgpq9mhr73m04x8ks6d7` | Scope Gate DROP (fork PR công khai) | bỏ |

Chi tiết từng stage nằm trong `<task>/CHECK-LOG.md`.

## Việc cần làm

1. **Rollout local cho 3 task đã qua Scope Gate** (skill `local-rollout`, `--model "sonnet[1m]"`, ngưỡng 500K). Chạy lần lượt từng cái, vì máy 16 GB không đủ RAM chạy song song. Thứ tự đề xuất:
   - bramble-defer: prechecks không cảnh báo độ dài, khả năng đạt cao nhất;
   - icalendar-vtimezone-resolution;
   - globstar-module-resolution.

   Sau mỗi run, viết `evaluation.md` và ghi entry stage 4b vào CHECK-LOG.
2. **bramble-defer:** `test.patch` đang tạo `test.sh` với mode 100644 (precheck WARNING). Bản sửa nằm ở `bramble-defer/work/test.patch.mode-fixed`. Push bản sửa sẽ làm prechecks và Scope Gate thành stale, nên chỉ push cùng lần sửa tiếp theo (sau rollout, nếu phải Mode B), rồi chạy lại prechecks và Scope Gate.
3. **Task nào rollout đạt ≥ 500K:** chạy quality-check đầy đủ (check 4–7; hiện stage 2 mới PARTIAL), rồi build image và quality checks trên platform.
4. **Task nào rollout dưới ngưỡng:** làm theo bảng quyết định của `local-rollout`, tức là Mode B nếu còn chỗ đào sâu, ngược lại Mode A.
5. **Sửa skill** (người dùng chưa quyết):
   - `platform-push/scripts/local_prechecks.sh` vẫn kiểm `language`/`category` theo tên hiển thị. Mã đúng của platform là `go`, `python`, `java`, `feature_request`, `bugfix` (không phải `bug_fix`).
   - `quality-check/scripts/verify.sh` hỏng trên Git Bash/Windows. Bản dùng được: `<task>/work/verify-win.sh` (dùng `cygpath -w`, clone với `core.autocrlf=false`).
   - Bước kiểm trùng #7 của `task-generator`: fork PR tính là đã có lời giải công khai.

## Lưu ý khi chạy trên máy khác

- Repo upstream của từng task không được commit (xem `.gitignore`). Clone lại vào thư mục task, ở commit ghi trong `task.json`, với `git clone -c core.autocrlf=false`.
- Token cho rollout lấy từ `claude setup-token` rồi ghi vào `~/.olympus-rollout.env` (`save-rollout-token.ps1` đọc token từ clipboard). Không commit file này.
- Sau khi `create` hoặc chạy check, không mở challenge trong web editor: editor tự lưu, làm mọi check thành stale và bỏ hết `\r` trong patch.
- Đừng sửa script của skill khi đang có rollout hoặc verify chạy, vì bash đọc script theo từng đoạn. Nếu cần, chạy từ một bản copy.
- Windows chặn binary của `go test`, nên chạy Go trong Docker.
- Các bài cũ `isOlder` trong Plagiarism Review chưa chắc làm Scope Gate drop, vì Scope Gate đo trùng theo số dòng code. Cả 3 task trên đều có danh sách này mà vẫn PASS.
