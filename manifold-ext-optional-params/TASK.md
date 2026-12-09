# manifold-ext-optional-params

- Repo: https://github.com/manifold-systems/manifold (Apache-2.0, Java)
- Commit: `3d38ea86af717c486347b9e848ed29d7cb6141ee` (2026-12-07, "minor")
- Issue URL: (để trống: issue tự viết, xem `ISSUE.md`, không đăng GitHub)
- Slot lúc chọn: 3/50 all, 0/12 mine, checked 2026-12-09 (`slots.sh usable`)
- Title: Support optional parameters and named arguments in extension methods
- Language: Java (task.json `java`) — Category: Feature Request (task.json `feature_request`)
- Mode: A (task mới), Round 1, version v1

## Description (tiếng Anh, `description.md`)

Viết tiếng Việt trước (`description_vi.md`), dịch bằng `make_description.py` (gtx). Bản gtx thô: `desc-vi/description.gtx-raw.md`. 264 từ + title 10 từ = 274 từ.

Các chỗ đã sửa tay sau gtx (gtx dịch sai nghĩa hoặc vụng):
- câu mở đầu "Let the extension method use ... just like the regular manifold-params method" → "Make extension methods support ..., the same way ordinary methods do with manifold-params";
- "with static extension" → "for a static extension"; "in class `FooExt` there is `@Extension`, we declare" → "an `@Extension` class `FooExt` declares";
- "run correctly as when calling" → "behave like the calls"; "a method that usually has the same parameter list" → "an ordinary method with the same parameter list" (gtx hiểu sai "method thường");
- "The same is true for generic extension methods, which return `void` and primitive type parameters" → liệt kê đúng ba trường hợp (generic, trả `void`, tham số kiểu nguyên thủy);
- "the class extension" → "the extension class"; câu lỗi compile viết lại thành danh sách danh từ; bỏ ký tự zero-width gtx chèn vào "values".

## Kiểm tra trùng (2026-12-09/10)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có trong repo | `ExtCodeGen.addExtensionMethod`, `ParamsProcessor.makeTelescopeMethod`, `ClassSymbols` | chưa có: extension method có giá trị mặc định biến mất khỏi kiểu được mở rộng (cả lời gọi positional đủ tham số cũng "cannot find symbol" khi chạy test mới trên base) | `ParamsProcessor.java:381` todo "once optional params works w ext methods"; chạy `manifold-params-ext-test` trên base: 8 lỗi "cannot find symbol" |
| 2 | issue roadmap | #663 "manifold-params: Support optional parameters in extension methods" (maintainer, OPEN, enhancement) | maintainer muốn có, chưa làm | `gh issue view 663` |
| 3 | bug report | #692 (EotT123, ví dụ `test(@This Foo foo, String bar="", String foobar)`) | OPEN, không có PR, chỉ có comment phân tích (telescope mất `@This`) | `gh issue view 692 --comments` |
| 4 | PR theo từ khóa | `gh search prs --repo manifold-systems/manifold` "optional parameters extension", "extension method default", "named arguments extension", "params extension method" | không có kết quả | gh search (2026-12-10) |
| 5 | PR liên quan | #781 "Copy annotations for generated overloads for methods with optional parameters" (OPEN, sửa `ParamsProcessor.java` +40, test `OverloadAnnotationsTest`) | không trùng: chép annotation lên overload nói chung (issue #780, JSpecify), không đụng `ExtCodeGen`, `ClassSymbols`, không xử lý named args trên kiểu được mở rộng. Solution không chép cách làm của #781: chỉ giữ `@This`/`@ThisClass` của receiver | `gh pr view 781 --json files`, `gh pr diff 781` |
| 6 | fork / ecosystem | scout của orchestrator đã rà PR/issue/fork | không thấy (theo báo cáo scout) | scout clone `scratchpad/scout/manifold` |
| 7 | project này | `grep -ril manifold */TASK.md` | không có task manifold khác | grep |

## Các tầng phải sửa (theo solution tham chiếu)

- `manifold-core-parent/manifold/src/main/java/manifold/internal/javac/ClassSymbols.java` + `AltParserFactory.java` (mới): javac phụ (không có plugin) mà manifold dùng để làm stub của class extension parse sai cú pháp `String bar = ""`, nên symbol của class extension bị hỏng và mọi method của nó biến mất khỏi kiểu được mở rộng. Cho javac phụ dùng parser của manifold (không preprocess).
- `manifold-deps-parent/manifold-ext/src/main/java/manifold/ext/ExtCodeGen.java`: khi thêm extension method vào stub của kiểu được mở rộng: chép `@params` bỏ tên receiver; với class extension từ source (không có method do params sinh ra trong stub) đọc giá trị mặc định từ cây cú pháp, gắn `@params`, rồi sinh thêm stub cho các method giá trị mặc định `$m_p(...)` và các overload positional (telescope), tất cả mang `@ExtensionMethod` để lời gọi được đổi sang class extension.
- `manifold-deps-parent/manifold-params/src/main/java/manifold/ext/params/ParamsProcessor.java`: overload positional sinh ra giữ `@This`/`@ThisClass` trên receiver, để class extension compile sẵn (jar) vẫn cung cấp chúng như extension method (và hết cảnh báo "Maybe missing '@This'").
- `ManAttr.handleTupleAsNamedArgs_method` và `ExtensionTransformer.replaceExtCall` không phải sửa trong solution: khi stub đủ, named args dựng LetExpr trên receiver và ExtensionTransformer đổi cả lời gọi chính lẫn lời gọi giá trị mặc định sang `FooExt.m(foo, ...)`. Agent vẫn phải đọc hai chỗ này để hiểu luồng.

Solution: 4 file (1 mới), +309/−1 dòng.

## Hành vi test cần phủ (mỗi dòng một hành vi)

Module test mới `manifold-params-ext-test` (extension trong test source mở rộng class ở main source của module) và `manifold-params-ext-middle-test` (extension `StringBuilder` compile sẵn, dùng qua jar).
- Ví dụ #692: tham số tùy chọn đứng trước tham số bắt buộc; gọi bằng tên một/hai đối số, đảo thứ tự.
- Cùng method đó gọi positional đủ tham số và chỉ tham số bắt buộc.
- Tham số tùy chọn ở cuối: positional 0/1/2 đối số.
- Đối số có tên: từng tham số, đảo thứ tự.
- Positional rồi đến có tên.
- Giá trị mặc định dùng receiver và tham số trước nó (`text = thiz.getName(), width = text.length()`).
- Biểu thức receiver chỉ được tính một lần (đếm số lần gọi `nextGadget()`).
- Extension method generic (`<T> List<T> repeat(@This g, T item, int times = 2)`).
- Extension method `void`.
- Extension tĩnh `@ThisClass` (`Gadget.create(copies:3)`).
- Extension compile sẵn từ module khác: tham số cuối tùy chọn, mặc định tham chiếu tham số trước (`right = left`), tùy chọn trước bắt buộc với mặc định dùng receiver, tham số `int`, receiver tính một lần, `@ThisClass`.
- Lỗi compile (javac + plugin chạy process riêng, kiểm số dòng có lỗi, không kiểm nội dung thông báo): tên tham số sai, thiếu tham số bắt buộc, positional sau named, sai kiểu; mỗi file có cả dòng hợp lệ phải không lỗi; một file toàn lời gọi hợp lệ phải compile sạch.

## Mệnh đề yêu cầu (14)

1. Extension method (`@This`, hoặc `@ThisClass` cho extension tĩnh) khai báo được giá trị mặc định cho tham số sau receiver.
2. Ví dụ #692: hai lời gọi named compile và hành xử như lời gọi tĩnh tương ứng.
3. Bỏ được bất kỳ tham số tùy chọn nào.
4. Đối số có tên theo thứ tự bất kỳ.
5. Đối số có tên đứng sau đối số positional được.
6. Chỉ positional: gán như method thường cùng danh sách tham số (không tính receiver).
7. Áp dụng cho method generic, method `void`, tham số kiểu nguyên thủy.
8. Giá trị mặc định tính lúc gọi, dùng được receiver và tham số đứng trước.
9. Biểu thức receiver tính đúng một lần mỗi lời gọi.
10. Hoạt động khi class extension cùng module và khi compile sẵn ở module khác (jar).
11. Lỗi compile: tên tham số không tồn tại.
12. Lỗi compile: thiếu tham số bắt buộc.
13. Lỗi compile: positional sau named.
14. Lỗi compile: đối số sai kiểu.

## Rủi ro

- PR #781 (OPEN) cũng sửa `ParamsProcessor` để chép annotation lên overload sinh ra; nếu Scope Gate coi đó là "đã giải một phần" thì phần ParamsProcessor của solution trùng ý. Phần chính (ExtCodeGen, ClassSymbols/parser) không có trong #781.
- Môi trường: manifold chỉ build được bằng JDK 8 (core dùng `tools.jar`); base image chỉ có JDK 17/25 nên Dockerfile tải Temurin 8u432 (có sha256). Agent phải dùng `mvn -o` (đã có `MAVEN_ARGS` trỏ repo `/opt/m2`). Mỗi lần chạy test phải build lại core (~1–2 phút): vòng thử sai dài, có lợi cho sequence length nhưng có thể làm agent bỏ cuộc sớm.
- Extension trong test source mở rộng class cũng ở test source của cùng module không hoạt động ngay cả ở base (hạn chế có sẵn, không liên quan); test đặt class được mở rộng ở `src/main/java`. Description không nhắc tới.
- Test lỗi compile chạy javac trong process riêng với classpath của surefire (`useManifestOnlyJar=false` của root pom); chỉ kiểm số dòng có lỗi.
- Câu "positional gán như method thường" dựa vào hành vi có sẵn (telescope) của manifold-params; agent tự tìm được trong repo.
- Độ khó: chỗ hỏng đầu tiên (javac phụ parse sai) không lộ ra từ thông báo lỗi ("cannot find symbol"), phải lần qua ExtensionManifold → ExtCodeGen → ClassSymbols; sau đó còn phải hiểu luồng named args của ManAttr và cách ExtensionTransformer đổi lời gọi. Chưa chạy rollout local để đo sequence length.

## Platform
- Challenge ID: kh73wpzsfsv0ggfrd3ne94cay18krzsa
- URL: https://shipd.ai/quests/olympus/challenges/kh73wpzsfsv0ggfrd3ne94cay18krzsa
- Version (create 2026-12-10): kd78j9cstqaae48wft58b94cbs8krnfh
