# Task: thymeleaf-text-fragments

- Repo: https://github.com/thymeleaf/thymeleaf (Apache-2.0, nhánh active `3.1-master`)
- Commit: `b721edd42673cf87b41a32362d47655428831da4` (2026-11-26, "chore: Improved .gitignore")
- Issue URL: (để trống — issue tự viết, xem `ISSUE.md`, không đăng GitHub)
- Slot lúc chọn: all_used/all_cap = 5/50, mine_used/mine_cap = 0/12, kiểm 2026-12-09 (`slots.sh usable`; `slots.sh need thymeleaf/thymeleaf` không in repo → còn hạn)
- Title: Fragment selection in TEXT, JAVASCRIPT and CSS templates
- Language: Java (`task.json`: `"java"`)
- Category: Feature Request (`task.json`: `"feature_request"` — CLI shipd v0.4.3 chỉ nhận mã chữ thường; `local_prechecks.sh` còn kiểm theo nhãn cũ nên báo FAIL 2 dòng này, chấp nhận)
- Mode: A (task mới), Round 1, version v1
- Challenge ID: `kh7f44exp5vrjy3jpn2kw8g8f98kskmp` (version `kd732j5me9jr26zkk1f8fdwk4h8ksx43`, tạo 2026-12-09; pull về so khớp 5 file giống hệt)
- URL: https://shipd.ai/quests/olympus/challenges/kh7f44exp5vrjy3jpn2kw8g8f98kskmp
- Trạng thái 2026-12-09: prechecks PASS (1 WARNING include43), Scope Gate PASS (job nx77wz8abmfykr215rhsdvxj0h8ks8dt). Chưa build image / quality checks / rollout.
- Description: `description.md` (tiếng Anh), bản gốc tiếng Việt `description_vi.md`. **Bản tiếng Anh dịch tay** (theo chỉ thị của người dùng ngày 2026-12-09: không bắt buộc dùng `make_description.py`), giữ văn phong báo issue, không list/heading/code block/URL.

## Description (English)

Xem `description.md` (296 từ không tính title).

## Bảng kiểm tra trùng

Từ khóa: "fragment text mode", "th:fragment javascript", "th:fragment TEXT", "fragment selector javascript", "Template selectors cannot be specified", "fragment CSS template mode", "AbstractTextTemplateParser", "templateSelectors text", "fragment textual", "text template fragment". Output: `checks/dup_search-2026-12-09.txt`.

| # | Kiểm tra | Kết quả | Bằng chứng |
|---|---|---|---|
| 1 | code đã có trong repo | chưa có: parser text từ chối selector; dialect không đăng ký th:fragment cho mode văn bản | `lib/thymeleaf/.../templateparser/text/AbstractTextTemplateParser.java:84-86`; `StandardDialect.java:641,693,745` ("No th:fragment attribute in text modes") |
| 2 | từng bị gỡ có chủ đích | không thấy commit thêm/gỡ fragment cho text mode; hạn chế có từ 3.0 | `git log -S "Template selectors cannot be specified for a template using a TEXT"` chỉ ra a48779965 (2015-10-22, đổi tên "selectors" → "template selectors") |
| 3 | PR theo từ khóa | không có PR nào (open/merged/closed) | dup_search: mục "PRs" trống cho mọi từ khóa |
| 4 | code của các PR khác | không có PR đụng `AbstractTextTemplateParser` / selector text | `gh search prs "AbstractTextTemplateParser"` rỗng |
| 5 | issue tương tự | không có issue yêu cầu fragment trong text mode. #1126 (open, maintainer, backlog) chỉ về chữ ký fragment có text sau danh sách tham số — không đụng phần này; tránh vùng #1125–#1132 | dup_search "th:fragment TEXT" |
| 6 | quyết định thiết kế | không có Discussion/roadmap bác ý tưởng; #1014 (discussion) chỉ về tham số th:insert | dup_search Discussions |
| 7 | hệ sinh thái | không có extra/dialect chính thức làm việc này | — |
| 7b | fork / PR ở repo khác | `gh search commits/prs` "th:fragment text mode", "fragment selection text template mode": không có fork nào làm tính năng này (kết quả là app Spring không liên quan); lượt thứ ba bị rate limit | `checks/dup_search-2026-12-09.txt` |
| 8 | project này | không task nào khác dùng thymeleaf | `grep -ril thymeleaf */TASK.md` rỗng |

## Các tầng phải sửa

- Parser văn bản (`AbstractTextTemplateParser`): bỏ chặn selector, thêm bước chọn khối theo tên trong chuỗi handler (sau adapter, trước model builder).
- Handler chọn fragment mới (theo dõi độ sâu phần tử, khớp tên/chữ ký giống reference resolver của markup).
- `StandardDialect`: đăng ký processor `th:fragment` cho TEXT/JAVASCRIPT/CSS.
- Các tầng dùng lại (người giải phải đọc để hiểu): FragmentExpression → TemplateManager (cache key có selector) → insertion processor (chữ ký ở event thứ 2 của model, chèn khác mode), parser text JS/CSS (phần tử trong comment).

## Hành vi test phủ (`tests/thymeleaf-tests-core/.../textualfragments/`)

- TEXT→TEXT: th:insert / th:replace chọn khối `[# th:fragment]`, bỏ text ngoài khối (textfrag01, 02)
- `[#th:block th:fragment]`, khối lồng nhau, chọn khối con riêng (textfrag03)
- khớp nguyên tên: `item` không chọn `itemList` (textfrag04)
- nhiều khối trùng tên → tất cả theo thứ tự; fragment standalone `[# th:fragment th:text/]` (textfrag05)
- render cả template vẫn hiện nội dung khối (textfrag06)
- chữ ký có tham số: positional, named, không dấu cách trước `(`; tham số không tên cho fragment không chữ ký → lỗi (textparams01–03)
- `~{:: name}`, `~{this :: name}`, kể cả bên trong fragment được chèn (textcurrent01, 02)
- JAVASCRIPT/CSS dạng comment, chèn từ HTML (insert/replace, có tham số) và từ JS (textscripts01–04)
- template selector ở cấp engine (`%FRAGMENT`) cho TEXT/JAVASCRIPT/CSS; cùng template với selector khác nhau trong một lần render (cache) (textselectors01–04)
- không khớp: chèn → `TemplateInputException`; `?:` dùng giá trị thay thế (textmissing01–03)

## Mệnh đề yêu cầu (≈13)

1. th:fragment định nghĩa fragment trong TEXT/JAVASCRIPT/CSS
2. chọn bằng `~{tpl :: name}` qua th:insert/th:replace
3. dạng `[#th:block th:fragment]`
4. dạng comment `/*[# ...]*/ ... /*[/]*/` trong JS/CSS, chèn từ HTML nhận đúng phần giữa
5. khớp nguyên tên, tên có chữ ký `name (..)`
6. khối được chọn kèm toàn bộ nội dung lồng; bên ngoài bị bỏ
7. nhiều khối trùng tên → tất cả theo thứ tự; khối lồng chọn riêng được
8. render cả template vẫn hiện nội dung
9. tham số positional + named theo chữ ký
10. tham số không tên mà không có chữ ký → lỗi
11. `~{:: name}` / `~{this :: name}`
12. engine `process` với template selector
13. không khớp: chèn lỗi; trong biểu thức null (`?:`)

## Rủi ro

- Độ khó: phần sửa chính nhỏ (một handler chọn khối + đăng ký processor). Model mạnh có thể giải nhanh → Orion >25% hoặc sequence length < 256K. Đây là rủi ro lớn nhất; cần rollout local để đo.
- Khoảng trắng: test TEXT so khớp chính xác; nội dung khối được giữ nguyên từng ký tự (suy ra từ "everything inside it"). Agent làm trim sẽ fail — hợp lý nhưng cần theo dõi ở Trial QA.
- `th:ref` không được hỗ trợ trong mode văn bản (markup có); description không nhắc, test không kiểm.
- Description dịch tay (không qua gtx): rủi ro `ai_generated` ở check Task Prompt Quality.

## Ghi chú test / môi trường

- `test.sh base`: mọi class test của `tests/thymeleaf-tests-core` trừ class mới và hai package `org.thymeleaf.util`, `org.thymeleaf.benchmark` (helper chuỗi/collection và benchmark, không liên quan, chạy lâu). Chạy thử local với solution: 1309 testcase pass.
- `test.sh new`: `TextualFragmentsTest` (6 method × 14 executor = 84 testcase; 22 file `.thtest`).
- test.patch sửa một test có sẵn: `attrprocessors/include/include43.thtest` bỏ dòng `%EXCEPTION_MESSAGE_PATTERN` ghim thông báo lỗi cũ "Template selectors cannot be specified" (chính hạn chế mà task gỡ bỏ). Vẫn giữ `%EXCEPTION TemplateProcessingException`: base (lỗi cũ) và solution (lỗi th:include khác template mode) đều pass. Không sửa thì một file fail làm `isAllOK` của executor dùng chung báo fail hàng loạt class khác.
- Dockerfile: Maven local repo ở `/opt/m2/repository` (global settings) để user nào chạy cũng dùng được; warm-up bằng `process-test-classes` (không chạy test).
