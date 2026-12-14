# Mode A: tìm repo và ý tưởng

Phần chi tiết của Mode A trong `SKILL.md`. Bằng chứng: bảng bài học bên dưới, `docs/lessons/2026-12-14-rejected-tasks.md` và `docs/CHECKLIST.md` mục 1 và 6.

**Phân công.** Việc máy móc chạy bằng script, đọc kết quả ở dạng CSV hoặc text, không cần suy luận:
- danh sách repo dùng được;
- kiểm tra repo;
- kiểm slot;
- các lệnh tìm trùng.

Chỉ những việc cần đọc code mới giao cho subagent (công cụ Agent) với `model: "opus"`, hoặc `"sonnet"` khi người dùng muốn tiết kiệm:
- bước 2: đọc repo để tìm chỗ thiếu và viết `ISSUE.md`;
- kiểm tra trùng số 1 và số 4: đọc đường đi của code và đọc diff của PR.

Gửi cho subagent: repo, SHA, đường dẫn clone, việc cần làm, và yêu cầu trả về đúng phần kết quả.

**1. Chọn repo trong danh sách đã kiểm slot.** Mỗi repo có 50 slot cho toàn platform; repo đã có nhiều task thì task mới dễ bị Scope Gate đánh trùng. Đọc danh sách bằng script:
```bash
bash .claude/skills/slot-check/scripts/slots.sh usable
```

Kết quả là CSV các repo đạt (eligible, toàn platform đã dùng ≤ 5/50, bạn còn slot) và kiểm trong 5 ngày gần nhất. Chỉ chọn repo trong danh sách này, và ưu tiên repo dùng ít slot nhất (cột `all_used`).

**Luôn chạy `repo_check.sh owner/repo` cho repo đã chọn, kể cả khi nó nằm trong `usable`**: `slot-check` chỉ kiểm slot, không kiểm hoạt động. Prechecks của platform loại repo "No commits in the past year" (ichiban/prolog, commit cuối 2024-10-15, 2026-12-09) và lỗi này làm hỏng cả một task đã xây xong. Ngày commit cuối phải trong 12 tháng; chỉ nhánh phụ (như `v2`) có hoạt động thì không tính.

Nếu danh sách trống hoặc không có repo hợp ngôn ngữ, tìm thêm ứng viên:
- dùng `node .claude/skills/task-generator/scripts/scout.mjs --lang <ngôn ngữ> --topic "<chủ đề>" --out scout.json` (tìm repo, lọc điều kiện và license như `repo_check.sh`, chấm độ sâu, bỏ repo đã dùng, gắn trạng thái slot; không quét issue vì issue do mình tự viết; cần `gh` và bash; kết quả chỉ là bằng chứng sơ bộ) hoặc `gh search repos` và hiểu biết sẵn có; chọn repo có chiều sâu như bản cài đặt ngôn ngữ, query engine, compiler, bundler, thư viện schema và validation, serializer, bản cài đặt giao thức;
- chạy `.claude/skills/task-generator/scripts/repo_check.sh owner/repo ...` và bỏ repo bị `DROP` (license không được phép) hoặc không đạt mức tối thiểu: từ 500 stars, có commit trong 12 tháng gần nhất, ngôn ngữ được hỗ trợ, không bị archive;
- chạy skill `slot-check` cho các repo còn lại, rồi đọc lại `slots.sh usable`.

Ngay trước khi ghi `TASK.md`, chạy `bash .claude/skills/slot-check/scripts/slots.sh need owner/repo`. Nếu repo được in ra (đã hết hạn), kiểm lại bằng `slot-check`. Nếu repo không còn trong `usable`, quay lại bước 1.

**2. Viết issue** (subagent opus/sonnet). Không lấy ý tưởng từ issue trên GitHub, mà rút ra từ chính repo. Đọc README, docs, changelog và kiến trúc, rồi tìm một chỗ thiếu mà chính thiết kế của dự án gợi ra:
- một spec hay chuẩn mà dự án theo nhưng mới làm một phần;
- một khả năng mà tầng này hỗ trợ nhưng tầng bên cạnh thì chưa;
- hai tính năng xử lý cùng một input theo hai cách khác nhau;
- một bug sâu chứng minh được bằng input ngắn;
- `TODO`, hoặc chỗ "not supported" trong code, docs hay thông báo lỗi.

**Dạng ý tưởng cần tìm (khuôn int128).** Ý tưởng chỉ đáng pilot khi có **đủ cả bốn** tính chất; thiếu một là run ngắn (cột "thiếu" ở bảng bài học):

| # | Tính chất | Câu hỏi kiểm | Task thiếu tính chất này |
|---|---|---|---|
| P1 | **Phủ khắp**: một khái niệm mới (kiểu, giá trị, thuộc tính) phải đúng ở **mọi nơi** nó đi qua, và các nơi đó nằm ở những đường code khác nhau, không có một hook chung | Liệt kê được ≥ 6 ngữ cảnh mà mỗi ngữ cảnh đi qua code riêng (int128: phép toán, layout, ABI, static init literal lớn, map copy, panic, reflect, generic, type cục bộ)? Agent có grep ra được hết không? | bramble-serial (1 luồng), pkl-recursive-typealias (1 điểm quyết định), gotreesitter-injection (1 hàm chung), llgo-deadlock (đọc `runtime/` là thấy hết) |
| P2 | **Oracle ngoài repo**: đúng/sai do một chuẩn bên ngoài quyết định (clang, gc `go run`, CPython, node), không đọc ra được từ code trong repo và không nằm sẵn trong description | Agent tự kiểm bằng cách nào? Nếu bằng chính ví dụ trong description thì không đạt | bramble-partial-errors (ví dụ vào/ra đầy đủ trong description), icalendar (oracle `zoneinfo` nằm sẵn trong stdlib, tự kiểm một lượt) |
| P3 | **Vòng thử đắt**: mỗi lần thử phải build lại một artifact lớn (compiler, codegen, runtime) rồi build và chạy chương trình | Một vòng sửa→thấy kết quả mất bao lâu? Vài giây (`go test` một package) là RISK cao | bramble ×2 (vài giây), gotreesitter, manifold (Maven nhanh) |
| P4 | **Sai khi chạy, không sai khi đọc**: bản cài đặt hợp lý đầu tiên compile được, trông đúng, nhưng ra kết quả sai ở một số ngữ cảnh của P1 | Viết ra bản đầu tiên agent sẽ làm: ≥ 3 ngữ cảnh nó sai, mỗi cái độc lập và chỉ lộ khi chạy? | llgo-trimpath (thay chuỗi, không có lỗi lúc chạy), codechecker, manifold (0 lần test đỏ) |

Mảng hay có đủ bốn tính chất: compiler/transpiler có oracle là trình biên dịch chuẩn (llgo, gopherjs so với gc/clang; Transcrypt so với CPython), nơi một **kiểu hay khái niệm C/ngôn ngữ mới** phải đi qua frontend, codegen, ABI, runtime và reflect. Interpreter (yaegi, goja) đạt P1, P2, P4 nhưng P3 yếu hơn. Thư viện ứng dụng (GraphQL gateway, validator, parser thư viện) thường thiếu P2 và P3.

Các hướng con trong mảng trên:
- sinh mã hoặc hạ cấp (lowering): ABI, calling convention, layout bộ nhớ, varargs, struct trả về theo giá trị, closure qua FFI, ngoại lệ hay defer xuyên qua frame;
- kiểu dữ liệu interop mới (C union, bit-field, kiểu nguyên rộng) phải đúng ở layout, ABI, phép so sánh, hash, GC bitmap, reflect, static init;
- runtime của ngôn ngữ **khi gắn với codegen** (GC và con trỏ, unwinding, reflection trên kiểu sinh lúc build); thay đổi chỉ trong runtime thì P1/P3 yếu (llgo-deadlock 181K);
- tối ưu hay biến đổi phải giữ nguyên ngữ nghĩa trên chương trình chạy thật.

Tránh các dạng đã cho run ngắn (bảng bài học bên dưới):
- thêm biến thể theo mẫu có sẵn: dialect, phiên bản spec, định dạng, ngôn ngữ đích;
- module độc lập có API nêu tên sẵn;
- thuật toán đã có đặc tả hay cài đặt chuẩn ở upstream;
- đổi hành vi xoay quanh một điểm quyết định (cho/không cho, kiểm chu trình);
- thay chuỗi hay dữ liệu ở các điểm phát tìm được bằng grep;
- tính năng mà thư viện nền đã làm phần nặng;
- **đổi cách thực thi một luồng** (song song → tuần tự, thêm một nhánh xử lý): agent viết đường mới riêng, né hết bẫy của đường cũ (bramble-serial 40K);
- **bugfix mô tả bằng một ví dụ vào/ra đầy đủ** trong repo có vòng test vài giây: agent chép ví dụ thành test, 1–2 vòng đỏ là xong (bramble-partial 52K);
- **thay đổi chỉ nằm trong một thư mục/hệ con** mà đọc là thấy hết các điểm cần hook, dù nhiều file (llgo-deadlock 181K, 14 file).

**Brief cho subagent tìm ý tưởng.** Luôn gửi kèm: (1) đường dẫn task mẫu `tasks/accepted/llgo-link-type/submission/` (description, solution, test của task int128 accepted) và yêu cầu đọc trước; (2) bảng P1–P4 ở trên; (3) danh sách ý tưởng đã thử hoặc đã loại trên repo đó (từ bảng bài học và các `TASK.md`); (4) yêu cầu báo cho mỗi ý tưởng: danh sách ngữ cảnh P1 kèm file/hệ con của từng ngữ cảnh, oracle P2, ước lượng thời gian một vòng P3, ≥ 3 cách sai lúc chạy P4, kiểm trùng, rủi ro "derivative" so với các task đã có trên repo. Subagent không chạy được code trên host này (Windows Application Control chặn binary của `go test`); mọi hành vi hiện tại phải ghi là "chưa kiểm" cho tới pilot.

**Lập phạm vi trước khi viết `ISSUE.md`.** Với mỗi ý tưởng, đọc code rồi ghi vào `TASK.md` danh sách tầng phải sửa (đường dẫn file thật, vai trò của từng tầng) và chỗ nào trong repo có thể bị chép theo. Ý tưởng chỉ thành ứng viên khi qua G6 (≥ 3 tầng, không có mẫu sẵn). Nếu một ý tưởng hay nhưng chỉ chạm 1–2 tầng, hỏi: có tính năng hoặc luồng kế bên mà nó buộc phải tương tác không? Nếu có thì đưa tương tác đó vào cùng một mục đích; nếu không thì bỏ ý tưởng, đừng thêm việc cho dài ra.

Ý tưởng phải hợp với mục tiêu và pattern của dự án. Viết `ISSUE.md` như cách một người dùng tạo issue:
- title;
- người dùng đang muốn làm gì;
- một ví dụ nhỏ, có hành vi hiện tại và hành vi mong đợi;
- vì sao hành vi mong đợi suy ra được từ docs, spec hoặc các tính năng đã có.

Chỉ lưu ở local, không bao giờ đăng lên GitHub.

**3. Kiểm tra trùng.** Lập danh sách từ khóa:
- tên tính năng và các từ đồng nghĩa;
- cú pháp hoặc option mà người dùng viết;
- tên hàm và kiểu mà thay đổi đụng tới;
- thông báo lỗi hiện tại.

Clone đầy đủ repo (không clone nông) tại commit được pin, rồi chạy từng bước kiểm tra với tất cả từ khóa:

| # | Kiểm tra | Cách làm | Bỏ khi |
|---|---|---|---|
| 1 | code đã có trong repo | `code_check.sh <clone> "từ khóa"...`, rồi đọc đường đi của code | đã chạy được, toàn phần hay một phần, hoặc nằm sau flag hay plugin |
| 2 | từng bị gỡ có chủ đích | `code_check.sh` (commit thêm hoặc gỡ từ khóa); mở các commit đó ra đọc | đã bị gỡ, revert hoặc deprecate có chủ đích |
| 3 | PR theo từ khóa | `dup_search.sh owner/repo "từ khóa"...` | có PR ở bất kỳ trạng thái nào (kể cả draft) làm việc này |
| 4 | code của các PR khác | `pr_code_check.sh owner/repo --grep "<định danh>" <đường dẫn>`, rồi `gh pr diff <n>` | code của một PR làm cùng cơ chế, dù đặt tên khác; hoặc có PR đang mở viết lại chính các file đó |
| 5 | issue tương tự | các issue từ `dup_search.sh`; chạy `issue_check.sh show owner/repo <n>` cho từng issue | issue có PR ở bất kỳ trạng thái nào, bị đóng `not_planned`, có nhãn wontfix, hoặc maintainer đã nói không |
| 6 | quyết định thiết kế | Discussions (có trong `dup_search.sh`), RFC, roadmap, CONTRIBUTING, mục non-goals | đã có quyết định bác ý tưởng |
| 7 | hệ sinh thái | plugin và package chính thức, các fork phổ biến, dự án anh em | người dùng được chỉ sang một package có sẵn, hoặc có bản cài đặt công khai chép gần nguyên được |
| 8 | project này | `grep -ril "owner/repo" tasks/*/*/TASK.md tasks/*/*/README.md` rồi so với các task đó | đã có task khác làm cùng hành vi hoặc cùng cơ chế |

Các script nằm trong `.claude/skills/task-generator/scripts/`. Ghi từng bước kiểm tra vào `TASK.md`: từ khóa hoặc đường dẫn đã dùng, kết quả, và bằng chứng (link, SHA, file:dòng).

**4. Đưa ra 3–5 ứng viên.** Với mỗi ứng viên, nêu:
- thông tin repo, kèm slot (toàn platform đã dùng / 50) và ngày kiểm;
- title của issue và chỗ thiếu mà nó dựa vào;
- các tầng phải sửa, và câu trả lời P1–P4 / G10, G13–G15: danh sách ngữ cảnh kèm hệ con, oracle ngoài, thời gian một vòng thử, bản cài đặt đầu tiên sai ở đâu;
- kết quả kiểm tra trùng;
- rủi ro, cùng ước lượng thật lòng về độ khó và độ dài run.

**5. Chọn bằng đo, không bằng dự đoán.** Các cổng bên dưới chỉ để loại ứng viên rõ là hỏng. Dự đoán độ dài run đã sai 12/12 lần (mọi task đều qua cổng phạm vi rồi dừng ở 40K–187K). Chỉ pilot ứng viên qua cả G13–G15 (P1–P3); ứng viên thiếu một trong ba thì không tốn rollout cho nó, kể cả khi người dùng muốn thử nhiều (đợt 2026-12-10 pilot 3 ý tưởng thiếu P1/P3, cả ba < 250K). Vì vậy, với 2–3 ứng viên tốt nhất (người dùng chọn, hoặc tự chọn khi đã được giao toàn quyền), chỉ viết `description.md`, `task.json` và Dockerfile, rồi rollout thử từng cái (mục "Rollout thử" trong `SKILL.md`). Chỉ ứng viên đạt ≥ 250K mới được viết test và solution. Viết test và solution tốn khoảng 2,5 giờ cho mỗi task, còn rollout thử chỉ tốn 7–30 phút.

### Cổng đủ điều kiện trước khi viết v1

Rút từ `docs/CHECKLIST.md` mục 1, 2 và 6 (các lỗi thật của những task trước). Một ứng viên chưa qua cổng thì chưa viết `TASK.md`; mỗi dòng ghi PASS/RISK/DROP kèm bằng chứng vào `TASK.md`.

| # | Câu hỏi | DROP hoặc RISK khi |
|---|---|---|
| G1 | Phần lõi có mẫu sẵn để chép ở tầng, định dạng hay phiên bản bên cạnh trong repo không? | Có thì DROP: networknt Draft 3 chép Draft 4 (126K), thymeleaf TEXT chép markup (81K), pkl Kotlin chép Java (109K) đều quá ngắn khi rollout local |
| G2 | Phần lõi port được từng dòng từ implementation tham chiếu (C Lua, source của spec, SWI/Scryer) không? | Có thì RISK cao, thường bị Scope Gate đánh "publicly-solved" (go-lua `debug.*`) |
| G3 | Có PR hoặc branch làm cùng tính năng trên fork không, kể cả commit cũ trên nhánh của fork? Đã rà fork mới push và `gh search code` chưa? | Có, và phủ được khoảng ≥ 50% hành vi sẽ test: DROP ngay, không chỉ ghi rủi ro. Scope Gate drop "publicly-solved" với fastjsonschema (PR fork phủ 43/63 test), myst (PR mở 9/16), xgo-static-members (commit fork 5/7) |
| G4 | `all_used` > 0 không? | RISK: đã có bài nộp ẩn, thường nhắm đúng chỗ thiếu hiển nhiên nhất (bramble 4/50, cả 5 bài đều là `@defer`); kiểm trùng GitHub không thấy được chúng. Chỉ là cảnh báo, vì Scope Gate đo theo dòng code. `all_used` = 0 cũng **không** có nghĩa là chưa ai làm: goawk 0/50 (2026-12-10) vẫn bị Scope Gate drop "derivative" 44,7% vì một bài cũ làm đúng ý tưởng vị trí lỗi runtime. Repo có nhiều fork mới push dạng benchmark là dấu hiệu đã bị khai thác. Ý tưởng là **chỗ thiếu hiển nhiên nhất** của repo (caveat trong README, danh sách known-fail, TODO duy nhất) thì coi như đã có người làm (otto "most visible gap" drop duplicate) |
| G5 | Ý tưởng có đúng kiểu "chỗ thiếu hiển nhiên", "thêm một dialect hay phiên bản spec", hay có bộ test chính thức sẵn không? | RISK: dễ có lối tắt; rollout local kiểm trước khi tốn rollout platform |
| G6 | **Phạm vi kiến trúc**: liệt kê các tầng hoặc hệ con thay đổi phải đi qua (file hoặc package thật, đã mở ra đọc). Có ≥ 3 tầng, mỗi tầng bắt buộc cho cùng một mục đích, và không tầng nào có mẫu sẵn để chép không? | Ít hơn 3 tầng, hoặc một tầng chỉ để cho đủ số: DROP, hoặc mở rộng ý tưởng theo hướng cắt ngang (hai tính năng tương tác, một thuộc tính đi từ đầu vào đến đầu ra qua nhiều giai đoạn). Không gộp thêm việc không liên quan |
| G7 | **Phạm vi hành vi**: hành vi mô tả có là 1–2 nhóm quy tắc đóng, nêu được trong ≤ 15 mệnh đề và ≤ 330 từ không? | Không thì thu hẹp phần *hành vi* (jedi: ngữ nghĩa rộng, dính "too many requirements"), không thu hẹp phần *tầng phải sửa*. Hai phạm vi này độc lập: hành vi hẹp mà đi qua nhiều tầng là loại task cần tìm |
| G8 | Repo nổi tiếng hay đã kín slot? | RISK: ưu tiên repo 500–3.000 stars thuộc mảng có chiều sâu |
| G9 | Thư viện nền hoặc framework mà repo dùng đã có sẵn phần nặng nhất chưa (transport, parser, codec, middleware)? | Có thì DROP: bramble `@defer` dùng lại transport `MultipartMixed` của gqlgen, chỉ còn 170K. Mở dependency chính ra đọc trước khi chọn |
| G10 | **Lần thử đầu sai thế nào**: viết ra bản cài đặt hợp lý đầu tiên mà agent sẽ làm sau khi đọc description và grep repo. Nó sai ở đâu, và agent phát hiện bằng cách nào? | DROP nếu bản đầu tiên đã đúng, hoặc nếu chỗ sai thấy được chỉ bằng đọc code. Cần ≥ 2 chỗ sai độc lập, mỗi chỗ chỉ lộ khi build và chạy (output sai, crash, mismatch). 9 task FAIL đều qua G6 nhưng hỏng ở đây: agent chạy test 0–9 lần, gần như không đỏ (manifold 21 lần, 0 đỏ) |
| G11 | Tính năng một chiều, thêm một nhánh vào luồng sẵn có, hay phải thay đổi cách các tầng phối hợp với nhau (thứ tự, trạng thái chung, hai tính năng tác động lên nhau)? | Một chiều thì RISK cao. Số dòng solution không nói lên độ dài: 157–594 dòng đều ra 78K–187K |
| G12 | Prechecks `sequence_length_prediction` của platform dự đoán Orion bao nhiêu? | Mốc 200K của prechecks thấp hơn mốc nộp bài 256K. Có WARNING (< 200K) thì DROP, không tốn Scope Gate: globstar 195K → local 56K, icalendar 199K → 135K. PASS không bảo đảm gì: 9 task PASS dự đoán rồi local 56K–187K |
| G13 | **Phủ khắp (P1)**: liệt kê ≥ 6 ngữ cảnh mà khái niệm phải đúng, mỗi ngữ cảnh kèm file/hệ con riêng xử lý nó. Có một hook chung (một hàm, một thư mục) mà sửa ở đó là phủ hết không? | < 6 ngữ cảnh, hoặc có hook chung, hoặc đọc một thư mục là thấy hết điểm cần sửa: DROP (bramble-serial, gotreesitter-injection, llgo-deadlock) |
| G14 | **Vòng thử đắt (P3)**: một vòng sửa→build→chạy→thấy kết quả mất bao lâu trong image? Có phải build lại compiler/codegen không? | Vài giây (một `go test`, một lần chạy Python): RISK cao; chỉ giữ khi G13 và G15 rất mạnh. llgo int128: mỗi vòng build lại compiler + LLVM link |
| G15 | **Oracle ngoài (P2)**: đúng/sai do chuẩn nào ngoài repo quyết định (clang, gc, CPython, node)? Description có đưa sẵn ví dụ vào/ra đầy đủ cho mọi ngữ cảnh không? | Không có oracle ngoài, hoặc oracle nằm sẵn trong description/stdlib để agent chép thành test: DROP (bramble-partial, icalendar). Oracle trong image mà mỗi lần so chỉ mất khoảng 1 s cũng yếu: agent tự fuzz tới khi khớp (brython fuzz 400 chương trình 247K, sonic jsonv2 270K, tinygrad NumPy 279K) |
| G16 | Plagiarism Review trong prechecks có `similar_idea` ≥ 0.6 với hành vi test trùng phần lõi không? | RISK cao derivative (goawk 0.607 → drop 44,7%; pkl-recursive 0.847). `isOlder` cùng tính năng nhưng cài đặt khác thì không sao (bramble-defer PASS 0%) |
| G17 | Có task của chính mình trên cùng repo và cùng tầng không? | RISK derivative với chính mình (llgo-c-bitfields sau llgo-c-union); xếp sau, đổi tầng |
| G18 | Ngữ nghĩa có đóng không, hay là "như type checker", "mọi dạng chuyển kiểu"? | Mở thì DROP hoặc thu hẹp: mỗi vòng Solution Quality tìm thêm một biến thể, và task dao động giữa quá dễ và quá khó (jedi, gopherjs-pointer ≥ 9 vòng SQ) |

### Bài học từ các task đã rollout local (cập nhật khi có thêm)

| Task | Sequence length | Vì sao ngắn |
|---|---|---|
| thymeleaf-text-fragments | 81K | chép handler của markup |
| pkl-codegen-self-types | 109K | chép từ phần Java sang Kotlin |
| networknt-draft3 | 126K | chép Draft 4 |
| bramble-defer | 170K | gqlgen có sẵn transport; luồng boundary step chỉ đường |
| icalendar-vtimezone-resolution | 135K | gói trong một package `timezone/`, có oracle `zoneinfo` của stdlib để tự kiểm |
| globstar-module-resolution | 56K | module mới độc lập, API đã nêu tên trong description, không phải đọc codebase |
| codechecker-report-fixits | 87K | 5 file ở 4 tầng nhưng mỗi tầng vài dòng theo mẫu notes có sẵn; xong trong 4 phút |
| manifold-ext-optional-params | 187K | đọc hiểu javac plugin tốn 2/3 run (sửa đầu ở call 50), nhưng đường xử lý params có sẵn được tái dùng qua stub; build Maven nhanh, không lần test nào đỏ; xong trong 14 phút |
| pkl-recursive-typealias (pilot, chưa Scope Gate) | 78K | "kiểm chu trình" chỉ là một điểm quyết định: một bộ đếm độ sâu type-argument là đủ; tầng VmType mà solution đụng không bị test ép; 8 phút |
| llgo-trimpath | 163K | cùng repo với task accepted, vòng build đắt (32 phút), agent sửa 13 file đúng tầng; nhưng chỉ là thay chuỗi đường dẫn ở các điểm phát tìm được bằng grep, không có lỗi chỉ lộ khi chạy |
| gotreesitter-injection-ranges | 98K | tính năng có đặc tả và thuật toán chuẩn ở upstream (tree-sitter injection ranges); parser, highlighter, grammar đều gọi chung một hàm agent viết một lượt; 7 phút |
| bramble-serial-mutations (pilot) | 40K | "tuần tự hoá một luồng đang song song": agent viết hẳn đường thực thi riêng cho mutation nên né hết bẫy runtime của đường cũ (ctx bị huỷ, channel treo); 2 file, 1 phút |
| bramble-partial-errors (pilot) | 52K | có lỗi chỉ lộ khi chạy, nhưng vòng `go test` vài giây và description đưa ví dụ vào/ra đầy đủ: agent chép ví dụ thành test, 2 lần đỏ là xong; 2 phút |
| llgo-deadlock-detection (pilot) | 181K | đúng dạng "lỗi chỉ lộ khi chạy" và chạm 5 hệ con của runtime (14 file, 986 dòng), agent lặp build/chạy 52 lần; nhưng chỉ sửa runtime, không build lại compiler, agent thấy hết phạm vi bằng cách đọc `runtime/` và xử lý các bẫy ngay khi viết (0 lần test đỏ); 34 phút. Cần `ROLLOUT_MEMORY=6g` với llgo (3 GB bị kẹt) |
| gopherjs-runtime-errors (pilot) | 142K | oracle gc ngay trong image, nhưng các ngữ cảnh là điểm phát lỗi grep được và thông báo gc có sẵn trong GOROOT `runtime/error.go` để chép; 7 file một lượt, 1 lần test đỏ; 22 phút (thiếu P1 thật) |
| brython-exception-context (pilot) | 248K | đủ P1, P2, P4 (stack trạng thái exception qua 10+ ngữ cảnh, 77 lần chạy, 57 lần sửa) nhưng P3 yếu (~1 s/vòng) và oracle CPython nằm trong image: agent tự fuzz ~400 chương trình tới khi khớp; 51 phút, cận ngưỡng |
| sonic-inline-fields (pilot) | 270K | oracle jsonv2 trong image, `go test` vài giây, agent so ~150 ca; đề xuất Mode A |
| tinygrad-complex-dtypes (pilot) | 279K | không phải build, oracle NumPy, agent tự tạo hook chung `IMAG/COMPLEX` |
| jpype-generic-conversions (pilot, không hợp lệ) | 144K | Dockerfile: agent non-root không ghi được `_jpype.so`; run không đo được gì |
| llgo-c-union (pilot v2, đạt) | 259K | khái niệm mới (union) đi qua layout, cabi, static init, equal/hash, GC, reflect/libffi; 21 lần build lại compiler, 78 lần chạy, 4 lần test đỏ, 26 file; 77 phút. Đủ P1–P4 |
| (đối chứng) llgo `//llgo:link` int128, accepted | Vega 576K, Orion 441K | mỗi vòng thử phải build compiler và link qua LLVM; lỗi chỉ lộ khi chạy chương trình đã biên dịch. Solution 1.665 dòng / 34 file ở 6 hệ con (cl, ssa, cabi, build, runtime, reflect); test 25 file, mỗi file một ngữ cảnh. Vega: 47 lần llgo build/run, 13 lần build lại compiler, 6 lần so với clang |

Mẫu chung: agent đọc, viết một lượt, chạy test tự viết thấy xanh rồi dừng. Đây là lỗi của ý tưởng, không phải của description.
- **Không làm run dài:**
  - số tầng trên giấy (codechecker 4 tầng, 87K; llgo-deadlock 5 hệ con, 181K);
  - repo lớn và khó đọc (manifold 187K: đọc tốn 2/3 run, nhưng build xong là xanh);
  - vòng build đắt mà không có lỗi lúc chạy (llgo-trimpath 32 phút, 163K);
  - lỗi lúc chạy mà vòng thử rẻ và ví dụ trong description đủ làm oracle (bramble-partial 52K);
  - solution dài (157–986 dòng, tất cả dưới 190K).
- **Làm run ngắn chắc chắn:**
  - có mẫu để chép (thymeleaf, pkl-codegen, networknt);
  - thuật toán chuẩn ở upstream (gotreesitter);
  - một điểm quyết định (pkl-recursive-typealias);
  - module độc lập (globstar);
  - thư viện nền làm sẵn phần nặng (bramble).
- **Thứ duy nhất đã cho run dài:** lỗi chỉ lộ khi chạy chương trình, trong một vòng build và chạy đắt (llgo int128). Tìm ý tưởng có cùng tính chất đó: đúng/sai phụ thuộc vào hành vi máy hay runtime mà không đọc ra được từ code.
- **Dạng của int128 (dùng làm khuôn):** một khái niệm mới phải đúng **ở mọi nơi** giá trị đi qua (phép toán, layout, ABI, static init, map, panic, reflect, generic, type cục bộ). Agent không grep ra được hết các nơi đó, chỉ phát hiện từng nơi khi chạy chương trình và so với oracle ngoài repo (clang, gc, CPython). Lỗi chỉ lộ khi chạy mà vòng chạy rẻ, hoặc ví dụ trong description đã là oracle đầy đủ, thì không đủ (bramble 40–52K).
- **Description theo khuôn int128 (311 từ, accepted):** câu yêu cầu + một ví dụ cú pháp; một bất biến rộng ("là named type bình thường nên giá trị phải nguyên vẹn ở mọi nơi named type được dùng") kèm danh sách ngữ cảnh test sẽ kiểm; oracle ngoài ("cùng kết quả với chương trình C tương đương build bằng `clang`", chỗ Go và C khác thì theo Go); đoạn loại trừ chỉ thêm ở các vòng sau khi check chỉ ra cần (không viết sẵn ở bản pilot, xem `description.md`, mục "Đoạn loại trừ"). Không liệt kê từng hành vi kiểu spec, không đưa ví dụ vào/ra đầy đủ để agent chép thành test.

