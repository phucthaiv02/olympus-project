# cfr-local-classes

| | |
|---|---|
| Trạng thái | draft |
| Title | Decompiled local and anonymous classes must recompile and behave like the original |
| Repo | https://github.com/leibnitz27/cfr |
| Commit | `c4145259dfcd8ad3e99004e4d9ecb0aed55dcc5a` |
| Ngôn ngữ | java |
| Category | bugfix |
| Bản trong `submission/` | Dockerfile v1, Description v1 (push: no) |

- `submission/`: bộ file push lên platform; `version/`: mọi phiên bản (tên cũ → mới trong `version/MAPPING.md`).
- `CHECK-LOG.md`: nhật ký các stage
- `TASK.md`: ghi chú task-generator
- `ISSUE.md`: issue

Việc tiếp theo (theo CHECK-LOG): rollout thử v1 đạt 440.558 (pilot ≥ 250K); chạy lại một lần đo độ ổn định, nếu vẫn < 500K thì Mode B.
