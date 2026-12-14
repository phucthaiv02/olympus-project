---
name: task-generator
description: Tạo task lập trình từ một repo GitHub thật và một issue do skill tự viết (không lấy từ GitHub) - gồm repo, commit được pin, ISSUE.md, title, category và description viết bằng tiếng Việt trước rồi dịch sang tiếng Anh qua API dịch. Chỉ tìm repo và ý tưởng mới khi task trước bị reject (trùng, đã có người làm, bị maintainer từ chối, repo không hợp lệ, quá nhỏ); còn lại thì sinh lại task và description theo findings của các bước check và review trước. Dùng khi người dùng muốn tạo task mới, nói "tạo task", "generate task", "tìm repo", "tìm issue", "tạo issue", "nghĩ ý tưởng task", "tìm kiếm repo phù hợp", "mô tả task", "viết task prompt", "viết description", "viết lại description", "task bị reject", "sửa task theo lỗi", muốn ý tưởng task đủ khó cho các coding agent mạnh, hoặc muốn kiểm tra một repo hay ý tưởng có hợp lệ không (stars, license, hoạt động, PR đã có, trùng lặp) - kể cả khi không nói "generate".
---

# Task generator

Kết quả: một commit được pin của repo, một issue tự viết (`ISSUE.md`), title, category và description. Test, solution và môi trường làm sau. `quality-check` và `fp-check` sẽ soát các phần đó, và findings của chúng đưa task quay lại đây.

Nói chuyện với người dùng bằng ngôn ngữ của họ. Description viết bằng tiếng Việt trước, rồi dịch sang tiếng Anh.

## Task tốt là gì

Người giải chỉ có repo và description. Một task tốt phải:
- **khó**: model mạnh nhất giải được nhiều nhất khoảng 1/4 số run, nhưng phải có model giải được ít nhất một lần;
- **run dài vì phải thử sai nhiều vòng**: đây là yếu tố quyết định độ dài run (cần ≥ 256K cho Orion, ≥ 500K khi rollout local). Agent dừng ngay khi test tự viết của nó xanh, nên run chỉ dài khi bản cài đặt đầu tiên hợp lý vẫn **sai khi chạy**, và agent chỉ phát hiện ra bằng cách build, chạy, đọc kết quả sai rồi sửa, lặp nhiều lần. 12/12 ý tưởng đã rollout đều dừng ở 40K–187K; task duy nhất dài (llgo int128, 576K/441K) có đủ **bốn tính chất cùng lúc** (mục "Dạng ý tưởng cần tìm"), còn mỗi task thất bại thiếu ít nhất một;
- **phạm vi rộng theo kiến trúc**: thay đổi cắt ngang ≥ 3 tầng hoặc hệ con, mỗi tầng một vai trò bắt buộc cho cùng một mục đích, và không có mẫu sẵn để chép. Đây là điều kiện cần (để không bị chép), không phải điều kiện đủ: codechecker 4 tầng 87K, llgo-deadlock 5 hệ con 181K;
- **một mục đích**: chỉ một thay đổi thống nhất. Không gộp các phần không liên quan, và không nhồi việc thừa để task khó hơn hay dài hơn;
- **công bằng**: một developer chỉ đọc description và repo là làm được mà không phải đoán. Mọi hành vi test kiểm tra đều được nêu trong description hoặc suy ra được từ quy ước của repo;
- **mới và hợp repo**: chưa ai làm, chưa bị từ chối, maintainer sẽ chấp nhận, và repo còn nhiều slot trên platform;
- **test được offline**: không cần mạng, không phụ thuộc thời gian hay ngẫu nhiên.

## Chọn mode

| Tình huống | Mode |
|---|---|
| chưa có task | A |
| task bị reject: trùng, đã có người làm, bị từ chối, từng bị gỡ có chủ đích, repo không hợp lệ, không hợp repo, hoặc quá nhỏ mà không có hướng làm sâu hơn | A, với repo hoặc ý tưởng khác |
| task có findings nhưng ý tưởng vẫn giữ được | B |

Nếu task đã có, đọc `CHECK-LOG.md` của task trước. Xử lý mọi finding HIGH. Xử lý cả MEDIUM, trừ khi nó mâu thuẫn với một finding chặt hơn. Không đưa lại thứ mà vòng trước đã bỏ. Nếu không chắc một finding có phải là reject hay không, chọn B và nói lý do.

## Mode A: tạo task mới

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

**Brief cho subagent tìm ý tưởng.** Luôn gửi kèm: (1) đường dẫn task mẫu `platform-trajectories/llgo/content/` (description, solution, test) và yêu cầu đọc trước; (2) bảng P1–P4 ở trên; (3) danh sách ý tưởng đã thử hoặc đã loại trên repo đó (từ bảng bài học và các `TASK.md`); (4) yêu cầu báo cho mỗi ý tưởng: danh sách ngữ cảnh P1 kèm file/hệ con của từng ngữ cảnh, oracle P2, ước lượng thời gian một vòng P3, ≥ 3 cách sai lúc chạy P4, kiểm trùng, rủi ro "derivative" so với các task đã có trên repo. Subagent không chạy được code trên host này (Windows Application Control chặn binary của `go test`); mọi hành vi hiện tại phải ghi là "chưa kiểm" cho tới pilot.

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
| 8 | project này | `grep -ril "owner/repo" */TASK.md */*/TASK.md` rồi so với các task đó | đã có task khác làm cùng hành vi hoặc cùng cơ chế |

Các script nằm trong `.claude/skills/task-generator/scripts/`. Ghi từng bước kiểm tra vào `TASK.md`: từ khóa hoặc đường dẫn đã dùng, kết quả, và bằng chứng (link, SHA, file:dòng).

**4. Đưa ra 3–5 ứng viên.** Với mỗi ứng viên, nêu:
- thông tin repo, kèm slot (toàn platform đã dùng / 50) và ngày kiểm;
- title của issue và chỗ thiếu mà nó dựa vào;
- các tầng phải sửa, và câu trả lời P1–P4 / G10, G13–G15: danh sách ngữ cảnh kèm hệ con, oracle ngoài, thời gian một vòng thử, bản cài đặt đầu tiên sai ở đâu;
- kết quả kiểm tra trùng;
- rủi ro, cùng ước lượng thật lòng về độ khó và độ dài run.

**5. Chọn bằng đo, không bằng dự đoán.** Các cổng bên dưới chỉ để loại ứng viên rõ là hỏng. Dự đoán độ dài run đã sai 12/12 lần (mọi task đều qua cổng phạm vi rồi dừng ở 40K–187K). Chỉ pilot ứng viên qua cả G13–G15 (P1–P3); ứng viên thiếu một trong ba thì không tốn rollout cho nó, kể cả khi người dùng muốn thử nhiều (đợt 2026-12-10 pilot 3 ý tưởng thiếu P1/P3, cả ba < 250K). Vì vậy, với 2–3 ứng viên tốt nhất (người dùng chọn, hoặc tự chọn khi đã được giao toàn quyền), chỉ viết `description.md`, `task.json` và Dockerfile, rồi rollout thử từng cái (mục "Rollout thử"). Chỉ ứng viên đạt ≥ 250K mới được viết test và solution. Viết test và solution tốn khoảng 2,5 giờ cho mỗi task, còn rollout thử chỉ tốn 7–30 phút.

### Cổng đủ điều kiện trước khi viết v1

Rút từ `docs/CHECKLIST.md` mục 1, 2 và 6 (các lỗi thật của những task trước). Một ứng viên chưa qua cổng thì chưa viết `TASK.md`; mỗi dòng ghi PASS/RISK/DROP kèm bằng chứng vào `TASK.md`.

| # | Câu hỏi | DROP hoặc RISK khi |
|---|---|---|
| G1 | Phần lõi có mẫu sẵn để chép ở tầng, định dạng hay phiên bản bên cạnh trong repo không? | Có thì DROP: networknt Draft 3 chép Draft 4 (126K), thymeleaf TEXT chép markup (81K), pkl Kotlin chép Java (109K) đều quá ngắn khi rollout local |
| G2 | Phần lõi port được từng dòng từ implementation tham chiếu (C Lua, source của spec, SWI/Scryer) không? | Có thì RISK cao, thường bị Scope Gate đánh "publicly-solved" (go-lua `debug.*`) |
| G3 | Có PR hoặc branch làm cùng tính năng trên fork không? Đã rà fork mới push và `gh search code` chưa? | Có thì DROP ngay, không chỉ ghi rủi ro (fastjsonschema `unevaluated*`) |
| G4 | `all_used` > 0 không? | RISK: đã có bài nộp ẩn, thường nhắm đúng chỗ thiếu hiển nhiên nhất (bramble 4/50, cả 5 bài đều là `@defer`); kiểm trùng GitHub không thấy được chúng. Chỉ là cảnh báo, vì Scope Gate đo theo dòng code. `all_used` = 0 cũng **không** có nghĩa là chưa ai làm: goawk 0/50 (2026-12-10) vẫn bị Scope Gate drop "derivative" 44,7% vì một bài cũ làm đúng ý tưởng vị trí lỗi runtime. Repo có nhiều fork mới push dạng benchmark là dấu hiệu đã bị khai thác |
| G5 | Ý tưởng có đúng kiểu "chỗ thiếu hiển nhiên", "thêm một dialect hay phiên bản spec", hay có bộ test chính thức sẵn không? | RISK: dễ có lối tắt; rollout local kiểm trước khi tốn rollout platform |
| G6 | **Phạm vi kiến trúc**: liệt kê các tầng hoặc hệ con thay đổi phải đi qua (file hoặc package thật, đã mở ra đọc). Có ≥ 3 tầng, mỗi tầng bắt buộc cho cùng một mục đích, và không tầng nào có mẫu sẵn để chép không? | Ít hơn 3 tầng, hoặc một tầng chỉ để cho đủ số: DROP, hoặc mở rộng ý tưởng theo hướng cắt ngang (hai tính năng tương tác, một thuộc tính đi từ đầu vào đến đầu ra qua nhiều giai đoạn). Không gộp thêm việc không liên quan |
| G7 | **Phạm vi hành vi**: hành vi mô tả có là 1–2 nhóm quy tắc đóng, nêu được trong ≤ 15 mệnh đề và ≤ 330 từ không? | Không thì thu hẹp phần *hành vi* (jedi: ngữ nghĩa rộng, dính "too many requirements"), không thu hẹp phần *tầng phải sửa*. Hai phạm vi này độc lập: hành vi hẹp mà đi qua nhiều tầng là loại task cần tìm |
| G8 | Repo nổi tiếng hay đã kín slot? | RISK: ưu tiên repo 500–3.000 stars thuộc mảng có chiều sâu |
| G9 | Thư viện nền hoặc framework mà repo dùng đã có sẵn phần nặng nhất chưa (transport, parser, codec, middleware)? | Có thì DROP: bramble `@defer` dùng lại transport `MultipartMixed` của gqlgen, chỉ còn 170K. Mở dependency chính ra đọc trước khi chọn |
| G10 | **Lần thử đầu sai thế nào**: viết ra bản cài đặt hợp lý đầu tiên mà agent sẽ làm sau khi đọc description và grep repo. Nó sai ở đâu, và agent phát hiện bằng cách nào? | DROP nếu bản đầu tiên đã đúng, hoặc nếu chỗ sai thấy được chỉ bằng đọc code. Cần ≥ 2 chỗ sai độc lập, mỗi chỗ chỉ lộ khi build và chạy (output sai, crash, mismatch). 9 task FAIL đều qua G6 nhưng hỏng ở đây: agent chạy test 0–9 lần, gần như không đỏ (manifold 21 lần, 0 đỏ) |
| G11 | Tính năng một chiều, thêm một nhánh vào luồng sẵn có, hay phải thay đổi cách các tầng phối hợp với nhau (thứ tự, trạng thái chung, hai tính năng tác động lên nhau)? | Một chiều thì RISK cao. Số dòng solution không nói lên độ dài: 157–594 dòng đều ra 78K–187K |
| G12 | Prechecks `sequence_length_prediction` của platform dự đoán Orion bao nhiêu? | Mốc 200K của prechecks thấp hơn mốc nộp bài 256K. Dự đoán dưới 256K (icalendar ~199K, globstar ~195K) là RISK chứ không phải PASS; không thay được rollout local |
| G13 | **Phủ khắp (P1)**: liệt kê ≥ 6 ngữ cảnh mà khái niệm phải đúng, mỗi ngữ cảnh kèm file/hệ con riêng xử lý nó. Có một hook chung (một hàm, một thư mục) mà sửa ở đó là phủ hết không? | < 6 ngữ cảnh, hoặc có hook chung, hoặc đọc một thư mục là thấy hết điểm cần sửa: DROP (bramble-serial, gotreesitter-injection, llgo-deadlock) |
| G14 | **Vòng thử đắt (P3)**: một vòng sửa→build→chạy→thấy kết quả mất bao lâu trong image? Có phải build lại compiler/codegen không? | Vài giây (một `go test`, một lần chạy Python): RISK cao; chỉ giữ khi G13 và G15 rất mạnh. llgo int128: mỗi vòng build lại compiler + LLVM link |
| G15 | **Oracle ngoài (P2)**: đúng/sai do chuẩn nào ngoài repo quyết định (clang, gc, CPython, node)? Description có đưa sẵn ví dụ vào/ra đầy đủ cho mọi ngữ cảnh không? | Không có oracle ngoài, hoặc oracle nằm sẵn trong description/stdlib để agent chép thành test: DROP (bramble-partial, icalendar) |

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
- **Description theo khuôn int128 (311 từ, accepted):** câu yêu cầu + một ví dụ cú pháp; một bất biến rộng ("là named type bình thường nên giá trị phải nguyên vẹn ở mọi nơi named type được dùng") kèm danh sách ngữ cảnh test sẽ kiểm; oracle ngoài ("cùng kết quả với chương trình C tương đương build bằng `clang`", chỗ Go và C khác thì theo Go); đoạn loại trừ chỉ thêm ở các vòng sau khi check chỉ ra cần (không viết sẵn ở v1, xem mục "Viết description"). Không liệt kê từng hành vi kiểu spec, không đưa ví dụ vào/ra đầy đủ để agent chép thành test.

Sau cổng, `task.json` dùng mã viết thường (`"language": "go"`, `"category": "feature_request"`).

## Mode B: sinh lại theo findings

Chuyển mỗi finding thành một thay đổi, nhưng giữ nguyên repo, commit và ý tưởng cốt lõi. Nếu phạm vi thay đổi thì sửa cả `ISSUE.md`, giữ bản cũ thành `ISSUE.vN.md`.

| Finding | Cách sửa |
|---|---|
| quá nhiều yêu cầu | bỏ hẳn một nhóm (test và solution cũng bỏ theo), hoặc gộp các hành vi liên quan thành một quy tắc |
| chỉ cách làm, nêu tên chi tiết nội bộ | viết lại thành hành vi cuối |
| test kiểm tra điều không được nêu, hoặc run bị fail oan | nêu thành một quy tắc chung nếu nó thuộc về yêu cầu; nếu không thì nới test |
| run pass nhưng sai hành vi, hoặc một quy tắc còn mơ hồ | nêu rõ quy tắc đó, thường bằng cách mở rộng một câu đã có |
| description hứa nhiều hơn những gì test kiểm tra | thu hẹp lại |
| quá dễ, hoặc run 250K–500K | đào sâu chính thay đổi đó theo `evaluation.md`: thêm một trường hợp mà bản cài đặt hiện tại của agent sẽ sai khi chạy (G10), không thêm tầng hay mệnh đề chỉ để dài. Không thêm phần không liên quan |
| run < 250K | Mode A. Đào sâu description không cứu được run mà agent xanh ngay lần đầu |
| quá khó | trước hết loại trừ khả năng có câu viết mơ hồ; sau đó bỏ quy tắc hiếm nhất, hoặc nêu quy tắc khó nhất rõ hơn |

## Viết description

1. Viết `description_vi.md` bằng tiếng Việt.
2. Dịch và chạy bước kiểm tra tự động: `uv run --no-project .claude/skills/task-generator/scripts/make_description.py description_vi.md --out description.md --title "<title>"`. Máy không có `uv` thì chạy cùng script bằng `python`.
3. Đọc bản tiếng Anh để tìm lỗi nghĩa. Sửa ở bản tiếng Việt rồi dịch lại. Chỉ sửa tay những chỗ gtx dịch sai nghĩa (theo `docs/CHECKLIST.md` mục 2); giữ bản gtx thô ở `desc-vi/description.gtx-raw.md` và ghi các chỗ đã sửa tay vào `TASK.md`. gtx dịch tệ với câu dài và thuật ngữ "hợp nhất"; chia câu ngắn trước khi sửa tay.
4. Liệt kê các mệnh đề yêu cầu (giới hạn ở `.claude/skills/_shared/desc_limits.env`; `make_description.py` đã báo sẵn số từ và số mệnh đề gần đúng).
5. Đọc lại với vai người giải chỉ có repo: có làm được mà không phải đoán không?

Quy tắc:
- **Chỉ mô tả hành vi cuối.** Mô tả điều người dùng quan sát được, không mô tả cách làm. Không gợi ý hướng giải. Chỉ nêu tên những thứ người giải không thể tự biết, ví dụ hàm, option hay cú pháp public mà feature mới thêm vào và test sẽ gọi. Không nêu tên class, file hay helper nội bộ.
- **Yêu cầu rõ ràng.** Mỗi câu là một yêu cầu chắc chắn. Không viết "you can", "may", "could", "optionally"; hãy quyết định rồi nói thẳng.
- **Một mục đích.** Mọi yêu cầu phục vụ cùng một thay đổi. Không có yêu cầu phụ, không thêm gì chỉ để task dài hơn.
- Mở đầu bằng yêu cầu ("Add X to Y", "Fix Z when ..."). Không nêu động cơ, không kể hành vi hiện tại, không viết "mọi thứ khác giữ nguyên".
- **Viết như người dùng báo bug, không viết như spec.** Description kiểu spec (chuỗi quy tắc nối bằng dấu hai chấm và dấu phẩy, câu bị động, liệt kê construct) bị `descriptionQuality` FAIL `ai_generated` dù đã dịch qua gtx (jedi v10, v11, v12; gopherjs v3–v8). Đi từ hiện tượng, một ví dụ cụ thể, kết quả mong muốn.
- Không có câu "chương trình không dùng tính năng này thì không đổi", không nhắc hành vi hiện tại (bị flag HIGH). Test regression lo phần đó.
- **Task Prompt Quality (`descriptionQuality`) với llgo-c-union (2026-12-10):** FAIL `too_prescriptive` (major) 4 lần liền: 3 bản dịch gtx (v2 "Allow the directive…", v3 theo khuôn int128, v4 mở bằng nhu cầu người dùng; lần nào cũng bị trích câu đầu, check chạy 2–5 s) và 1 bản người viết nhưng liệt kê ngữ cảnh chi tiết hơn int128 (từng API `Sizeof/Alignof/Offsetof`, trực tiếp/qua con trỏ, GC; bị trích đúng các câu liệt kê đó). PASS với bản người dùng tự viết, mở đầu "Add the directive …", mô tả cơ chế bằng lời thường (ghi field này đọc field kia, giá trị không đổi dù dùng ở đâu, con trỏ giữ đối tượng) và gói phần còn lại vào câu oracle clang. Khi TPQ FAIL lặp lại với bản gtx, nhờ người dùng tự viết; và giữ danh sách ngữ cảnh ở mức nhóm như int128, không liệt kê từng API.
- **Được phép một đoạn loại trừ ở cuối, theo kiểu int128** (accepted): một đoạn duy nhất liệt kê các hành vi cụ thể kề bên mà test không kiểm, để đóng phạm vi của một bất biến rộng (int128: định dạng bằng fmt, báo lỗi khi directive dùng sai, convert pointer, string↔slice, index trong panic, hằng tính lúc compile). Mỗi mục phải là một hành vi cụ thể mà người giải có thể nghĩ là thuộc bất biến; không viết câu chung chung kiểu "mọi thứ khác không thuộc task", và không rải câu loại trừ lẻ tẻ trong các đoạn khác.
  - **Không loại trừ sớm.** Description v1 và pilot **không có** đoạn loại trừ. Chỉ thêm khi đã có test và solution và một bước check (quality-check, prechecks, Trial QA) chỉ ra description hứa nhiều hơn test; khi đó chỉ loại đúng những mục bị chỉ ra. Lý do: rollout đo trên chính description, loại trừ sớm cắt luôn những ngữ cảnh làm agent phải thử sai (llgo-c-union v1 loại 12 mục, trong đó có callback từ C, field nhúng, union generic; người dùng bỏ ở v2). Mục bị loại không được là ngữ cảnh lõi của P1.
- Không viết câu rộng hơn test và reference làm được; phạm vi theo loại là danh sách đóng. Tránh cụm kỹ thuật nghĩa rộng ("same memory layout").
- Viết thành đoạn văn tự nhiên: không bullet, không heading, không code block, không URL. Inline code dùng được cho tên mà người dùng gõ.
- Nêu mọi edge case mà test kiểm tra (null, rỗng, lỗi, thứ tự ưu tiên, tương tác với tính năng có sẵn), bằng cách gộp thành quy tắc chung chứ không viết mỗi trường hợp một câu. Không hứa nhiều hơn những gì test kiểm tra, và không hứa thông báo lỗi chính xác nếu test không assert.
- Khớp với category (Bug Fix hoặc Feature Request). Không nhắc đến test, agent, "challenge", "quest", "Olympus" hay "Shipd".

## Output

Trong `tasks/draft/<slug>/` (slug kebab-case; bố cục: `../_shared/task-layout.md`), ghi:
- `ISSUE.md`;
- `desc-vi/description_vi.md` và description tiếng Anh. Lưu description tiếng Anh thành phiên bản mới bằng `version.sh save <task> description <file>` rồi `version.sh stage`; bản cũ nằm sẵn trong `version/description/`. Bản tiếng Việt cũ giữ thành `desc-vi/description_vi.vN.md` với N trùng số phiên bản tiếng Anh;
- `README.md` (repo, commit, ngôn ngữ, category, trạng thái, Challenge ID khi có) và `submission/task.json`;
- `TASK.md`, gồm:
  - URL repo, SHA đầy đủ 40 ký tự của commit, issue URL để trống;
  - slot của repo lúc chọn (`all_used/all_cap`, `mine_used/mine_cap`) và ngày kiểm, lấy từ `slots.sh usable`;
  - title, ngôn ngữ, category, description tiếng Anh;
  - bảng kiểm tra trùng;
  - các tầng dự kiến phải sửa, và các hành vi test cần phủ (mỗi hành vi một dòng);
  - danh sách mệnh đề yêu cầu và các rủi ro;
  - khi sinh lại: từng finding và thay đổi đã làm cho nó;
- một entry trong `CHECK-LOG.md` (định dạng chung ở `_shared/check-log.md`, mẫu entry ở `quality-check/references/severity-and-log.md`), gồm:
  - vòng (vòng trước + 1);
  - stage `task-generator` và mode;
  - từng finding và cách đã xử lý;
  - version;
  - phần test và solution phải sửa theo;
  - Next: chạy lại quality check từ đầu.

Sau đó báo người dùng các file nằm ở đâu và bước tiếp theo (mục dưới).

## Rollout thử trước khi viết test và solution

Rollout local chỉ cần `task.json`, `description.md`, `Dockerfile` và bản clone repo; nó không dùng test hay solution và không cần platform. Vì vậy chạy nó **ngay sau khi có description v1**, trước khi tốn công viết test, solution, prechecks và Scope Gate. Đây là bước bắt buộc, kể cả khi giao việc dựng task cho subagent: brief của subagent phải dừng sau rollout thử và báo kết quả, không viết tiếp test và solution. Đêm 2026-12-10 có 6 task được dựng đủ test, solution và tốn 20 token Scope Gate rồi mới biết là quá ngắn; riêng pkl được rollout thử trước nên đỡ được 4 token Scope Gate.

1. Viết Dockerfile **đầy đủ** như bản sẽ nộp: toolchain, dependency đã tải sẵn để build và chạy test offline. Môi trường thiếu thì agent không build hay chạy được, và run đo được sẽ sai lệch.
2. Chạy skill `local-rollout` (`--model "sonnet[1m]"`), viết `evaluation.md`. Đọc `workspace.diff` để biết agent sửa những file nào; `analysis.md` đếm thiếu các file sửa bằng shell (manifold báo 2 file, thật ra 5; gotreesitter báo 0). Máy này chạy mỗi lần một rollout (Docker VM khoảng 8 GB, container mặc định giới hạn 3 GB). Nhiều ứng viên thì chạy nối tiếp, trong lúc chờ thì làm việc khác không cần Docker.
   - Repo nặng (llgo: build compiler + LLVM + chương trình nhiều goroutine) chạy với `ROLLOUT_MEMORY=6g`. Với 3 GB, llgo-deadlock kẹt ở 2,97/3 GiB, CPU 800%, 45 phút không có request mới.
   - Trước khi chạy, xem `docker stats --no-stream`: container khác của máy chiếm nhiều RAM thì báo người dùng. Docker Desktop từng sập giữa run (VM hết RAM); khi đó run không hợp lệ (ghi PARTIAL), mở lại Docker Desktop rồi chạy lại.
   - Theo dõi run dài: sequence length đứng yên > 20 phút trong khi container dùng CPU cao là dấu hiệu kẹt tài nguyên, không phải agent đang nghĩ; báo người dùng và đề xuất huỷ.
3. Đọc `evaluation.md` theo câu hỏi G10: agent có bị test đỏ nhiều vòng không? Nếu bản đầu tiên của agent đã xanh, đào sâu description cũng không cứu được; bỏ ý tưởng.
4. Quyết định theo bảng của `local-rollout`:
   - < 250K: bỏ ý tưởng, Mode A, và chưa viết test hay solution;
   - 250K–500K: Mode B đào sâu theo `evaluation.md`, rồi chạy lại pilot;
   - ≥ 500K: viết test và solution, sang `quality-check`.
5. Ghi entry vào `CHECK-LOG.md` (stage `local rollout (thử trước)`). Nếu sau đó `description.md` và Dockerfile không đổi thì kết quả này vẫn dùng được làm stage 4b; đổi một trong hai thì chạy lại.

Rollout thử tốn khoảng 15–30 phút và 1–2 USD, rẻ hơn nhiều so với một vòng viết test và solution bị bỏ.

## Sau khi có v1

Mỗi bước phải PASS mới sang bước sau:
0. Rollout thử (mục trên).
1. Viết test kèm `test.sh` và solution (Dockerfile đã có từ rollout thử), rồi chạy `quality-check`.
2. Dùng skill `platform-push`: kiểm ở local, push lên platform, chạy prechecks rồi Scope Gate.
3. **Rollout local** (skill `local-rollout`), chỉ sau khi prechecks và Scope Gate trên platform đều pass. Ngưỡng, cách chạy và cách đánh giá nằm trong skill đó. Khi quay lại skill này, đọc `<run>/evaluation.md`: Mode B chỉ đào sâu những chỗ evaluation chỉ ra là còn đào sâu được; Mode A ghi lý do bỏ ý tưởng (ví dụ code có sẵn hay task quá nhỏ) để không chọn lại ý tưởng tương tự.
4. Chỉ khi rollout local PASS mới build image và chạy quality checks, rồi rollout trên platform.
