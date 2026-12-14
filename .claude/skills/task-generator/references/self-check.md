# Tự kiểm trước khi giao task

Không còn stage review riêng: skill này viết description, test, solution và Dockerfile, rồi tự kiểm như platform sẽ kiểm. Chỉ khi mọi bước dưới đây PASS mới lưu version và sang `platform-push`. Bằng chứng: `docs/lessons/2026-12-14-*.md`.

## Platform kiểm gì, bước nào ở đây mô phỏng nó

| Check của platform | Bắt lỗi gì | Mô phỏng ở bước |
|---|---|---|
| Prechecks | task.json, ASCII, tên file test có hash, `test.sh` 100755, Dockerfile, patch apply | 1 |
| Verify Tests / Solution / Flakiness | base pass, new fail không solution / pass có solution, không flaky, base∩new = ∅, không trùng tên | 2 |
| Task Prompt Quality | giọng spec, liệt kê, quá nhiều mệnh đề | 3 (đọc theo `description.md`; không mô phỏng được detector) |
| Solution Quality | dạng tương đương, nhánh và cache song song, hiệu năng, đồng thời, clutter | 4 |
| Test Quality, Reward Hacking | lối tắt qua được mọi test, assertion không có trong description, clutter test | 5 |
| Trial QA, run bị chấm oan | test đòi điều description không nói, description thiếu từ khoá API | 6 |

## Các bước

Chạy theo thứ tự, rẻ trước. Sửa xong một lỗi thì chạy lại **từ bước 1**, vì một chỗ sửa có thể làm hỏng check khác.

**1. Static gate và prechecks local** (vài giây)
```bash
T=.claude/skills/task-generator/scripts
bash $T/static_gate.sh <task-dir>
bash .claude/skills/platform-push/scripts/local_prechecks.sh <task-dir> <clone>
```
Sửa mọi FAIL. Các báo nhầm đã biết: WARN "build step in test.patch" khi `test.sh` build tool đã sửa ở mode new; WARN "out-of-scope sentence" với đoạn loại trừ cuối bài.

**2. Chạy thật trong image** (`verify.sh`)
```bash
bash $T/verify.sh <task-dir> --repeat 3 [--new-pkg PATTERN]
```
Dùng image duy nhất của task, user thường, `--network none`, `ulimit -s unlimited`. Phải đạt: base pass có và không có solution; mọi test new fail khi không có solution và pass khi có; `junit_check.py` không báo trùng tên hay chồng base/new; kết quả giống nhau qua mọi lần lặp. Task có đồng thời hoặc thoát tiến trình thì chạy thêm stress ≥ 40 lần song song (G R4: chạy tay bằng root PASS, platform FAIL). Đọc theo từng dòng FAIL, không theo exit code. Thêm: build và vet solution trong image (L R32).

**3. Description** (đọc, theo `description.md`)
Đếm nhóm tính năng (> 2 là đỏ) và mệnh đề (≤ 12 an toàn, 15 là trần). Đọc từng câu theo các mẫu từng bị TPQ trích: câu mở, liệt kê, chuỗi "must", cặp code ánh xạ. Kiểm ASCII và LF.

**4. Review solution độc lập** (subagent, không đọc test)
Giao cho một subagent chỉ thấy description, solution và repo (cùng image), để nó không bị neo vào cách đọc của mình. Brief yêu cầu:
- lập bảng construct × nguồn × đường (`tests.md` mục 1) ra file, probe **mọi ô** trên solution và trên oracle (ngôn ngữ thật, clang, CPython); lấy mẫu vài probe là cách lỗi bị bỏ sót;
- grep mọi caller của helper trả thêm thông tin, mọi cache hay khoá theo identity, mọi nhánh đặc biệt trong hàm đã sửa;
- với mỗi giới hạn hay fallback, nói điều gì xảy ra khi vượt và kiểm nó fail closed;
- benchmark chương trình **không** dùng tính năng (trước và sau) và đo chi phí mỗi lời gọi của đường dùng tính năng;
- stress đồng thời, kiểm thoát tiến trình (exit code, stderr), tổ hợp tham số;
- đọc clutter theo `solution.md` mục "Gọn và sạch";
- chỉ báo lỗi đã xác nhận bằng probe, kèm lệnh tái hiện.
Sau khi sửa: chạy lại **toàn bộ** probe trên patch cũ và mới rồi diff, không chỉ chạy các ca vừa sửa. Tìm được một lỗ thì tìm các lỗ anh em của nó trước khi chạy lại.

**5. Review test độc lập có chạy mutant** (subagent, đọc description + test + solution)
- liệt kê ma trận đường × trục, đánh dấu ô nào có test;
- với mỗi ô, cài một mutant "A solution that … passes every test" vào solution trong container và chạy test mới; ô có mutant sống mà description nói thẳng là HIGH;
- với mỗi assertion, trích câu của description biện minh cho nó; không trích được là HIGH;
- đọc clutter theo `tests.md` mục 7.
Review chỉ đọc mà không chạy mutant kém rõ rệt (L §1103#4).

**6. Đối chiếu hai chiều và độ khó**
- grep mọi package hay API mà test gọi và tìm chúng trong description; mọi quy ước có hai hướng hợp lý phải được nói rõ (`description.md`, mục "Hai chiều");
- chấm patch của rollout thử bằng test mới (`fp-check/scripts/grade_run.sh`): pilot Sonnet pass gần hết là quá dễ (brython 32/33); run fail theo hai hướng ngược nhau trên cùng một test là test dựa vào quy ước chưa nói; run pass mà làm sai so với probe là test còn lỏng.

## Mức độ

Mỗi finding có đúng một mức và một dòng bằng chứng (`severity-and-log.md`). Phân mức theo **ngữ cảnh description nêu thẳng hay không**, không theo việc platform đã bỏ qua mấy lần:
- **HIGH**: sai output trong ngữ cảnh description nêu thẳng; mutant sống ở ô description nêu thẳng; assertion không có câu biện minh; chậm ≥ ~10% cho code không dùng tính năng hoặc chi phí mỗi lời gọi tăng rõ; crash, treo hoặc stderr lúc thoát; mọi FAIL ở bước 1–2; > 2 nhóm tính năng hoặc > 15 mệnh đề.
- **MEDIUM**: thao tác description không nêu hoặc chỉ ngầm định (`(*S)(&u)`, `reflect.Value.Equal`, target khác image); giới hạn xấp xỉ thay vì fail closed; 13–15 mệnh đề; một câu dễ bị TPQ trích.
- **LOW**: clutter, wording, lỗi có sẵn trước diff, target ngoài image.

Từng có hai bài học viết sai, và chúng đã bị bác bỏ: "ô đã nêu ≥ 2 lần mà platform bỏ qua thì hạ xuống MEDIUM" và "skill-only bền vững thì để MEDIUM/LOW". Cả 4 lỗi bị hạ như vậy về sau đều thành blocker (L SQ4, L TQ8, G SQ 12-14 ×2).

Kết quả: PASS khi không còn HIGH ở mọi bước. MEDIUM sửa luôn nếu rẻ; nếu không sửa thì ghi lý do vào log. Mọi lần push làm mọi check trên platform stale, nên gom mọi sửa (kể cả MEDIUM) vào một lần push.
