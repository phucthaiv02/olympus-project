# pkl-codegen-self-types

- Repo: https://github.com/apple/pkl (Apache-2.0, Java/Kotlin)
- Commit: `a094178eea613711f850db40878d0c379eb724d3` (2026-12-07, "Fix naming and typo in tutorial part 3 (#2043)")
- Issue URL: (để trống: issue tự viết, xem `ISSUE.md`, không đăng GitHub)
- Slot lúc chọn: all_used/all_cap = 3/50, mine_used/mine_cap = 0/12, kiểm ngày 2026-12-09 (`slots.sh usable`); `slots.sh need apple/pkl` không in gì (còn hạn) lúc 2026-12-09.
- Title: Support Pkl self types (`this` and `module`) in the Java and Kotlin code generators
- Language: Java (task.json `java`) — Category: Feature Request (task.json `feature_request`, mã chữ thường vì CLI shipd 0.4.3 từ chối "Java"/"Feature Request")
- Mode: A (task mới), Round 1
- Challenge ID: kh7fydzthy47h505xbw58tp9r58ksy92 (version v0 = kd74ed109rq7dyk218x14kdwj58krkra, tạo 2026-12-09 bằng `shipd problems create -d`)
- Challenge URL: https://shipd.ai/quests/olympus/challenges/kh7fydzthy47h505xbw58tp9r58ksy92

## Description (tiếng Anh, `description.md`)

Viết tiếng Việt trước (`description_vi.md`), rồi **dịch tay** sang tiếng Anh theo chỉ đạo của người dùng (không chạy `make_description.py`/gtx). 317 từ + title 14 từ = 331 từ.

Xem `description.md`.

## Kiểm tra trùng (2026-12-09)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có trong repo | `PType.THIS`, `PType.MODULE`, "self type", `TypeVariableName` trong `pkl-codegen-*` | chưa có: cả hai generator ném lỗi | `JavaCodeGenerator.kt:794-799`, `KotlinCodeGenerator.kt:692-697` (TODO "support self types: `class Foo<T extends Foo<T>>`") |
| 2 | từng bị gỡ có chủ đích | `git log -S"PType.THIS" -- pkl-codegen-*` | không: TODO được thêm ở #1708 (2b697015), chưa ai gỡ gì | `git log` |
| 3 | PR theo từ khóa | `gh search prs --repo apple/pkl` "self types", "self type codegen", "this type java code generator", "this types are not supported", "module type codegen" | chỉ có #1708 (merged, thêm `this` vào pkl-core; codegen chỉ thêm nhánh ném lỗi + TODO), #1847, #1838 (core), #1257 (Object.toMixin, không liên quan) | gh search |
| 4 | code của PR khác | PR đang mở chạm `pkl-codegen-*`/`pkl-config-java/src/main`: #2036 (JSpecify), #970 (record generator), #1802 (draft, chỉ test), grep diff `PType.THIS`/self type | không PR nào xử lý self type; #970 dùng `TypeVariableName` cho builder record, không phải self type; #2036 cùng sửa `JavaCodeGenerator.kt` (rủi ro xung đột, không trùng) | `gh pr diff 970/2036`, `gh pr view 1802 --json files` |
| 5 | issue tương tự | "self types" | #1612, #1730 (closed: đề xuất self type cho ngôn ngữ, đã làm ở #1708), #308 (module self type inline, ngôn ngữ) | không có issue nào về codegen |
| 6 | quyết định thiết kế | review #1708 | bioball/HT154 bàn về self type ở core; TODO trong codegen do maintainer để lại, không có phản đối | `gh api repos/apple/pkl/pulls/1708/comments` |
| 7 | hệ sinh thái / fork | `gh search prs` không lọc repo ("pkl codegen self type", ...); quét branch của 73 fork push sau 2026-08-01 (compare với `apple:main`, lọc message self/this type/codegen) | không tìm thấy (xem CHECK-LOG) | gh search, compare API |
| 8 | project này | `grep -ril "apple/pkl" */TASK.md` | không có task pkl khác trong project | grep |

## Các tầng phải sửa

- `pkl-codegen-java` `JavaCodeGenerator`: ánh xạ kiểu phụ thuộc ngữ cảnh class (self type = class hoặc biến kiểu `T`), khai báo `T extends C<T>`, superclass `Base<T>`/`Base<Leaf>`, wildcard `C<?>` khi tham chiếu nơi khác, `with...`/`equals` của class generic.
- `pkl-codegen-kotlin` `KotlinCodeGenerator`: tương tự (`T : C<T>`, `C<*>`, `copy` override trong subclass).
- `pkl-config-java` `Reflection.uncapture`: khi decode vào `Node<?>`, tham số kiểu `T` bị capture thành `?` mất bound nên property `parent`/`children` bị gán `PObject` (ClassCastException); sửa để capture không bound dùng bound của biến kiểu (`Node<?>`), kể cả bên trong tham số kiểu (`List<CAP>`).

## Hành vi test cần phủ (mỗi dòng một hành vi)

- Java/Kotlin: class final dùng `this` (trực tiếp, nullable, `List<this>`, `Mapping<String, this>`) → chính class đó; không có tham số kiểu; constructor; `withFriend(Person)` trả `Person`.
- Java/Kotlin: module final dùng `module` → class module.
- Java/Kotlin: class abstract/open dùng `this` → đúng một tham số kiểu bound `C<T>`; property kiểu `T`.
- Java/Kotlin: subclass open → `Node<T> extends Base<T>`, constructor nhận `T`.
- Java/Kotlin: subclass final → `Leaf extends Node<Leaf>`, `Plain extends Base<Plain>`; constructor, `withParent(Leaf)` (Java), `copy` (Kotlin) dùng `Leaf`.
- Java/Kotlin: class open không dùng `this` → không có tham số kiểu, tham chiếu không có wildcard.
- Java/Kotlin: tham chiếu nơi khác → `Node<?>`/`Node<*>` (property module, nullable, `List`, `Mapping`, module import).
- Java/Kotlin: module open dùng `module` → tham số kiểu; module extends → `Base<Derived>`.
- Java: getter (`generateGetters`) trả `T`.
- Java: decode bằng `pkl-config-java` vào class final, subclass final, và property kiểu `Node` (generic) với `parent`/`children` lồng nhau.

## Mệnh đề yêu cầu (≈13)

1. Java và Kotlin generator hỗ trợ `this` và `module`.
2. Class/module không thể có con → self type là chính kiểu sinh ra.
3. Class open/abstract (cả module open) dùng self type (của nó hoặc class cha) → đúng một tham số kiểu tự giới hạn.
4. Property self type có kiểu `T` (ví dụ `parent: T?`, `children: List<T>`).
5. Class không dùng self type → không có tham số kiểu.
6. Subclass không open truyền chính nó cho class cha.
7. Subclass open truyền tham số kiểu của nó.
8. Với subclass final, constructor và `with...`/`copy` dùng kiểu subclass.
9. Tham chiếu nơi khác dùng wildcard `Node<?>` / `Node<*>` (kể cả trong `List`, module import).
10. `this` dùng được trong nullable và tham số kiểu.
11. Code sinh ra compile được.
12. `pkl-config-java` decode được vào class sinh ra.
13. Kể cả property có kiểu là class generic (`anyNode`), với `parent`/`children` lồng nhau.

## Rủi ro

- Phạm vi hai generator + pkl-config-java: có thể bị đếm là nhiều nhóm (Java, Kotlin, decode). Đã gom thành một quy tắc chung; 331 từ.
- Tên tham số kiểu (`T`) không được test; test chỉ kiểm tra cấu trúc (một tham số, bound `C<T>`).
- Java: `List<this>` trong class generic có thể sinh `List<T>` hoặc `List<? extends T>`; test chấp nhận cả hai.
- Decode chỉ test cho Java (pkl-config-kotlin không có trên classpath test của pkl-codegen-kotlin; pkl-config-java là `compileOnly` của pkl-config-kotlin), description chỉ hứa `pkl-config-java`.
- Độ khó: phần codegen khá thẳng; độ sâu nằm ở ngữ cảnh self type khi sinh constructor/`with`/`copy` của subclass, module extends qua file khác, và lỗi decode trong `pkl-config-java` (geantyref capture) mà agent phải tự phát hiện. Có thể Orion giải nhanh → cần rollout local để đo.
- PR #2036 đang mở cũng sửa `JavaCodeGenerator.kt` (không trùng tính năng).
