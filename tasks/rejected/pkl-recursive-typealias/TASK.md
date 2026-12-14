# pkl-recursive-typealias

- Repo: https://github.com/apple/pkl (Apache-2.0)
- Commit: `a094178eea613711f850db40878d0c379eb724d3` (2026-12-07, "Fix naming and typo in tutorial part 3 (#2043)")
- Issue URL: (để trống; issue tự viết ở `ISSUE.md`. Ý tưởng trùng issue mở #268 "Support cyclic typealiases", milestone Pkl 0.34.0)
- Slot: 3/50 all, 0/12 mine (`REPO-SLOTS.csv`, checked 2026-12-09; task pkl trước của mình `pkl-codegen-self-types` chưa submit nên không tốn slot)
- Title: Allow recursive type aliases when the recursion goes through a type argument
- Language: java · Category: feature_request
- Mode: A (round 1, version v1)

## Description (English)

Xem `description.md` (bản gtx thô ở `desc-vi/description.gtx-raw.md`).

Sửa tay sau gtx (chỉ chỗ sai nghĩa hoặc sai ngữ pháp):
- "Allows ... is in the type argument" → "Allow ... is inside a type argument" (câu mở phải là yêu cầu).
- "must not accept a value, must not be suspended" → "must not be accepted, hang, or overflow the stack" ("treo" bị dịch thành "suspended").
- "A key with the wrong type of `Mapping` or `Map` at the deep level will also receive the same error" → "A `Mapping` or `Map` key of the wrong type deep inside a value must be reported the same way".
- "traverse" → "go through"; "in the round" → "in the cycle"; "every layer" → "every level".
- "Generic Alias ​​must also be recursive" / "Recursive Alias ​​can be used" (có ký tự zero-width) → "Generic aliases must also be able to recurse" / "A recursive alias can be used anywhere a type can be used: property types, function parameter and return types".
- "A loop ... will still result in an error" → "A cycle ... must still fail with"; "Each loop must pass a type argument. So ... are still errors" → "Each cycle must itself pass through a type argument, so ... is still an error"; "via union or nullability" → "through a union or a nullable type".

## Mệnh đề yêu cầu (14)

1. Alias được tham chiếu chính nó khi tham chiếu nằm trong type argument của class generic (`Listing`, `Mapping`, `List`, `Set`, `Map`, `Pair`, `Collection`).
2. Ví dụ `Json` với giá trị lồng hợp lệ render bình thường.
3. Giá trị được kiểm tra kiểu ở mọi độ sâu.
4. Phần tử sai kiểu ở tầng sâu → lỗi type mismatch thông thường cho phần tử đó.
5. Không được chấp nhận, treo hay tràn stack.
6. Key sai kiểu của `Mapping`/`Map` ở tầng sâu cũng báo lỗi.
7. Vòng đi qua nhiều alias trong một module; alias nào trong vòng cũng dùng làm kiểu được.
8. Vòng qua alias ở module được import.
9. Alias generic đệ quy (`Tree<T>`), `Tree<Int>` kiểm tra `Int` ở mọi tầng.
10. Dùng được làm kiểu property, tham số và kiểu trả về của hàm.
11. `is` / `as` dùng được; `is` trả về `false` khi có giá trị sai ở bất kỳ độ sâu nào.
12. Vòng không qua type argument vẫn báo "Type alias definitions must not be cyclic." (`String|A`, `A?`, `A(constraint)`).
13. Vòng giữa nhiều alias chỉ qua union/nullable vẫn lỗi.
14. Mỗi vòng phải tự đi qua type argument (`A = Listing<B>`, `B = Int|B` vẫn lỗi).

Số từ: 306 (bản tiếng Anh, chưa tính title).

## Các tầng phải sửa (pkl-core)

| Tầng | File | Vai trò |
|---|---|---|
| Phân giải kiểu | `pkl-core/src/main/java/org/pkl/core/ast/type/UnresolvedTypeNode.java` | theo dõi việc đang phân giải type argument của class generic, để biết tham chiếu vòng có "được chặn" không |
| Khai báo alias | `pkl-core/src/main/java/org/pkl/core/ast/member/TypeAliasNode.java`, `runtime/VmTypeAlias.java` | đánh dấu alias đang phân giải; `instantiate()` (deep copy thân alias vào một root, thay type variable) phải giữ tham chiếu đệ quy ở dạng chưa mở và thay type argument của nó |
| Type node | `pkl-core/src/main/java/org/pkl/core/ast/type/TypeNode.java` (`TypeAliasTypeNode`) | constructor hiện gọi `instantiate()` ngay và ném `cyclicTypeAlias`; cần mở rộng lười khi chạy (`executeLazily/Eagerly/AndSet`, default value, frame slot), `acceptTypeNode` không đi vô hạn; `ControlFlowException` của union không thoát khỏi root |
| Biểu diễn kiểu | `pkl-core/src/main/java/org/pkl/core/runtime/VmType.java` (`AliasType`) | `aliasedType` đang tính ngay; `equals`/`hashCode`/`isSupertypeOf`/`reify` đệ quy vô hạn với alias đệ quy (dùng bởi suy luận generic method #1849, subtype check) |
| Ngữ cảnh luồng | `pkl-core/src/main/java/org/pkl/core/runtime/VmLocalContext.java` | trạng thái độ sâu type argument theo thread |

Không có mẫu sẵn để chép: không có kiểu đệ quy nào khác trong hệ thống kiểu của Pkl (class tự tham chiếu đi qua `VmClass`, không qua mở rộng alias). Ngoài phạm vi: codegen, pkl-doc, export schema (`PType`), `pkl:reflect`, `VmReference`.

## Hành vi test cần phủ (`RecursiveTypeAlias5d8b2cTest`, 20 test)

- Json qua `Listing`/`Mapping`: giá trị lồng hợp lệ render đúng PCF
- Json nhận giá trị vô hướng (`1`, `"x"`, `null`)
- Phần tử `Listing` sai kiểu ở tầng 2 → type mismatch có `1.ms`
- Value `Mapping` sai kiểu ở tầng 4 → type mismatch có `5.mb`
- Key `Mapping` sai kiểu ở tầng 2 → type mismatch
- Đệ quy qua `List`: nhận / từ chối
- Đệ quy qua `Set`: nhận / từ chối
- Đệ quy qua `Map`: nhận / từ chối value và key
- Đệ quy qua `Pair`: nhận / từ chối
- Đệ quy qua `Collection`: nhận / từ chối
- Ba alias lồng nhau `Foo`/`Bar`/`Baz` trong một module, dùng `Foo`, `Baz`, `Bar` làm kiểu
- Hai module import lẫn nhau (`doc.Doc` ↔ `node.Node`): nhận / từ chối
- `Tree<T>` generic với `Int` và `String`
- Tham số và kiểu trả về của hàm
- `is` (true/false ở tầng sâu) và `as` (lỗi ở tầng sâu)
- Vòng không chặn: `String|A`, `A?`, `A(this != null)`, `A = Int|B; B = A?`, `A = Listing<B>; B = Int|B` → lỗi cyclic; mỗi test ghép với bản có chặn tương ứng (`String|Listing<A>`, `List<A>?`, `List<A>(length < 3)`, `B = List<A>?`, `B = Int|Listing<B>`) phải chạy được, để test fail ở base (chỉ phần lỗi cyclic thì đã pass ở base)

Snippet test có sẵn `cyclicTypeAlias1/2` (vòng qua `List`/`Set`/`Map`, nay hợp lệ) được đổi thành vòng không chặn (`String | Foo`; `Int | Bar` → `Baz?` → `Foo(this != 0)`), giữ nguyên dạng output lỗi; chạy trong `base`.

## Kiểm tra trùng (chạy lại 2026-12-10)

| # | Kiểm tra | Cách làm | Kết quả |
|---|---|---|---|
| 1 | code đã có | đọc `TypeAliasTypeNode` constructor: `!typeAlias.isInitialized()` → `cyclicTypeAlias`; snippet `cyclicTypeAlias1/2` khẳng định vòng qua `List` là lỗi | chưa có |
| 2 | bị gỡ có chủ đích | `git log -- input/types/cyclicTypeAlias1.pkl` chỉ có initial commit và một refactor (#1879) | không |
| 3 | PR theo từ khoá | `gh pr list -R apple/pkl --state all --search` "cyclic typealias", "typealias recursion" → rỗng; "recursive typealias", "recursive type", "recursive type alias" → chỉ PR không liên quan (#1821 pkl:syntax, #1849 generic methods, #1838 VmType IR, #708, #1893 kotlinpoet, ...) | không có PR |
| 4 | code PR khác | `gh search code cyclicTypeAlias`: trong các repo Pkl chỉ có apple/pkl (các kết quả khác là ngôn ngữ khác: ruff, dart-lang/sdk, ezno, ...) | không |
| 5 | issue | chỉ #268 (OPEN, milestone Pkl 0.34.0, comment cuối của maintainer: đang thảo luận, chưa hỗ trợ) | không bị từ chối |
| 6 | quyết định thiết kế | Discussions #136, #1202 xin tính năng; #268 vào milestone | được chấp nhận về hướng |
| 7 | hệ sinh thái / fork | 20 fork mới push nhất (`gh api repos/apple/pkl/forks?sort=newest`): không có branch liên quan (chỉ `fix/issue-20xx`, `truffle-object-model-clean`, ...) | không |
| 8 | project này | `pkl-codegen-self-types` (codegen `this`/`module`) khác hẳn | không trùng |

## Cổng G1–G12

| # | Kết quả | Bằng chứng |
|---|---|---|
| G1 mẫu sẵn | PASS | không có kiểu đệ quy nào khác trong type system |
| G2 port từ tham chiếu | RISK thấp | ý tưởng chung (guarded recursion) có ở ngôn ngữ khác nhưng phải gắn vào Truffle AST của Pkl |
| G3 fork/PR | PASS | bảng trên |
| G4 all_used > 0 | RISK | 3/50 bài nộp ẩn khác trên pkl, không biết nội dung |
| G5 chỗ thiếu hiển nhiên | RISK | #268 công khai, có milestone; dễ là ý tưởng người khác cũng chọn |
| G6 phạm vi kiến trúc | PASS | 5 tầng ở bảng trên |
| G7 phạm vi hành vi | PASS | 14 mệnh đề, 306 từ |
| G8 repo nổi tiếng | RISK | apple/pkl ~11K stars |
| G9 thư viện nền | PASS | Truffle không có gì cho kiểu đệ quy |
| G10 file mở đầu tiên | RISK | `cyclicTypeAlias` dẫn thẳng tới `TypeAliasTypeNode`; nhưng sửa ở đó chưa đủ (instantiate, VmType, guard) |
| G11 tương tác tầng | PASS | phân giải (eager, khi định nghĩa) và kiểm tra (lazy, theo giá trị) phải phối hợp; deep copy + thay type variable phải giữ tham chiếu chưa mở |
| G12 prechecks seq length | chưa chạy | |

## Rủi ro

- Maintainer có thể làm #268 trước khi task được nộp (milestone 0.34.0); khi đó Scope Gate/R2 sẽ drop.
- Ý tưởng hiển nhiên (issue công khai) → có thể trùng bài nộp ẩn (3/50).
- Agent có thể giải bằng một chỗ sửa nhỏ (mở rộng lười trong `TypeAliasTypeNode`) nếu bỏ qua `VmType`; test hiện chỉ chạm `VmType` qua `is`/`as` và tham số hàm, nên phần `VmType` có thể không bị buộc phải sửa → run ngắn.
- Ranh giới "type argument của alias generic" (`typealias Box<T> = Listing<T>; typealias A = Box<A>`) không nêu và không test; reference báo lỗi cyclic cho trường hợp này.
- Thông báo lỗi chỉ assert chứa giá trị sai (vd `1.ms`) và không chứa "must not be cyclic"/"stack overflow"; message cyclic assert đúng nguyên văn vì repo đã có.

## Platform
- Challenge ID: kh7eqtaektqh82m3wytkve7g3d8kr8zp
- URL: https://shipd.ai/quests/olympus/challenges/kh7eqtaektqh82m3wytkve7g3d8kr8zp
- Version (create 2026-12-10): kd7awfn3k83ygyx7g0ar1mpmgs8kswdr
