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
- **sâu**: người giải phải đọc nhiều phần của codebase lớn và nối nhiều tầng với nhau, nên run dài (khoảng 256K token context trở lên). Độ sâu phải đến từ chính thay đổi đó;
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

Nếu danh sách trống hoặc không có repo hợp ngôn ngữ, tìm thêm ứng viên:
- dùng `node .claude/skills/task-generator/scripts/scout.mjs funnel --lang <ngôn ngữ> --topic "<chủ đề>" --out scout.json` (tìm repo, lọc điều kiện, chấm độ sâu, loại issue đã có PR; cần `gh`; kết quả chỉ là bằng chứng sơ bộ) hoặc `gh search repos` và hiểu biết sẵn có; chọn repo có chiều sâu như bản cài đặt ngôn ngữ, query engine, compiler, bundler, thư viện schema và validation, serializer, bản cài đặt giao thức;
- chạy `.claude/skills/task-generator/scripts/repo_check.sh owner/repo ...` và bỏ repo bị `DROP` (license không được phép) hoặc không đạt mức tối thiểu: từ 500 stars, có commit trong 12 tháng gần nhất, ngôn ngữ được hỗ trợ, không bị archive;
- chạy skill `slot-check` cho các repo còn lại, rồi đọc lại `slots.sh usable`.

Ngay trước khi ghi `TASK.md`, chạy `bash .claude/skills/slot-check/scripts/slots.sh need owner/repo`. Nếu repo được in ra (đã hết hạn), kiểm lại bằng `slot-check`. Nếu repo không còn trong `usable`, quay lại bước 1.

**2. Viết issue** (subagent opus/sonnet). Không lấy ý tưởng từ issue trên GitHub, mà rút ra từ chính repo. Đọc README, docs, changelog và kiến trúc, rồi tìm một chỗ thiếu mà chính thiết kế của dự án gợi ra:
- một spec hay chuẩn mà dự án theo nhưng mới làm một phần;
- một khả năng mà tầng này hỗ trợ nhưng tầng bên cạnh thì chưa;
- hai tính năng xử lý cùng một input theo hai cách khác nhau;
- một bug sâu chứng minh được bằng input ngắn;
- `TODO`, hoặc chỗ "not supported" trong code, docs hay thông báo lỗi.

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

**4. Đưa ra 3–5 ứng viên rồi chờ người dùng chọn.** Với mỗi ứng viên, nêu:
- thông tin repo, kèm slot (toàn platform đã dùng / 50) và ngày kiểm;
- title của issue và chỗ thiếu mà nó dựa vào;
- các tầng phải sửa, và vì sao khó;
- kết quả kiểm tra trùng;
- rủi ro, cùng ước lượng thật lòng về độ khó và độ dài run.

## Mode B: sinh lại theo findings

Chuyển mỗi finding thành một thay đổi, nhưng giữ nguyên repo, commit và ý tưởng cốt lõi. Nếu phạm vi thay đổi thì sửa cả `ISSUE.md`, giữ bản cũ thành `ISSUE.vN.md`.

| Finding | Cách sửa |
|---|---|
| quá nhiều yêu cầu | bỏ hẳn một nhóm (test và solution cũng bỏ theo), hoặc gộp các hành vi liên quan thành một quy tắc |
| chỉ cách làm, nêu tên chi tiết nội bộ | viết lại thành hành vi cuối |
| test kiểm tra điều không được nêu, hoặc run bị fail oan | nêu thành một quy tắc chung nếu nó thuộc về yêu cầu; nếu không thì nới test |
| run pass nhưng sai hành vi, hoặc một quy tắc còn mơ hồ | nêu rõ quy tắc đó, thường bằng cách mở rộng một câu đã có |
| description hứa nhiều hơn những gì test kiểm tra | thu hẹp lại |
| quá dễ, hoặc run quá ngắn (kể cả rollout local < 500K) | đào sâu chính thay đổi đó: ngữ nghĩa chặt hơn, hoặc thêm một tầng mà nó phải đi tới. Không thêm phần không liên quan. Nếu repo không đủ sâu thì chuyển sang Mode A |
| quá khó | trước hết loại trừ khả năng có câu viết mơ hồ; sau đó bỏ quy tắc hiếm nhất, hoặc nêu quy tắc khó nhất rõ hơn |

## Viết description

1. Viết `description_vi.md` bằng tiếng Việt.
2. Dịch và chạy bước kiểm tra tự động: `uv run --no-project .claude/skills/task-generator/scripts/make_description.py description_vi.md --out description.md --title "<title>"`.
3. Đọc bản tiếng Anh để tìm lỗi nghĩa. Sửa ở bản tiếng Việt rồi dịch lại; không sửa tay bản tiếng Anh.
4. Liệt kê các mệnh đề yêu cầu (tối đa khoảng 15). Giữ tổng số từ, tính cả title, dưới 1.000 khá xa.
5. Đọc lại với vai người giải chỉ có repo: có làm được mà không phải đoán không?

Quy tắc:
- **Chỉ mô tả hành vi cuối.** Mô tả điều người dùng quan sát được, không mô tả cách làm. Không gợi ý hướng giải. Chỉ nêu tên những thứ người giải không thể tự biết, ví dụ hàm, option hay cú pháp public mà feature mới thêm vào và test sẽ gọi. Không nêu tên class, file hay helper nội bộ.
- **Yêu cầu rõ ràng.** Mỗi câu là một yêu cầu chắc chắn. Không viết "you can", "may", "could", "optionally"; hãy quyết định rồi nói thẳng.
- **Một mục đích.** Mọi yêu cầu phục vụ cùng một thay đổi. Không có yêu cầu phụ, không thêm gì chỉ để task dài hơn.
- Mở đầu bằng yêu cầu ("Add X to Y", "Fix Z when ..."). Không nêu động cơ, không kể hành vi hiện tại, không viết "mọi thứ khác giữ nguyên".
- Viết thành đoạn văn tự nhiên: không bullet, không heading, không code block, không URL. Inline code dùng được cho tên mà người dùng gõ.
- Nêu mọi edge case mà test kiểm tra (null, rỗng, lỗi, thứ tự ưu tiên, tương tác với tính năng có sẵn), bằng cách gộp thành quy tắc chung chứ không viết mỗi trường hợp một câu. Không hứa nhiều hơn những gì test kiểm tra, và không hứa thông báo lỗi chính xác nếu test không assert.
- Khớp với category (Bug Fix hoặc Feature Request). Không nhắc đến test, agent, "challenge", "quest", "Olympus" hay "Shipd".

## Output

Trong một thư mục đặt tên theo task (kebab-case), ghi:
- `ISSUE.md`;
- `description_vi.md` và `description.md`. Khi sinh lại, giữ bản cũ thành `.vN.md`;
- `TASK.md`, gồm:
  - URL repo, SHA đầy đủ 40 ký tự của commit, issue URL để trống;
  - slot của repo lúc chọn (`all_used/all_cap`, `mine_used/mine_cap`) và ngày kiểm, lấy từ `slots.sh usable`;
  - title, ngôn ngữ, category, description tiếng Anh;
  - bảng kiểm tra trùng;
  - các tầng dự kiến phải sửa, và các hành vi test cần phủ (mỗi hành vi một dòng);
  - danh sách mệnh đề yêu cầu và các rủi ro;
  - khi sinh lại: từng finding và thay đổi đã làm cho nó;
- một entry trong `CHECK-LOG.md` (định dạng ở `quality-check/references/severity-and-log.md`), gồm:
  - vòng (vòng trước + 1);
  - stage `task-generator` và mode;
  - từng finding và cách đã xử lý;
  - version;
  - phần test và solution phải sửa theo;
  - Next: chạy lại quality check từ đầu.

Sau đó báo người dùng các file nằm ở đâu và bước tiếp theo (mục dưới).

## Sau khi có v1

Mỗi bước phải PASS mới sang bước sau:
1. Viết test kèm `test.sh`, solution và Dockerfile, rồi chạy `quality-check`.
2. Dùng skill `platform-push`: kiểm ở local, push lên platform, chạy prechecks rồi Scope Gate.
3. **Rollout local**, chỉ sau khi cả prechecks và Scope Gate trên platform đều pass. Dùng skill `local-rollout`: build image từ Dockerfile của task, chạy Claude Code với Sonnet trong image đó. Agent chỉ nhận repo tại commit và prompt giống trên platform, và auto-compact như harness của Vega.
   - Chỉ PASS khi sequence length ≥ 500K.
   - Sau rollout, đánh giá theo mục "Đánh giá sau rollout" của `local-rollout`: agent dùng sequence length vào đâu, có đủ 500K không, nên sửa description (Mode B) hay tìm task khác (Mode A); không xét pass/fail. Kết quả ghi trong `<run>/evaluation.md`.
   - Khi quay lại skill này, đọc `evaluation.md`. Mode B chỉ đào sâu những chỗ evaluation chỉ ra là còn đào sâu được. Mode A ghi lý do bỏ ý tưởng, ví dụ code có sẵn hay task quá nhỏ, để không chọn lại ý tưởng tương tự.
4. Chỉ khi rollout local PASS mới build image và chạy quality checks trên platform, rồi chạy rollout trên platform.
