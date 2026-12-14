# Đánh số lại phiên bản (2026-12-14)

CHECK-LOG và ghi chú cũ dùng tên file cũ; bảng này cho biết mỗi tên cũ giờ là phiên bản nào.

| Tên cũ | Loại | Phiên bản mới |
|---|---|---|
| `Dockerfile` | dockerfile | v1 |
| `platform-after/Dockerfile` | dockerfile | v1 |
| `description.md` | description | v1 |
| `platform-after/task.md` | description | v1 |
| `test.patch` | test | v1.1.1 |
| `platform-after/test.patch` | test | v1.1.1 |
| `solution.patch` | solution | v1.1.1 |
| `platform-after/solution.patch` | solution | v1.1.1 |

Ghi chú độ tin cậy: Paths are relative to the task folder (../ = repo root). Only one version on disk. SUBMISSION Build (2026-10-25) says a sentence about init/post/range was added to the description, so an earlier description existed but is not on disk. metadata downloadedAt (10-24) predates the 10-25 build notes, so the push date is uncertain. Root test.sh is the copy of the test.sh inside test.patch (not a numbered kind). Same challenge id/versionId was previously used by gopherjs-evaluation-order and xgo-static-members (draft reused); no check/rollout results for this task are recorded.
