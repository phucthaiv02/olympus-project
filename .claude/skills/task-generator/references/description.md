# Viết description

Bằng chứng cho mọi quy tắc: `docs/lessons/2026-12-14-draft-tasks.md` (viết tắt **L** = llgo-c-union, **G** = gopy-func-values) và `docs/lessons/2026-12-14-rejected-tasks.md`, cùng `docs/CHECKLIST.md` mục 2.

Description là thứ duy nhất người giải có ngoài repo, và là hợp đồng mà mọi check AI của platform đọc: Task Prompt Quality (TPQ) đọc nó, Solution Quality probe reference theo từng câu của nó, Test Quality và Trial QA đối chiếu từng assertion với nó. Mọi lần sửa description làm hết hiệu lực TPQ, SQ, TQ, Reward Hacking, prechecks và mọi run (L R16, R22, R31), nên mục tiêu là viết đúng ngay từ đầu và sửa ít nhất có thể.

## Quy trình

1. Viết `desc-vi/description_vi.md` bằng tiếng Việt.
2. Dịch và chạy bước kiểm tự động: `uv run --no-project .claude/skills/task-generator/scripts/make_description.py desc-vi/description_vi.md --out description.md --title "<title>"` (không có `uv` thì chạy bằng `python`).
3. Đọc bản tiếng Anh để tìm lỗi nghĩa. Sửa ở bản tiếng Việt rồi dịch lại; chỉ sửa tay những chỗ gtx dịch sai nghĩa, giữ bản gtx thô ở `desc-vi/description.gtx-raw.md` và ghi các chỗ sửa tay vào `TASK.md`. gtx dịch tệ với câu dài; chia câu ngắn trước.
4. Đếm mệnh đề yêu cầu (giới hạn ở `.claude/skills/_shared/desc_limits.env`; `make_description.py` báo số gần đúng).
5. Lập **bảng câu ↔ test** (mục "Hai chiều" bên dưới) sau khi đã có test.
6. Kiểm text: chỉ ASCII, LF (`static_gate.sh` FAIL khi có ký tự ngoài ASCII; G R2 precheck FAIL vì U+200B sau khi sửa trên web).

## Giọng văn (TPQ `too_prescriptive` / `ai_generated`)

TPQ không chạy được ở local và không ổn định (cùng một đoạn PASS lần này, FAIL lần sau: jedi R3/R4, L R31). Vì vậy chỉ dùng khuôn đã PASS, không thử biến thể:
- **Viết như người dùng nhờ việc hoặc báo bug, không như spec.** Đi từ nhu cầu hay hiện tượng, một ví dụ cụ thể, kết quả mong muốn. Bản PASS: int128 và llgo-c-union v6, v16 (người dùng tự viết, giọng mô tả nhu cầu); jedi R5 (ngôi thứ nhất: "I think Jedi should…", "Some examples I have tried").
- **Câu mở đầu bị trích nhiều nhất.** Không mở bằng "Allow directive X…" khi X là cú pháp task tự đặt (L R2, R3), không mở bằng "Please fix X so that … behave identically to Y" (brython 11 vòng).
- **Không liệt kê** ngữ cảnh, API hay kiểu field thành chuỗi ("in `unsafe.Sizeof`, …", "This includes the size, the alignment, the offsets…", "The fields of a union can be integers…": L R5, R27, R31). Gom ở mức nhóm như int128 ("runtime (copies of map, panic values, reflection), generic, literal").
- Không xếp nhiều câu "X must … / The program must produce …" liền nhau; không đặt cặp code ánh xạ (Go ↔ C) inline trong câu. Ví dụ đặt trong khối code ngắn (L R27, R30 FAIL; v16 PASS).
- Không có chuỗi quy tắc nối bằng dấu hai chấm hay chấm phẩy, không câu bị động kiểu "is checked according to" (jedi v10–v12, gopherjs v3–v8).
- Không đưa lệnh hay đường dẫn môi trường riêng (`brython-run`, `python3.15`) nếu tránh được (brython R2).
- **FAIL TPQ 2 lần với bản máy viết thì dừng và nhờ người dùng tự viết**, đừng lặp 10 vòng (brython, L R2–R5, R27–R31).

## Nội dung

- **Chỉ hành vi cuối.** Không gợi ý cách làm, không nêu tên class, file hay helper nội bộ. Chỉ nêu tên những thứ người giải không thể tự biết (cú pháp, option, hàm public mà test gọi).
- **Mỗi câu là một yêu cầu chắc chắn**: không "you can", "may", "could", "optionally".
- **Một mục đích**, không yêu cầu phụ.
- Không kể hành vi hiện tại, không "mọi thứ khác giữ nguyên", không ví dụ chỉ lặp lại quy tắc (bị flag HIGH). Test regression lo phần đó.
- **Khuôn int128 (accepted, 311 từ):** câu yêu cầu + một ví dụ; một bất biến rộng ("giá trị phải nguyên vẹn ở mọi nơi kiểu đó được dùng") kèm nhóm ngữ cảnh; câu oracle ngoài ("cùng kết quả với chương trình C tương đương build bằng `clang`", chỗ khác thì theo Go).
- **Không đưa ví dụ vào/ra đầy đủ cho mọi ngữ cảnh**, vì agent sẽ chép thành test rồi dừng (bramble-partial 52K), và không nêu tên API mới phải tạo (globstar 56K).
- Không dùng cụm rộng hơn test và reference ("same memory layout", "any form `dict` supports", "the same way a type checker does"); phạm vi theo loại là danh sách đóng. Nhưng gom quá rộng thì agent không đoán được (jedi "normal typing rules" → 0/11).
- **Ngân sách:** ≤ 330 từ, ≤ 12 mệnh đề là an toàn, 15 là trần (jedi FAIL "too many requirements" ở 11 sau khi PASS ở 9; gopherjs ~18 FAIL, ~15 PASS). Mỗi gợi ý edge case cũng là một mệnh đề. Cần thêm thì bỏ hẳn một nhóm (cả test lẫn solution) hoặc gộp thành một quy tắc chung.
- Category khớp bản chất: description nói "đang sai" thì `bugfix` (gotreesitter `category_alignment` FAIL).
- Không nhắc test, agent, "challenge", "quest", "Olympus", "Shipd". Không bullet, heading hay URL; inline code chỉ cho tên người dùng gõ.

## Hai chiều: câu ↔ test

Không còn Contest, nên một test đòi điều description không nói sẽ thành `FAIL_UNDOCUMENTED_REQUIREMENT` không gỡ được.
- **Mỗi assertion truy được về một câu** (hoặc quy tắc chung hay quy ước của repo), qua **đúng nguồn** mà câu đó liệt kê. Ví dụ bị bắt: nội dung đi qua giá trị trả về của helper khi câu chỉ nói literal (jedi Q5); "first inserted key" khi câu chỉ nói value (jedi R6); `&*p`, `reflect.Swapper` không có trong description (gopherjs R14).
- **Mọi API, package hay đường mà test gọi phải có từ tương ứng trong description.** Thiếu chữ "reflect" thì 8/9 run bỏ `reflect.Call`; thêm đúng một cụm thì 4/4 làm (L R21, R25). Cách kiểm: grep các package/API mà test import hoặc gọi, rồi tìm từng cái trong description.
- **Không để test dựa vào quy ước chỉ có trong doc của reference.** Hành vi có hai hướng hợp lý (`ConvertibleTo` true hay false) thì nói rõ trong description, hoặc bỏ cả test lẫn code reference tương ứng. Dấu hiệu: run fail theo hai hướng ngược nhau (L R26).
- **Mỗi câu có ít nhất một assertion phân biệt** một cách làm sai hợp lý. Câu không có test thì xoá câu, đừng để nó hứa thừa.

## Đoạn loại trừ

Được phép **một** đoạn ở cuối, theo kiểu int128: liệt kê các hành vi cụ thể kề bên mà test không kiểm, để đóng phạm vi của bất biến rộng. Mỗi mục là một hành vi cụ thể người giải có thể nghĩ là thuộc bất biến; không viết câu chung chung, không rải câu loại trừ lẻ tẻ.

**Không loại trừ ở bản pilot.** Rollout đo trên chính description, và loại trừ sớm cắt luôn các ngữ cảnh làm agent phải thử sai (llgo-c-union v1 loại 12 mục; người dùng bỏ ở v2). Đoạn này viết ở bước hoàn thiện (sau khi có test), và chỉ loại những gì test thật sự không kiểm mà người giải có thể nghĩ là có. Mục bị loại không được là ngữ cảnh lõi của P1. WARN "out-of-scope sentence" của static gate là chấp nhận được.
