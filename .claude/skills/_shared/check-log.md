# Check log: định dạng chung

Dùng chung cho mọi skill ghi `CHECK-LOG.md` (`quality-check`, `fp-check`, `task-generator`, `platform-push`, `local-rollout`). Mức độ finding và mẫu entry riêng của từng skill nằm trong `references/severity-and-log.md` của skill đó.

## The check log
Each task keeps its own log as `CHECK-LOG.md` in the task's folder (the folder that holds its prompt, tests and solution). Every stage of the task's pipeline appends one entry per run, newest last. Create the file from the header below if it doesn't exist. Never mix tasks in one file. Never rewrite earlier entries, except to fill the lines left empty on purpose (`Reference result`, `Agreement`) once an independent result is known.

Round: 1 for the first pass of a task; +1 each time the task is regenerated after a failure. Read the log first: the entries of the current round are the findings you must not repeat, and earlier rounds show what already failed.

Result is FAIL if any HIGH finding exists, PARTIAL if a check could not run, otherwise PASS.

Header of a new task log: `# Check log — <task name>`, one line with repo/commit/language and task folder, then the table `| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |` under `## Tổng kết theo thời gian` (copy another task's `CHECK-LOG.md` for the exact layout), then `## Entries`. Add one table row per entry.

Keep an entry short; put long probe output in a file next to the submission and link it.
