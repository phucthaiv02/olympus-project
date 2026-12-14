# Đánh số lại phiên bản (2026-12-14)

CHECK-LOG và ghi chú cũ dùng tên file cũ; bảng này cho biết mỗi tên cũ giờ là phiên bản nào.

| Tên cũ | Loại | Phiên bản mới |
|---|---|---|
| `Dockerfile` | dockerfile | v1 |
| `description.v1.md` | description | v1 |
| `description.v2-draft.md` | description | v2 |
| `desc-rounds/r1.md` | description | v3 |
| `desc-rounds/r2.md` | description | v4 |
| `desc-rounds/r3.md` | description | v5 |
| `desc-rounds/r4.md` | description | v6 |
| `desc-rounds/r5.md` | description | v7 |
| `desc-rounds/r6.md` | description | v8 |
| `desc-rounds/r7.md` | description | v9 |
| `desc-rounds/r8.md` | description | v10 |
| `desc-rounds/r9.md` | description | v11 |
| `desc-rounds/r10.md` | description | v12 |
| `desc-rounds/r11.md` | description | v13 |
| `desc-rounds/r12.md` | description | v14 |
| `description.md` | description | v14 |
| `work/test.v1-predictable.patch` | test | v1.1.1 |
| `test.patch` | test | v1.1.2 |
| `work/verify/test.patch` | test | v1.1.2 |
| `solution.patch` | solution | v1.1.1 |
| `work/verify/solution.patch` | solution | v1.1.1 |
| `work/verify/pilot.diff` | solution | không đánh số, giữ tại chỗ (Workspace diff of the Sonnet pilot rollout (agent output used to probe test strictness), not a reference solution) |
| `work/naive-first-attempt.diff` | solution | other/work__naive-first-attempt.diff (10-line probe 'first attempt' used for difficulty measurement (G10/G13), not a reference solution) |

Ghi chú độ tin cậy: Paths are relative to the task folder (../ = repo root). Description v2 (v2-draft) position is inferred, not logged; if it was written after the rounds it would shift r1..r12 numbering. Rounds r1..r12 keep their file order (log lists r1..r10 in sequence, r11/r12 'pushed but TPQ not run'). Vietnamese/gtx files in desc-vi/ and description_vi*.md ignored. Root set == last pushed set, so current is null. Task is DROPPED.
