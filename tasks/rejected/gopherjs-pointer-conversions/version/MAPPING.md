# Đánh số lại phiên bản (2026-12-14)

CHECK-LOG và ghi chú cũ dùng tên file cũ; bảng này cho biết mỗi tên cũ giờ là phiên bản nào.

| Tên cũ | Loại | Phiên bản mới |
|---|---|---|
| `Dockerfile` | dockerfile | v1 |
| `olympus-kh7cnm6syf87kby102esrpc5858gbdzb-v0/Dockerfile` | dockerfile | v1 |
| `description.md.v3` | description | v1 |
| `description.md.v4` | description | v2 |
| `description.md.v5` | description | v3 |
| `description.md.v6` | description | v4 |
| `description.md.v7` | description | v5 |
| `description.md.v8` | description | v6 |
| `description.md.v9-english-direct` | description | v7 |
| `description.md.v10-gtx` | description | v8 |
| `olympus-kh7cnm6syf87kby102esrpc5858gbdzb-v0/task.md` | description | v8 |
| `description.md.v10-narrow` | description | v9 |
| `description.md.v11` | description | v10 |
| `description.md.v11-ready` | description | v10 |
| `description.md` | description | v11 |
| `test.patch.orig` | test | v1.1.1 |
| `test.patch.v3` | test | v1.1.2 |
| `test.patch.v4` | test | v1.2.1 |
| `test.patch.v5` | test | v1.3.1 |
| `olympus-kh7cnm6syf87kby102esrpc5858gbdzb-v0/test.patch` | test | v1.3.1 |
| `test.patch.v7` | test | v1.9.1 |
| `test.patch.v8` | test | v1.9.2 |
| `test.patch.v9-ready` | test | v1.9.3 |
| `test.patch.v10a-ready` | test | v1.9.4 |
| `test.patch.v10b-ready` | test | v1.9.5 |
| `test.patch.v11-ready` | test | v1.9.6 |
| `test.patch.v12` | test | v1.9.7 |
| `test.patch.v13` | test | v1.9.8 |
| `test.patch.v14` | test | v1.9.9 |
| `test.patch.v15` | test | v1.9.10 |
| `test.patch.v15-ready` | test | v1.9.10 |
| `test.patch.v16-ready` | test | v1.9.11 |
| `test.patch` | test | v1.11.1 |
| `solution.patch.v1` | solution | v1.1.1 |
| `solution.patch.v2` | solution | v1.1.2 |
| `solution.patch.v3` | solution | v1.1.3 |
| `solution.patch.v4` | solution | v1.3.1 |
| `solution.patch.v5` | solution | v1.4.1 |
| `solution.patch.v6` | solution | v1.6.1 |
| `solution.patch.v7` | solution | v1.6.2 |
| `solution.patch.v8` | solution | v1.6.3 |
| `solution.patch.v9` | solution | v1.6.4 |
| `solution.patch.v10` | solution | v1.6.5 |
| `solution.patch.v11` | solution | v1.7.1 |
| `olympus-kh7cnm6syf87kby102esrpc5858gbdzb-v0/solution.patch` | solution | v1.7.1 |
| `solution.patch.v12` | solution | v1.9.1 |
| `solution.patch.v13` | solution | v1.9.2 |
| `solution.patch.v14` | solution | v1.9.3 |
| `solution.patch.v16` | solution | v1.9.4 |
| `solution.patch.v18` | solution | v1.9.5 |
| `solution.patch.v19` | solution | v1.9.6 |
| `solution.patch.v20` | solution | v1.9.7 |
| `solution.patch.v20-ready` | solution | v1.9.7 |
| `solution.patch` | solution | v1.11.1 |
| `description.md.corrupted-local` | description | other/description.md.corrupted-local (CHECK-LOG R14: local description.md corrupted (repeated content, 422 words), never on platform; restored from platform copy) |

Ghi chú độ tin cậy: Only one Dockerfile was saved, so every test and solution is X=1. In fact test v1.1.1 and solution v1.1.1 were first used with the unsaved 10-19/10-21 Dockerfiles and the unsaved original description. That description is in check-errors/kh7cnm...txt, but it is evidence only and not given a version. Test v1.1.1 was put at Y=1 even though it was never used with desc v1 (the nearest saved description). Where a file was used with several descriptions, Y is the first one: test v1.3.1 ran from desc v3 to v9, test v1.9.10 and solution v1.9.7 also went out with desc v10, and solution v1.1.3 was also used with desc v2. Solution v1.7.1 at Y=7 is a guess: the order of the ai_generated FAIL is inferred, and it is only confirmed with desc v8 (snapshot). Solution v1.9.1 at Y=9 rather than Y=8 is inferred: syscall removal and narrowing seem to have been pushed together before R11. Solution v1.6.1 at Y=6 rests on the comment-wording diff. The vong-3 solution used with desc v5, test v6 (24 tests), solution v15 and solution v17 were never saved. Desc v5 therefore has no test or solution of its own.
