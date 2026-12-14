# Task: networknt/json-schema-validator — JSON Schema Draft 3 dialect

- Repo: https://github.com/networknt/json-schema-validator (Apache-2.0, 1090 stars, commit gần nhất 2026-12-06; `repo_check.sh` OK)
- Commit: `11e95d5f920d910da86f8a79cd2d5e3b0b543df0`
- Issue URL: (để trống, issue tự viết trong `ISSUE.md`, không đăng GitHub)
- Slot (từ `slots.sh usable`, kiểm 2026-12-09): toàn platform 3/50, của mình 0/12. `slots.sh need networknt/json-schema-validator` không in repo (còn hạn).
- Title: Add JSON Schema Draft 3 dialect support
- Ngôn ngữ: Java (Maven, JDK 17, JUnit 6 / surefire 3.6.1). Category: Feature Request
- Challenge ID: `kh70p73ewxzgghs9qzkwssa9r58krjwb` (version `kd732afyn7jwh42ehxvsm0ph218ks1b7`, tạo 2026-12-09), URL https://shipd.ai/quests/olympus/challenges/kh70p73ewxzgghs9qzkwssa9r58krjwb. Pull lại: 5 file giống hệt bản local.
- Mode: A, Round 1. Ý tưởng và repo do người dùng chọn sau vòng research trước.
- Description: viết tiếng Việt (`description_vi.md`) rồi **dịch tay** sang tiếng Anh (`description.md`) theo chỉ thị của người dùng ngày 2026-12-09 (không dùng `make_description.py`). 273 từ tính cả title. IRI `http://json-schema.org/draft-03/schema#` không được ghi nguyên văn vì precheck cấm URL trong description; description mô tả nó là IRI của meta-schema Draft 3 trên json-schema.org (`draft-03/schema#`), cùng dạng với id của Draft 4.

## Description (tiếng Anh)

Add support for the JSON Schema Draft 3 dialect as a standard dialect, like drafts 4 through 2020-12. The dialect id is the IRI of the Draft 3 meta-schema on json-schema.org (`draft-03/schema#`), written in the same form as the Draft 4 id. We still have many old schemas that declare this `$schema`, and none of them can be loaded right now.

The new version is `SpecificationVersion.DRAFT_3`, ordered before Draft 4. `SpecificationVersion.fromDialectId` and `Specification.getDialect` must recognize it, the default registry must load a schema that declares this IRI, and `SchemaRegistry.withDefaultDialect(SpecificationVersion.DRAFT_3)` uses Draft 3 for schemas without `$schema`. The Draft 3 meta-schema must ship with the library, so that a `$ref` to that IRI works without network access.

Draft 3 schemas must be validated as the Draft 3 specification describes. For example, with the schema `{"properties": {"name": {"type": "string", "required": true}}, "disallow": "array"}`, the object `{}` is invalid because `name` is missing, and `[]` is invalid because arrays are disallowed. In the same way, `extends` takes a schema or an array of schemas, `divisibleBy` is the old name of `multipleOf`, `type` accepts schemas as well as `"any"`, `exclusiveMinimum` and `exclusiveMaximum` are booleans, a dependency can be just a single property name, and `id` changes the base URI for `$ref`. Keywords that only appear from Draft 4 onwards, such as `allOf`, `not`, `required` as an array, `minProperties` or `multipleOf`, have no effect in a Draft 3 schema.

When format assertions are enabled, Draft 3 schemas use the Draft 3 format names, for example `host-name` and `ip-address`, and `time` is a time in the form `hh:mm:ss` without a time zone.

## Kiểm tra trùng (2026-12-09)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `draft-03`, `draft3`, `DRAFT_3`, `disallow`, `divisibleBy`, `extends` trong `src/main` | không có dialect Draft 3; chỉ còn `UnionTypeValidator` (type có schema) đăng ký với `SpecificationVersionRange.NONE` và `JsonType.ANY` | `SpecificationVersion.java:28-48`, `dialect/DialectId.java:27`, `keyword/KeywordType.java:91`; `SpecificationVersionDetectorTest` assert draft-03 là "unrecognizable schema" |
| 2 | từng bị gỡ | `git log -S draft-03 / DRAFT_3` | không có commit gỡ Draft 3 có chủ đích; suite draft3 được vendor nhưng chưa bao giờ chạy | `JsonSchemaTestSuiteTest` chỉ có TestFactory 2020-12..draft4 |
| 3 | PR theo từ khóa | `dup_search.sh` với "draft 3", "draft-03", "draft3", "disallow", "divisibleBy" | không PR nào làm Draft 3 (kết quả chỉ là PR không liên quan: #1335, #931, #942, #922, #1390, #1369/#1370, #1377, #980) | chạy lại 2026-12-09 |
| 4 | code PR khác | PR đang mở: #1401, #1400, #1397, #1388, #1376 | không PR nào đụng dialect/SpecificationVersion/KeywordType theo hướng Draft 3 (#1388 đổi cách báo lỗi keyword: rủi ro conflict nhẹ, không cùng cơ chế) | `gh pr list --state open` 2026-12-09 |
| 5 | issue | #3 "Coverage ?" (closed, 2016), #370, #1161, #362 | không issue nào xin hay bác Draft 3 | `dup_search.sh` |
| 6 | quyết định thiết kế | README, doc/compatibility.md | không có câu nói không hỗ trợ Draft 3 có chủ đích; README chỉ liệt kê v4..2020-12 | README.md:15 |
| 7 | hệ sinh thái | các validator Java khác (everit, java-json-tools) có Draft 3 riêng, kiến trúc khác hẳn; không có fork chép được | rủi ro thấp | hiểu biết chung |
| 8 | project này | `grep -ril networknt */TASK.md` | không có task khác trên repo | rỗng |

## Các tầng đã sửa (solution.patch)

- `SpecificationVersion` (+`DRAFT_3`, order 3), `DialectId.DRAFT_3`, `Dialects.getDraft3()`, `Specification.getDialect` (cả theo version lẫn theo IRI), `SchemaRegistry.normalizeDialectId` (dạng IRI chưa chuẩn hoá).
- `SpecificationVersionRange`: `ALL_VERSIONS`, `MAX_DRAFT_7`, `MAX_DRAFT_2019_09` thêm Draft 3; range mới `DRAFT_4_TO_DRAFT_7` cho keyword chỉ có từ Draft 4 (`allOf`, `anyOf`, `oneOf`, `not`, `required`, `minProperties`, `maxProperties`, `multipleOf`); range `DRAFT_3` cho keyword riêng.
- `KeywordType`: `DISALLOW`, `DIVISIBLE_BY`, `EXTENDS`; validator mới `DisallowValidator`, `DivisibleByValidator` (kế thừa `MultipleOfValidator`), `ExtendsValidator`.
- `PropertiesValidator`: `required: true` trong schema của property (chỉ Draft 3); `DependenciesValidator`: dependency là một chuỗi (chỉ Draft 3); `TypeValidator.preloadSchema` cho type có schema.
- `dialect/Draft3`; `Formats.DRAFT_3` (`host-name`, `time` dạng `hh:mm:ss`); meta-schema `src/main/resources/draft-03/schema`; native-image resource config; message key `disallow`, `divisibleBy`; README.

## Test (test.patch)

- `Draft3JsonSchemaTestSuiteTest` (mới): chạy toàn bộ `src/test/suite/tests/draft3` gồm `optional/` và `optional/format/` (format assertion bật trong thư mục format), remote `src/test/suite/remotes`. Mỗi case là một invocation `@ParameterizedTest` tên `<file> / <test case> / <test>`, nên tên test giống nhau trước và sau solution. 553 case. Loại 1 case: `optional/format/ecmascript-regex.json / ECMA 262 regex dialect recognition / ECMA 262 has no support for lookbehind` (regex JDK hỗ trợ lookbehind, format `regex` không thể từ chối; ghi lý do trong class). Không dùng cơ chế disable của `AbstractJsonSchemaTestSuite` vì case bị disable được báo "skipped" trong mode new.
- `Draft3DialectTest` (mới, 6 test): `SpecificationVersion` (IRI, `fromDialectId`, order trước Draft 4); `Specification.getDialect` theo version và IRI; schema khai báo `$schema` Draft 3 trong registry mặc định 2020-12 (required boolean, divisibleBy, disallow); `withDefaultDialect(DRAFT_3)` (extends, type có schema, dependency chuỗi); keyword Draft 4+ không có tác dụng; meta-schema đi kèm.
- Cả hai class lấy version bằng `SpecificationVersion.valueOf("DRAFT_3")` để biên dịch được ở base và mỗi case fail riêng (không fail compile toàn bộ module, vì base chạy chung module).
- Sửa test có sẵn (bắt buộc do thay đổi hành vi hợp lệ): `SpecificationVersionDetectorTest` + `data/schemaTag.json` dùng `draft-02` cho case "unrecognizable schema" (draft-03 giờ được nhận ra); `UniqueItemsApplicabilityTest`: 4 test dùng `not`/`oneOf` với `@EnumSource` mọi version thì loại `DRAFT_3` (`MATCH_NONE`), vì Draft 3 không có hai keyword đó.
- `test.sh`: base = mọi test class theo include mặc định của surefire trừ 2 class mới (`-Dsurefire.excludesFile`); new = 2 class mới. Gộp report surefire thành một JUnit XML; chỉ chỉnh tên: ký tự XML không cho phép (U+FFFE/U+FFFF trong tham số test có sẵn) ghi thành `\uXXXX`, bỏ chỉ số invocation của test tham số hoá theo `SpecificationVersion` (chỉ số đổi khi thêm version; nếu không, P2P sẽ "mất" tên), và thêm " (n)" cho 6 tên trùng sẵn có trong repo.

## Mệnh đề yêu cầu (≈14)

1. Draft 3 là dialect chuẩn, id là IRI draft-03 cùng dạng Draft 4.
2. `SpecificationVersion.DRAFT_3`, xếp trước Draft 4.
3. `fromDialectId` nhận ra.
4. `Specification.getDialect` nhận ra.
5. Registry mặc định nạp schema khai báo IRI này.
6. `withDefaultDialect(DRAFT_3)` cho schema không có `$schema`.
7. Meta-schema đi kèm, `$ref` tới IRI chạy offline.
8. Kiểm tra theo spec Draft 3 (ví dụ required boolean, disallow).
9. `extends` schema/mảng.
10. `divisibleBy`.
11. `type` có schema và `"any"`.
12. exclusiveMinimum/Maximum boolean; dependency chuỗi; `id` đổi base URI.
13. Keyword Draft 4+ không có tác dụng.
14. Tên format Draft 3 (`host-name`, `ip-address`, `time` hh:mm:ss) khi bật format assertion.

## Rủi ro

- Độ khó: phần lớn suite draft3 đã pass chỉ với một dialect sao từ Draft 4; phần khó là required boolean, disallow, extends, divisibleBy, dependency chuỗi, range keyword, meta-schema, format, và các test có sẵn bị vỡ (UniqueItemsApplicabilityTest, SpecificationVersionDetectorTest). Model mạnh có thể giải nhiều (Orion > 25%) và run có thể ngắn (< 256K).
- Agent có thể không biết cần loại Draft 3 khỏi các test `@EnumSource` có sẵn; test.patch thay các file đó nên không ảnh hưởng chấm, nhưng nếu agent sửa lung tung test khác thì không sao vì test.patch ghi đè.
- Description dài (273 từ) và có một câu liệt kê keyword (nguy cơ `ai_generated`/too many requirements).
- IRI không ghi nguyên văn trong description (precheck cấm URL); agent phải suy ra `http://json-schema.org/draft-03/schema#` (có trong suite `ref.json` và cùng dạng `DialectId.DRAFT_4`).
