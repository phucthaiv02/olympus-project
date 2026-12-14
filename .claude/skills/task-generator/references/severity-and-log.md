# Finding và entry trong log

Mức độ: `self-check.md`, mục "Mức độ". Không chắc thì chọn mức thấp hơn và nói lý do. Finding không có bằng chứng (lệnh, file:dòng, probe id, câu trích) thì không ghi. Probe mà kỳ vọng chưa đối chiếu với oracle thì tối đa LOW.

Finding: `[MỨC] <bước> — <lỗi trong một dòng> — evidence: <ở đâu> — fix: <làm gì>`

Quy tắc chung, đánh số vòng và header log: `.claude/skills/_shared/check-log.md`. Entry:

```
### [R<vòng>] task-generator (Mode A|B) — D<n> / desc v<n> / test v<x.y.z> / sol v<x.y.z> — <YYYY-MM-DD HH:MM>
- Result: PASS | FAIL | PARTIAL (bước nào chưa chạy)
- Mode, lý do; findings đầu vào → thay đổi đã làm
- Image: <tag> <image id>
- Tự kiểm: 1 static/prechecks … | 2 verify … | 3 description … | 4 review solution … | 5 review test (ô, mutant, mutant sống) … | 6 hai chiều, chấm pilot …
- Findings: [HIGH] … — evidence: … — fix: …
- Counts: HIGH <n>, MEDIUM <n>, LOW <n>
- Next: platform-push | quay lại bước 4–6 vì …
- Reference result: <để trống tới khi có kết quả platform cho đúng version>
- Agreement: <để trống tới khi có: match / skill-only / reference-only>
```
