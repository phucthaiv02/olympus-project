# Description

Description là thứ duy nhất người giải có ngoài repo, và là hợp đồng mà mọi check AI của platform đọc theo: Task Prompt Quality chấm câu chữ, Solution Quality probe reference theo từng câu, Test Quality và Trial QA đối chiếu từng assertion với nó. Mỗi lần sửa description làm mọi kết quả trước đó hết hiệu lực, nên phải viết đúng ngay từ đầu.

## Quy trình

1. Viết `desc-vi/description_vi.md` bằng tiếng Việt, câu ngắn.
2. Dịch và kiểm: `uv run --no-project .claude/skills/task-generator/scripts/make_description.py desc-vi/description_vi.md --out description.md --title "<title>"` (hoặc chạy bằng `python`).
3. Đọc bản tiếng Anh. Sai nghĩa thì sửa ở bản tiếng Việt rồi dịch lại; chỉ sửa tay chỗ dịch sai nghĩa, giữ bản dịch thô ở `desc-vi/description.gtx-raw.md`, ghi chỗ sửa tay vào `TASK.md`.
4. Đếm nhóm tính năng và mệnh đề yêu cầu (giới hạn trong `.claude/skills/_shared/desc_limits.env`).
5. Sau khi có test: lập bảng câu ↔ test.

## Giọng văn

- Viết như người dùng nhờ việc hoặc báo bug: nhu cầu hay hiện tượng, một ví dụ cụ thể (trong khối code ngắn), kết quả mong muốn. Không viết như spec.
- Câu mở đầu nêu nhu cầu, không mở bằng mệnh lệnh khô kiểu "Allow X…" hay "Make X behave like Y".
- Không liệt kê ngữ cảnh, API hay kiểu thành chuỗi; gom ở mức nhóm.
- Không nối quy tắc bằng dấu hai chấm hay chấm phẩy, không câu bị động kiểu "is checked according to", không xếp nhiều câu "must…" liền nhau.
- Không đưa lệnh hay đường dẫn riêng của môi trường.
- Check giọng văn của platform không chạy được ở local và không ổn định. Bản máy viết fail hai lần thì nhờ người dùng tự viết.

## Nội dung

- Chỉ hành vi cuối, không cách làm; không nêu tên class, file hay helper nội bộ. Chỉ nêu tên thứ người giải không tự biết được (cú pháp, option, API public mà test gọi).
- Mỗi câu là một yêu cầu chắc chắn, không "may", "could", "optionally".
- Một mục đích. Không kể hành vi hiện tại, không "mọi thứ khác giữ nguyên", không ví dụ chỉ lặp lại quy tắc.
- Mẫu: câu yêu cầu và một ví dụ; một bất biến rộng kèm các nhóm ngữ cảnh nó phải đúng; câu oracle ("cùng kết quả với chương trình tương đương chạy bằng <chuẩn ngoài>").
- Không đưa ví dụ vào/ra đầy đủ cho mọi ngữ cảnh (agent sẽ chép thành test), không nêu tên API mới phải tạo.
- Không dùng cụm rộng hơn test và reference; phạm vi theo loại là danh sách đóng. Nhưng cũng đừng gom rộng tới mức người giải phải đoán.
- Ngân sách: ≤ 330 từ, ≤ 12 mệnh đề (15 là trần), ≤ 2 nhóm tính năng. Mỗi gợi ý edge case là một mệnh đề. Cần thêm thì bỏ hẳn một nhóm (cả test và solution) hoặc gộp thành quy tắc chung.
- Category khớp bản chất (nói "đang sai" thì là `bugfix`).
- Chỉ ASCII và LF. Không nhắc test, agent, challenge hay tên platform. Không bullet, heading hay URL.

## Hai chiều: câu ↔ test

- Mỗi assertion truy về được một câu (hoặc một quy tắc chung hay quy ước của repo), qua đúng nguồn mà câu đó nêu.
- Mọi API hay package mà test gọi đều có từ tương ứng trong description; thiếu thì agent coi phần đó là không được yêu cầu.
- Hành vi có hai hướng hợp lý thì phải nói rõ trong description, hoặc bỏ cả test lẫn code reference tương ứng. Không để test dựa vào quy ước chỉ có trong doc của reference.
- Câu không có test thì xoá câu.

## Đoạn loại trừ

Cho phép một đoạn ở cuối, liệt kê các hành vi cụ thể kề bên mà test không kiểm và người giải có thể nghĩ là thuộc bất biến. Không viết câu loại trừ chung chung hay rải rác. Bản pilot không có đoạn này: loại trừ sớm cắt mất những ngữ cảnh làm agent phải thử sai. Không loại ngữ cảnh lõi của P1.
