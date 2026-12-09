# Task: fastjsonschema — unevaluatedProperties / unevaluatedItems (draft 2019-09)

- Repo: https://github.com/horejsek/python-fastjsonschema (BSD-3-Clause, 504 stars, push gần nhất 2026-12-06)
- Commit: `4109bd87ed42de30ed22d601310560e6dee84a76`
- Submodule JSON-Schema-Test-Suite: `9fc880bfb6d8ccd093bc82431f17d13681ffae8e` (Dockerfile tự clone nếu build context thiếu)
- Issue URL: (để trống, issue tự viết trong `ISSUE.md`)
- Slot (từ `slots.sh usable`, kiểm 2026-12-09): toàn platform 0/50, của mình 0/12. `slots.sh need` không in repo này (còn hạn).
- Title: Support unevaluatedProperties and unevaluatedItems for draft 2019-09 schemas
- Ngôn ngữ: Python. Category: Feature Request
- Challenge ID: `kh75qkem4vm5fgpq9mhr73m04x8ks6d7` — https://shipd.ai/quests/olympus/challenges/kh75qkem4vm5fgpq9mhr73m04x8ks6d7 (tạo 2026-12-09; version đầu `kd7am95ajvphj6yyy5c0t1jfg58ksbxy`)
- Trạng thái: **Scope Gate drop 2026-12-09 (publicly-solved: fork vEpiphyte/python-fastjsonschema#1)**, xem CHECK-LOG.md.
- Mode: A, Round 1. Ý tưởng và repo do người dùng chọn sau vòng research trước.
- Description: viết tiếng Việt (`description_vi.md`) rồi **dịch tay** sang tiếng Anh (`description.md`) theo chỉ thị của người dùng ngày 2026-12-09 (script `make_description.py` không dùng lần này). 291 từ tính cả title.

## Description (tiếng Anh)

Please add support for `unevaluatedProperties` and `unevaluatedItems` in draft 2019-09 schemas. Right now both keywords are ignored. I have a schema with `$schema` set to draft 2019-09, `sku` in `properties`, a `oneOf` with two branches (the first requires an integer `count`, the second requires an integer `bundles`) and `"unevaluatedProperties": false`. It still accepts `{"sku": "1", "count": 1, "extra": true}`, while I expect it to be rejected because nothing evaluated `extra`. In the same way, `{"items": [{"type": "string"}], "unevaluatedItems": false}` accepts `["a", 1]` and should reject it.

What counts as evaluated follows the draft 2019-09 rules. A property or item is evaluated when a keyword of the same schema evaluates it, or when a subschema applied to the same object or array evaluates it and that subschema passes, also through `$ref` and through a nested `unevaluatedProperties` or `unevaluatedItems`. Every passing branch of `anyOf` counts, so when two branches declare `a` and `b`, `{"a": 1, "b": 2}` is valid. A failing branch, a failing `if` and anything under `not` count for nothing, so the schema above rejects `{"sku": "1", "count": 1, "bundles": "two"}`. An `unevaluatedProperties` or `unevaluatedItems` inside a subschema only sees what that subschema evaluated, never what its parent schema or the other subschemas beside it evaluated, and it never sees what was evaluated on another object or array.

When the keyword is `false`, a property or item left over is an error whose `rule` is the keyword name, like for other keywords. When it is a schema, each leftover property value or item must be valid against that schema. Values that are not objects or arrays are not affected. Both keywords must work with every option of `compile`, including `fast_fail=False`, and with `compile_to_code`.

## Kiểm tra trùng (2026-12-09)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `unevaluated` trong `fastjsonschema/` | không có; keyword không nằm trong `_json_keywords_to_function` | `grep -rn unevaluated fastjsonschema` rỗng; `tests/json_schema/test_draft2019.py:35-36` để 2 file suite trong ignore "TODO: new stuff, not implemented yet" |
| 2 | từng bị gỡ | `git log -S unevaluated` | chưa từng có | chỉ xuất hiện trong test_draft2019.py |
| 3 | PR theo từ khóa | `gh search prs unevaluated`, `gh pr list --state all --limit 30` | không có PR nào về unevaluated*; #142 (merged, `$ref` trong exception) không liên quan | chạy lại 2026-12-09 |
| 4 | code PR khác | PR mở: #224 (ref_resolver, tên validator), #254 (rollback default trong anyOf/oneOf/not/if/contains), #252 (pattern `$`) | không PR nào làm cơ chế annotation; #254 sửa cùng vùng anyOf/oneOf nhưng cơ chế khác (default) | research trước + `gh pr list` 2026-12-09 |
| 5 | issue | #81 "2019-09 (aka Draft 08) support" (open, 8 comment): owner mời PR theo từng tính năng | không có PR cho unevaluated* | `gh issue view 81` |
| 6 | quyết định thiết kế | không có Discussions/RFC bác bỏ | — | — |
| 7 | hệ sinh thái | fork công khai vEpiphyte/python-fastjsonschema#1 có cài đặt tính năng này | **rủi ro**: chưa đọc, không chép; Scope Gate có thể coi là publicly-solved | ghi chú của research |
| 8 | project này | `grep -ril python-fastjsonschema */TASK.md` | không có task khác trên repo | rỗng |

## Các tầng phải sửa

- `fastjsonschema/draft2019.py`: keyword mới chạy cuối cùng; theo dõi property/item đã xét trong code sinh ra (set tên property, số item đầu đã xét); subschema chỉ thử (anyOf/oneOf/if) gom riêng và chỉ cộng khi pass; anyOf phải thử mọi nhánh khi cần annotation; `not` không đóng góp; subschema áp lên giá trị con thì reset.
- `$ref`: hàm validate được sinh riêng cho mỗi ref nên phải có biến thể trả về những gì đã xét (cả compile_to_code, cả `fast_fail=False`).
- `fastjsonschema/generator.py`: tách helper tạo `name_prefix` cho lời gọi `$ref`.
- Schema không có unevaluated*: code sinh ra giống hệt trước (đã so 1.622 schema của suite, md5 trùng 100%).

## Hành vi test phủ

- ví dụ issue: oneOf + properties + `unevaluatedProperties: false`; nhánh fail không được tính
- ví dụ issue: tuple `items` + `unevaluatedItems: false`
- `rule` của lỗi khi keyword là `false` (cả hai keyword)
- keyword là schema (property và item còn lại phải hợp lệ)
- anyOf: mọi nhánh pass đều tính (property và item)
- nhánh fail sau khi đã xét property/item thì không tính (anyOf, oneOf)
- if/then/else: if fail không tính
- not không đóng góp
- dependentSchemas
- allOf với patternProperties / additionalProperties
- phạm vi: subschema không thấy cha/anh em; object con độc lập
- unevaluated lồng nhau (bên trong xét hết)
- `$ref` (trong allOf/anyOf, đệ quy qua oneOf)
- compile_to_code (fast_fail bật/tắt), fast_fail=False gom lỗi; mọi tổ hợp fast_fail × detailed_exceptions
- 43 test case của JSON-Schema-Test-Suite (draft2019-09 unevaluated*.json) có data invalid mà cần keyword mới quyết định (new); 16 test case còn lại (chỉ có data valid hoặc keyword khác đã từ chối) chạy ở base
- Bỏ 6 test case của suite: 2 cần `$recursiveRef` (chưa cài đặt), 4 đặt unevaluated* cạnh `$ref` (repo cho `$ref` ghi đè keyword bên cạnh — giới hạn có sẵn, không thuộc task)

## Mệnh đề yêu cầu (~13)

1. hỗ trợ unevaluatedProperties; 2. hỗ trợ unevaluatedItems (draft 2019-09); 3. đã xét = keyword cùng schema; 4. hoặc subschema áp lên cùng instance và pass; 5. kể cả qua `$ref`; 6. kể cả unevaluated* lồng; 7. anyOf: mọi nhánh pass; 8. nhánh fail / if fail / not không tính; 9. phạm vi: không thấy cha/anh em/instance khác; 10. `false`: lỗi có `rule` = tên keyword; 11. schema: phần còn lại phải hợp lệ; 12. non-object/array không ảnh hưởng; 13. chạy với mọi tùy chọn compile, fast_fail=False, compile_to_code.

## Rủi ro

- Fork công khai vEpiphyte#1 cài đặt cùng tính năng: Scope Gate có thể đánh publicly-solved.
- Độ khó: semantics annotation khá chuẩn; model mạnh có thể giải nhanh nếu nghĩ ra cách theo dõi trong code sinh ra. Điểm khó: `$ref` là hàm riêng, nhánh thử, anyOf short-circuit, gom lỗi khi fast_fail=False.
- `$ref` cạnh keyword khác vẫn bị ghi đè (giới hạn có sẵn); Solution Quality có thể nêu là thiếu (MEDIUM).
- PR #254 đang mở sửa cùng vùng anyOf/oneOf.
- Description nói "theo quy tắc draft 2019-09" — dựa vào spec công khai cho phần chi tiết (contains không tính trong 2019-09).
