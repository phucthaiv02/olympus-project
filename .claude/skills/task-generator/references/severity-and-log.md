# Mức độ finding và entry trong check log

## Mức độ (mỗi finding đúng một mức)

Cách phân mức theo bằng chứng từ platform nằm ở `self-check.md`, mục "Mức độ". Tóm tắt:

| Mức | Nghĩa |
|---|---|
| HIGH | Chặn task: sẽ fail một check của platform, hoặc hợp đồng description ↔ test ↔ solution bị vỡ. Phải sửa trước khi lưu version. |
| MEDIUM | Reviewer có thể báo, hoặc làm yếu task, nhưng hợp đồng vẫn đúng. Sửa nếu rẻ; không sửa thì ghi lý do. |
| LOW | Trau chuốt. Chỉ sửa khi đang sửa file đó. |

Quy tắc:
- không chắc thì chọn mức thấp hơn và nói lý do;
- finding không có bằng chứng (lệnh, file:dòng, probe id, câu trích) thì không ghi;
- probe mà kỳ vọng chưa đối chiếu với hành vi thật của ngôn ngữ hay oracle thì tối đa LOW.

## Định dạng finding

`[MỨC] <bước tự kiểm hoặc check platform> — <lỗi trong một dòng> — evidence: <ở đâu> — fix: <làm gì>`

## Entry

Quy tắc chung, đánh số vòng và header của log mới: `.claude/skills/_shared/check-log.md`. Mỗi lần chạy skill ghi một entry:

```
### [R<vòng>] task-generator (Mode A|B) — <version: D<n> / desc v<n> / test v<x.y.z> / sol v<x.y.z>> — <YYYY-MM-DD HH:MM>
- Result: PASS | FAIL | PARTIAL (nói bước nào chưa chạy)
- Mode và lý do; findings đầu vào đã xử lý (mỗi finding → thay đổi)
- Đã viết/đổi: <file và phiên bản>
- Image: <tag> <image id> (từ image.json)
- Tự kiểm:
  1. static gate + local prechecks: <PASS/FAIL, dòng FAIL>
  2. verify: <base/new × có/không solution, số lần lặp, flaky, junit_check>
  3. description: <số từ, số mệnh đề, nhóm tính năng, câu rủi ro TPQ>
  4. review solution: <số probe, số ô, benchmark trước/sau, file kết quả>
  5. review test: <số ô, số mutant, số mutant sống, file kết quả>
  6. hai chiều + chấm run pilot: <API thiếu trong description, kết quả chấm>
- Findings:
  - [HIGH] ... — evidence: ... — fix: ...
- Counts: HIGH <n>, MEDIUM <n>, LOW <n>
- Next: <platform-push | quay lại bước 4–6 vì ...>
- Reference result: <để trống tới khi có kết quả platform cho cùng version>
- Agreement: <để trống tới khi có: mỗi finding match / skill-only / reference-only>
```

Entry rollout thử dùng tên stage `local rollout (thử trước)` với các trường của skill `local-rollout`.

Khi có kết quả stage 6 (quality checks của platform) cho đúng version này, điền `Reference result` và `Agreement` vào entry tự kiểm tương ứng. Các mục reference-only (tự kiểm bỏ sót) là đầu vào để sửa reference của skill.
