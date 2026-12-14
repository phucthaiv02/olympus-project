# Đánh số lại phiên bản (2026-12-14)

CHECK-LOG và ghi chú cũ dùng tên file cũ; bảng này cho biết mỗi tên cũ giờ là phiên bản nào.

| Tên cũ | Loại | Phiên bản mới |
|---|---|---|
| `git:9213171:gopy-func-values/Dockerfile` | dockerfile | v1 |
| `Dockerfile` | dockerfile | v2 |
| `work/pull-2026-12-14/Dockerfile` | dockerfile | v2 |
| `work/pull-after-push-12-14/Dockerfile` | dockerfile | v2 |
| `work/pull-after-push-12-14b/Dockerfile` | dockerfile | v2 |
| `work/pull-after-push-12-14c/Dockerfile` | dockerfile | v2 |
| `git:9d6b486:gopy-func-values/Dockerfile` | dockerfile | v2 |
| `git:4412077:gopy-func-values/Dockerfile` | dockerfile | v2 |
| `description.v1.md` | description | v1 |
| `git:9213171:gopy-func-values/description.md` | description | v1 |
| `description.v2.md` | description | v2 |
| `description.v3.md` | description | v3 |
| `description.v4.md` | description | v4 |
| `description.v5-local.md` | description | v5 |
| `git:9d6b486:gopy-func-values/description.md` | description | v5 |
| `description.md` | description | v6 |
| `work/pull-2026-12-14/description.md` | description | v6 |
| `work/pull-after-push-12-14/description.md` | description | v6 |
| `work/pull-after-push-12-14b/description.md` | description | v6 |
| `work/pull-after-push-12-14c/description.md` | description | v6 |
| `git:4412077:gopy-func-values/description.md` | description | v6 |
| `test.v1.patch` | test | v2.1.1 |
| `test.v2.patch` | test | v2.4.1 |
| `test.v3.patch` | test | v2.4.2 |
| `test.v4.patch` | test | v2.5.1 |
| `test.v5.patch` | test | v2.5.2 |
| `test.v6.patch` | test | v2.5.3 |
| `test.v8-local.patch` | test | v2.5.4 |
| `git:9d6b486:gopy-func-values/test.patch` | test | v2.5.4 |
| `test.v9-platform.patch` | test | v2.6.1 |
| `work/pull-2026-12-14/test.patch` | test | v2.6.1 |
| `test.v10.patch` | test | v2.6.2 |
| `work/pull-after-push-12-14/test.patch` | test | v2.6.2 |
| `test.v11.patch` | test | v2.6.3 |
| `work/pull-after-push-12-14b/test.patch` | test | v2.6.3 |
| `test.patch` | test | v2.6.4 |
| `work/pull-after-push-12-14c/test.patch` | test | v2.6.4 |
| `git:4412077:gopy-func-values/test.patch` | test | v2.6.4 |
| `solution.v1.patch` | solution | v2.4.1 |
| `solution.v2.patch` | solution | v2.5.1 |
| `solution.v3.patch` | solution | v2.5.2 |
| `solution.v4.patch` | solution | v2.5.3 |
| `solution.v5.patch` | solution | v2.5.4 |
| `solution.v7-local.patch` | solution | v2.5.5 |
| `git:9d6b486:gopy-func-values/solution.patch` | solution | v2.5.5 |
| `solution.v8-platform.patch` | solution | v2.6.1 |
| `work/pull-2026-12-14/solution.patch` | solution | v2.6.1 |
| `solution.patch` | solution | v2.6.2 |
| `work/pull-after-push-12-14/solution.patch` | solution | v2.6.2 |
| `work/pull-after-push-12-14b/solution.patch` | solution | v2.6.2 |
| `work/pull-after-push-12-14c/solution.patch` | solution | v2.6.2 |
| `git:4412077:gopy-func-values/solution.patch` | solution | v2.6.2 |
| `platform-runs/rd75rdwmqfyn5rjafhcdy640zh8kwh0j/solution-patch.patch` | solution | không đánh số, giữ tại chỗ (Orion agent rollout output (touches gopyh/func.go, bind/*_test.go, _examples/funcs), not a reference solution) |
| `platform-runs/rd75rdwmqfyn5rjafhcdy640zh8kwh0j/workspace-diff.patch` | solution | không đánh số, giữ tại chỗ (Orion agent workspace diff from platform run, not a task file) |

Ghi chú độ tin cậy: Pairing Y uses the FIRST description each test/solution was used with: test v2.1.1 (test.v1.patch) was also used with descriptions v3 and v4 before test changed. Lost versions not in files or git (not numbered): R1 original solution v1 that still included bind/callback_test.go (2026-12-11 R1 push with description v1), log 'solution v3' and 'test.patch v5' (R4 local SQ1 fixes, superseded before push), and platform description with U+200B (R2 v5, only on platform). Had the lost R1 solution survived it would be solution v2.1.1; no other number would change. test.v2.patch (v2.4.1) vs test.v3.patch ordering is from content (v3 adds the bind test that the log says came after the platform warning); whether test.v2 was ever pushed is uncertain. CHECK-LOG R4 verify lists test sha b3cc29ab / solution sha 3b054724 swapped; actual files: solution.v3.patch=b3cc29ab, test.v5.patch=3b054724. Description v6 and test/solution v2.6.1 were edited on platform outside logged sessions (12-11..12-14); there may have been further unlogged platform-only intermediates.
