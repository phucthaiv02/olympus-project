# Mode A: chọn repo và ý tưởng

Script nằm trong `.claude/skills/task-generator/scripts/`.

## 1. Repo

- Đọc danh sách repo được phép: `bash .claude/skills/slot-check/scripts/slots.sh usable` (toàn platform dùng ≤ 5/50, kiểm trong 5 ngày). Ưu tiên repo có `all_used` thấp nhất.
- Luôn chạy `repo_check.sh owner/repo` cho repo đã chọn: license được phép, ≥ 500 stars, nhánh mặc định có commit trong 12 tháng, ngôn ngữ được hỗ trợ, không archive.
- Danh sách trống thì tìm thêm bằng `node scripts/scout.mjs --lang <ngôn ngữ> --topic "<chủ đề>" --out scout.json` hoặc `gh search repos`, lọc bằng `repo_check.sh`, rồi chạy skill `slot-check`. Ưu tiên repo 500–3.000 stars có chiều sâu: compiler, transpiler, interpreter, query engine, serializer, validator, bản cài đặt giao thức.
- Ngay trước khi ghi `TASK.md`: `slots.sh need owner/repo`; hết hạn thì kiểm lại.

## 2. Ý tưởng

Không lấy từ issue GitHub, mà rút ra từ chính repo (README, docs, changelog, kiến trúc): một spec mới làm một phần, một khả năng tầng này có mà tầng bên cạnh chưa có, hai tính năng xử lý cùng một input khác nhau, một bug sâu chứng minh được bằng input ngắn, hoặc `TODO` / "not supported".

Ý tưởng chỉ đáng pilot khi có **đủ bốn** tính chất:

| # | Tính chất | Câu hỏi kiểm |
|---|---|---|
| P1 | **Phủ khắp**: một khái niệm mới phải đúng ở mọi nơi nó đi qua, và các nơi đó là những đường code riêng, không có hook chung | Liệt kê được ≥ 6 ngữ cảnh, mỗi ngữ cảnh kèm file hay hệ con riêng? Đọc một thư mục có thấy hết không? |
| P2 | **Oracle ngoài repo**: đúng/sai do một chuẩn bên ngoài quyết định (trình biên dịch chuẩn, interpreter tham chiếu) | Agent tự kiểm bằng gì? Nếu bằng ví dụ trong description, hoặc bằng một oracle rẻ trong stdlib mà agent fuzz được trong vài giây, thì yếu |
| P3 | **Vòng thử đắt**: mỗi lần thử phải build lại artifact lớn (compiler, codegen, runtime) rồi chạy | Một vòng sửa → build → chạy mất bao lâu? Vài giây là rủi ro cao |
| P4 | **Sai khi chạy, không sai khi đọc**: bản cài đặt hợp lý đầu tiên compile được, trông đúng, nhưng sai ở một số ngữ cảnh của P1 | Viết ra bản đầu tiên agent sẽ làm: có ≥ 3 chỗ sai độc lập, mỗi chỗ chỉ lộ khi chạy không? |

Mảng hay đủ bốn tính chất: compiler/transpiler so với trình biên dịch chuẩn, nơi một kiểu hay khái niệm mới phải đi qua frontend, codegen, ABI, runtime và reflection. Interpreter thường yếu ở P3; thư viện ứng dụng thường thiếu P2 và P3.

Lập phạm vi trước khi viết `ISSUE.md`: ghi vào `TASK.md` các tầng phải sửa (file thật, vai trò từng tầng) và chỗ nào trong repo có thể bị chép theo.

`ISSUE.md` viết như người dùng tạo issue: title, người dùng muốn làm gì, ví dụ nhỏ với hành vi hiện tại và hành vi mong đợi, vì sao hành vi mong đợi suy ra được từ docs, spec hoặc tính năng đã có. Chỉ lưu local, không đăng lên GitHub.

## 3. Cổng loại

Ghi PASS / RISK / DROP kèm bằng chứng cho từng dòng vào `TASK.md`.

| # | DROP (hoặc RISK) khi |
|---|---|
| G1 | Phần lõi có mẫu sẵn để chép: dialect, phiên bản spec, định dạng hay ngôn ngữ đích bên cạnh |
| G2 | Phần lõi port được từng dòng từ một cài đặt tham chiếu công khai, hoặc là thuật toán chuẩn đã có đặc tả |
| G3 | Có PR, branch hay commit trên repo hoặc fork làm cùng tính năng và phủ khoảng ≥ 50% hành vi sẽ test |
| G4 | Ý tưởng là chỗ thiếu hiển nhiên nhất của repo (caveat trong README, known-fail, TODO duy nhất): coi như đã có bài nộp ẩn, dù slot hiện 0 |
| G5 | < 3 tầng, hoặc một tầng chỉ để cho đủ số; module độc lập có API nêu tên sẵn |
| G6 | Hành vi không gói được trong 1–2 nhóm quy tắc đóng (≤ 12 mệnh đề); ngữ nghĩa mở kiểu "như type checker", "mọi dạng chuyển đổi" |
| G7 | Thư viện nền đã làm phần nặng nhất (transport, parser, codec): mở dependency chính ra đọc |
| G8 | Thay đổi xoay quanh một điểm quyết định, thay chuỗi ở các điểm grep được, hoặc chỉ thêm một nhánh hay đổi cách thực thi một luồng |
| G9 | Thiếu một trong P1–P4 |
| G10 | Trùng hoặc quá gần một task khác trong `tasks/` trên cùng repo và cùng tầng |
| G11 | Sau prechecks: `sequence_length_prediction` WARNING, hoặc Plagiarism Review có `similar_idea` ≥ 0.6 với hành vi lõi trùng |

Cổng chỉ loại ứng viên rõ là hỏng; độ dài run thì phải đo. Với 2–3 ứng viên tốt nhất, chỉ viết description, `task.json` và Dockerfile, rồi rollout thử (`SKILL.md`). Chỉ ứng viên đạt ≥ 250K mới được viết test và solution.

## 4. Kiểm trùng

Lập từ khoá: tên tính năng và từ đồng nghĩa, cú pháp hay option người dùng viết, tên hàm và kiểu bị đụng tới, thông báo lỗi hiện tại. Clone đầy đủ (không clone nông) tại commit được pin.

| # | Kiểm | Cách làm | Bỏ khi |
|---|---|---|---|
| 1 | code đã có | `code_check.sh <clone> "từ khóa"...`, đọc đường đi của code | đã chạy được, toàn phần hay một phần, hoặc sau flag hay plugin |
| 2 | từng bị gỡ | `code_check.sh`; đọc các commit thêm hoặc gỡ | gỡ, revert hoặc deprecate có chủ đích |
| 3 | PR theo từ khoá | `dup_search.sh owner/repo "từ khóa"...` | có PR ở bất kỳ trạng thái nào |
| 4 | code của PR khác | `pr_code_check.sh owner/repo --grep "<định danh>" <path>`, `gh pr diff <n>` | PR làm cùng cơ chế, dù đặt tên khác |
| 5 | issue tương tự | `issue_check.sh show owner/repo <n>` | issue có PR, đóng `not_planned`, wontfix, hoặc maintainer từ chối |
| 6 | quyết định thiết kế | Discussions, RFC, roadmap, CONTRIBUTING, non-goals | đã có quyết định bác |
| 7 | hệ sinh thái | package chính thức, fork mới push, `gh search code` | có bản cài đặt công khai chép gần nguyên được |
| 8 | project này | `grep -ril "owner/repo" tasks/*/*/TASK.md tasks/*/*/README.md` | task khác làm cùng hành vi hoặc cơ chế |

Ghi từng bước vào `TASK.md`: từ khoá, kết quả, bằng chứng (link, SHA, file:dòng).

## 5. Ứng viên

Đưa ra 3–5 ứng viên. Mỗi ứng viên nêu:
- repo, slot và ngày kiểm;
- title issue và chỗ thiếu mà nó dựa vào;
- các tầng phải sửa, và câu trả lời P1–P4 (ngữ cảnh kèm hệ con, oracle, thời gian một vòng, bản đầu tiên sai ở đâu);
- kết quả kiểm trùng;
- rủi ro, và ước lượng thật lòng về độ khó.

Brief cho subagent tìm ý tưởng gồm: bảng P1–P4 và cổng ở trên, các ý tưởng đã thử hoặc đã loại trên repo đó (đọc `TASK.md` của các task cùng repo), và đề nghị đọc trước một task trong `tasks/accepted/` để thấy mẫu đã đạt.
