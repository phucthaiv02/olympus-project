# Tự kiểm

Chạy theo thứ tự, rẻ trước. Sửa bất cứ gì thì chạy lại từ bước 1.

| Check của platform | Mô phỏng ở bước |
|---|---|
| Prechecks | 1 |
| Verify Tests / Solution / Flakiness | 2 |
| Task Prompt Quality | 3 |
| Solution Quality | 4 |
| Test Quality, Reward Hacking | 5 |
| Trial QA, run bị chấm oan | 6 |

**1. Static gate và prechecks local**
```bash
T=.claude/skills/task-generator/scripts
bash $T/static_gate.sh <task-dir>
bash .claude/skills/platform-push/scripts/local_prechecks.sh <task-dir> <clone>
```
Sửa mọi FAIL; đọc từng WARN.

**2. Chạy trong image**: `bash $T/verify.sh <task-dir> --repeat 3 [--new-pkg PATTERN]` (user thường, `--network none`).
Phải đạt:
- base pass, cả khi có lẫn không có solution;
- mọi test new fail khi không có solution, pass khi có;
- `junit_check.py` sạch;
- kết quả giống nhau qua mọi lần lặp.

Task có đồng thời hoặc thoát tiến trình thì chạy thêm stress song song nhiều lần. Đọc theo từng dòng FAIL, không chỉ theo exit code.

**3. Description**: kiểm theo `description.md` (nhóm tính năng, mệnh đề, giọng văn, ASCII).

**4. Review solution độc lập**: subagent chỉ thấy description, solution, repo và image, không thấy test. Brief:
- lập bảng construct × nguồn × đường ra file, rồi probe **mọi ô** trên solution và trên oracle;
- grep mọi caller của helper trả thêm thông tin, mọi cache và khoá theo identity, mọi nhánh đặc biệt;
- với mỗi giới hạn hay fallback, kiểm nó fail closed;
- benchmark chương trình không dùng tính năng và đo chi phí mỗi lời gọi;
- stress đồng thời, kiểm exit code và stderr lúc thoát, thử tổ hợp tham số;
- đọc phần "Gọn" trong `solution.md`;
- chỉ báo lỗi đã xác nhận, kèm lệnh tái hiện.

Sau khi sửa, chạy lại toàn bộ probe trên patch cũ và mới rồi so kết quả. Tìm được một lỗ thì tìm luôn các lỗ cùng loại.

**5. Review test độc lập có chạy mutant**: subagent thấy description, test và solution.
- lập ma trận đường × trục và đánh dấu các ô có test;
- cài một mutant cho mỗi ô và chạy test mới;
- trích câu description biện minh cho từng assertion;
- đọc phần "Code test" trong `tests.md`.

**6. Hai chiều và độ khó**
- grep mọi API mà test gọi và tìm chúng trong description;
- chấm `workspace.diff` của rollout thử bằng test mới (`fp-check/scripts/grade_run.sh`). Pilot pass gần hết là quá dễ. Run fail theo hai hướng ngược nhau trên cùng một test nghĩa là test dựa vào quy ước chưa nói. Run pass mà probe cho thấy sai nghĩa là test còn lỏng.

## Mức độ

Phân mức theo việc **description có nêu thẳng ngữ cảnh đó hay không**, không theo việc platform đã từng bỏ qua hay chưa.
- **HIGH**:
  - sai output trong ngữ cảnh description nêu;
  - mutant sống ở ô description nêu;
  - assertion không có câu biện minh;
  - code không dùng tính năng bị chậm đi rõ rệt;
  - crash, treo, hoặc stderr lúc thoát;
  - mọi FAIL ở bước 1–2;
  - > 2 nhóm tính năng hoặc > 15 mệnh đề.
- **MEDIUM**:
  - thao tác description không nêu hoặc chỉ ngầm định;
  - giới hạn xấp xỉ thay vì fail closed;
  - 13–15 mệnh đề;
  - một câu dễ bị check giọng văn trích ra.
- **LOW**: code thừa hay rối, câu chữ, lỗi có sẵn trước diff, target ngoài image.

PASS khi không còn HIGH. MEDIUM thì sửa nếu rẻ, không sửa thì ghi lý do. Gom mọi chỗ sửa vào một lần push.
