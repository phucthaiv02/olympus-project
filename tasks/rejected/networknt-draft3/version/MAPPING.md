# Đánh số lại phiên bản (2026-12-14)

CHECK-LOG và ghi chú cũ dùng tên file cũ; bảng này cho biết mỗi tên cũ giờ là phiên bản nào.

| Tên cũ | Loại | Phiên bản mới |
|---|---|---|
| `Dockerfile` | dockerfile | v1 |
| `description.md` | description | v1 |
| `test.patch` | test | v1.1.1 |
| `solution.patch` | solution | v1.1.1 |
| `solution.patch.v1-crlf` | solution | other/solution.patch.v1-crlf (cùng nội dung v1.1.1 nhưng giữ CRLF (bản push gốc, cần \r để apply vào file CRLF)) |

Ghi chú độ tin cậy: Paths are relative to the task folder (../ = repo root). The pre-fix Dockerfile (sha e3eeba24..., without apply.ignoreWhitespace) was pushed at create but is NOT on disk; only the post-fix one is numbered (v1). If you want chronological numbering including lost versions, that lost file would be v1 and the root Dockerfile v2. solution.patch.v1-crlf is listed as a source per the ignore-CRLF rule; its CRs are meaningful (needed to apply to CRLF files without ignoreWhitespace), so keep the byte-original if both are archived.
