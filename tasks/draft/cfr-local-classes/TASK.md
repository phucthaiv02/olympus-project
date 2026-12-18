# Task: Decompiled local and anonymous classes must recompile and behave like the original (leibnitz27/cfr)

- Repo: https://github.com/leibnitz27/cfr (MIT, Java, 2.773 stars)
- Commit: c4145259dfcd8ad3e99004e4d9ecb0aed55dcc5a (2026-06-04, "Don't lose intermediate record in switch (still messy!)"), HEAD của `master` lúc clone 2026-12-18 (`repo_check.sh`: last_commit=2026-06-04, OK). Submodule `decompilation-test/test-data` = `leibnitz27/cfr_tests`.
- Clone: `cfr-local-classes/cfr` (`git clone -c core.autocrlf=false`, đầy đủ).
- Issue URL: (trống; issue viết cục bộ ở `ISSUE.md`, không đăng)
- Slot lúc chọn: all_used 5/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`: `leibnitz27/cfr,2026-12-17,yes,MIT,5,50,0,12,`; `slots.sh need leibnitz27/cfr` không in gì, tức còn hạn)
- Title: Decompiled local and anonymous classes must recompile and behave like the original
- Language: java — Category: bugfix
- Status: PILOT (stage 1). Không có test.patch / solution.patch. Next: rollout thử (`local-rollout`); chỉ viết test/solution nếu ≥ 250K.
- Ý tưởng chọn trong 4 ứng viên đã probe trong container: xem `ideation-report.md`.

## Description (English, `description.md`)

Nguồn `description_vi.md`, dịch bằng `make_description.py` (gtx). Bản gtx thô ở `desc-vi/description.gtx-raw.md`. Sửa tay một chỗ gtx dịch tối nghĩa: "decompile any `.class` files generated with the CFR build jar from the repo" → "decompile every generated `.class` file with the CFR jar built from the repo". 283 từ, `make_description.py` không còn flag.

> Fix the way CFR decompiles local classes (classes declared in method bodies, constructors, initialization blocks or lambdas) and anonymous classes, so that the printed source can be recompiled and run exactly like the original class. For example, the source that CFR prints for method `static String f(int p) { ... class Base {...} class Derived extends Base {...} ... }` must be recompilable, and `f(1)` must return `tbase1`.
>
> In Java source, a local class is a normal class whose name is contained in a block of code. So everything it does in the original source must also be correct in the decompiled source. [đọc biến/tham số bao quanh kể cả từ field initializer và constructor; field của instance bao ngoài; kế thừa local class khác / làm lớp cha cho anonymous class; member class và static member; dùng từ local class khác hay lambda; `Loc::new`; type parameter của method generic; local record/enum/interface; local class trong lambda; anonymous class có field riêng]
>
> Use JDK 25's `javac` available in the environment, with default settings. Compile ..., decompile every generated `.class` file with the CFR jar built from the repo, then recompile ... The recompilation step must be successful, and the program must run with the same output as the original program.

(Bản đầy đủ: `description.md`.) Không có đoạn loại trừ (v1).

## Hành vi hiện tại đã chạy (`probes/`; `probes/run25.sh`: javac JDK 25 mặc định → chạy → CFR jar build từ HEAD → javac lại → chạy → diff; kết quả `probes/matrix25.txt`, chi tiết `probes/out/<probe>/{orig.out,recompiled.out,recompile.err,decompiled/}`)

| Ngữ cảnh | Probe | Kết quả @ c4145259 | Code liên quan (đã mở hoặc grep) |
|---|---|---|---|
| local class trong lambda bắt tham số lambda + biến cục bộ | `M01Lambda` | **biên dịch được, chạy khác**: `in24in34` → `in42in43` (constructor sinh ra gán `val$x = n; val$k = n2` đảo) | `op4rewriters/LambdaRewriter.java`, tham số synthetic của constructor (`InnerClassConstructorRewriter`) |
| local class kế thừa local class có capture | `M02Extends` | 7 lỗi: `super(n2)` với biến không tồn tại, `extends Base` không thấy | `InnerClassConstructorRewriter`, `LocalClassScopeDiscoverImpl` |
| anonymous class kế thừa local class có capture | `L02Capture` (`inst`) | `new Cap(this, 4){ { super(n3); } }`, `this.this$0 = l02Capture` | `AnonymousClassConstructorRewriter`, `SyntheticOuterRefRewriter` |
| local class dùng từ local class khác | `L02Capture` (`stat`) | `Cap2` bị khai báo trong `User.use()`, `new Cap2(n, string)` với constructor không tham số | `parse/utils/scope/LocalClassScopeDiscoverImpl.java`, `structured/statement/StructuredDefinition.java` |
| method reference / lambda tạo local class có capture | `L02Capture` (`lambdas`) | không biên dịch (`K::new`, `new K()::v`) | `LambdaRewriter` |
| member class của local class | `L04Nested`, `M09Member` | tên in ra `1Outer1.Inner1`, `class 1Out.In {` | `types/InnerClassInfo*.java`, `entities/ClassFile.java`, `classfilehelpers/*Dumper*` |
| local enum, local interface (Java 16) | `P02Inner`, `M06Iface`, `L04Nested` | in `static interface I {` / `static enum E {` trong thân method → lỗi cú pháp, phần còn lại của method rơi ra ngoài class | `entities/classfilehelpers/` (modifier khi dump class cục bộ), `AccessFlag` |
| anonymous class có field riêng, dùng field của instance bao ngoài (javac 25) | `M05Anon` | `M05Anon m05Anon2 = m05Anon;` (biến không tồn tại), `new Comparator<String>(this){}` | rewriter constructor anonymous; javac 25 gán `this$0` trước `super()` (issue #265) |
| local class trong constructor (javac 25) | `M04Ctor` | `Objects.requireNonNull(m04Ctor);` sót trong constructor của local class (javac 18+ bỏ `this$0` không dùng nhưng giữ null check) | `SyntheticOuterRefRewriter`, `InnerClassConstructorRewriter` |
| local class trong method generic dùng `T` | `L03Generic` | `Comparable cannot be converted to T` | suy luận kiểu biến cục bộ với type của local class |
| local record dùng làm type argument trước khai báo | issue #275 (chưa probe riêng) | local record khai báo sau chỗ dùng | chỗ khai báo |
| **đang đúng (regression)** | `L01Scope` (vòng lặp, if/else cùng tên `A`, switch case), `L05Same` (cùng tên trong nhiều method + member class cùng tên), `M03ThisCtor` (`this(...)`), `M07Init` (field initializer, khối `{}`), `M08Generic`, phần static initializer của `M04Ctor` | OK | |

Probe ngoài phạm vi (ứng viên đã loại, không thuộc task): `P01Finally` (chạy khác), `P03Arith`, `P04Switch` (`void var1_4;`), `P05Generics`, `P08Instanceof`, `M10Shadow` (biến `String` += trong vòng lặp suy ra `Object`; có local class trong probe nhưng lỗi là suy luận kiểu chuỗi, chưa xác định liên quan). `P06Loops`, `P07TWR` OK.

## Kiểm trùng (2026-12-18)

| # | Kiểm tra | Từ khoá / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code trong repo | `code_check.sh` "local class", `LocalClass`, `isLocal`, `EnclosingMethod`, `val$` (`dup/code_check.txt`) | có hỗ trợ một phần từ 2013, chưa đúng ở 11 ngữ cảnh probe | commit `c5c922e4` (2013 "Declare local classes in the correct scope"), `ca4e357c`, `f7bd7802` (2018 "method scoped classes in lambdas"), `a2547c3c`; probe `matrix25.txt` |
| 2 | bị gỡ có chủ đích | như trên | không | không commit gỡ/revert nào |
| 3 | PR theo từ khoá | `dup_search.sh` 11 cụm: local class(es), local enum/interface/record, anonymous class, captured variable, `val$`, `this$0`, inner class of local, method local class (`dup/dup_search.txt`) | không PR nào làm việc này | PR khớp `this$0` đều khác chủ đề (#383 instanceof, #372 switch pattern, #300, #290 …) |
| 4 | code của PR khác | `pr_code_check.sh --grep "LocalClass|isLocal|val\$|EnclosingMethod|InnerClassConstructor|AnonymousClass"` trên `op4rewriters`, `entities`, `parse/expression` (`dup/pr_code_check.txt`) | không PR nào thêm code về local class; #384 (merged) chỉ đơn giản hoá đọc attribute | #392 (OPEN, Nash21979) sửa `VariableNameTidier` cho tên biến trong lambda lồng (khác cơ chế, gần ngữ cảnh "lambda"); #393, #391 khác |
| 5 | issue tương tự | `issue_check.sh show` #275, #265, #240, #50 (`dup/issue_check.txt`) | #275 OPEN bug (local record khai báo sau chỗ dùng, 0 comment, không PR); #265 OPEN bug (synthetic field trước `super`, không PR); #240 OPEN (nested class lặt vặt); #50 đã sửa 2019 | không issue nào bị not_planned/wontfix, không PR liên kết |
| 6 | quyết định thiết kế | `contributing.md` | không bác; "Java above 6" chỉ nói về source của CFR, không về class file được dịch ngược | `contributing.md` |
| 7 | hệ sinh thái / fork | 25 fork push mới nhất, so `master...fork:branch` cho mọi nhánh của 14 fork đầu (PotatoSheesh94, JoyelTheDev, Nash21979, nbauma109 ~30 nhánh `fix/issue-*`, jherediaramirez, liufeias, Ninhache …); `cfr_tests` PR #2–#18 | không nhánh/fixture nào về local class (nbauma109: line number inner class #292, #246, #266, #284, #325, #339, #341, #342, #345, #361, #386, #389; Nash21979: #339, #342, #361; PotatoSheesh94: nâng JDK build) | output lệnh `gh api compare` (ghi trong ideation) |
| 8 | project này | `grep -ril "leibnitz27/cfr" */TASK.md` | không task nào khác trên cfr | — |

## Các tầng phải sửa (dự kiến; file đã grep/mở)

1. Đọc class file và quan hệ lồng: `entities/ClassFile.java`, `entities/attributes/AttributeInnerClasses.java`, `AttributeEnclosingMethod.java`, `bytecode/analysis/types/InnerClassInfo.java`, `InnerClassInfoUtils.java`, `JavaRefTypeInstance.java`: tên hiển thị của member class trong local class, cờ local/anonymous, static ngầm định của local enum/record/interface.
2. Constructor và tham chiếu synthetic: `op4rewriters/InnerClassConstructorRewriter.java`, `AnonymousClassConstructorRewriter.java`, `SyntheticOuterRefRewriter.java`, `parse/expression/ConstructorInvokationSimple.java`, `op2rewriters/GetClassTestInnerConstructor.java`: bỏ đối số capture/outer ở lời gọi (kể cả từ local class khác, anonymous subclass, `super(...)`), thứ tự `val$` ↔ biến, `this$0`/`requireNonNull` trước `super()` (javac 25).
3. Lambda và method reference: `op4rewriters/LambdaRewriter.java`: local class khai báo trong thân lambda (capture tham số lambda), `Loc::new`, `new Loc()::m`.
4. Chỗ khai báo: `parse/utils/scope/LocalClassScopeDiscoverImpl.java`, `AbstractLValueScopeDiscoverer.java`, `parse/lvalue/SentinelLocalClassLValue.java`, `structured/statement/StructuredDefinition.java`, `Op04StructuredStatement.java`: khai báo ở khối chung bao mọi chỗ dùng (kể cả dùng trong local class khác, làm type argument).
5. Dumper: `entities/classfilehelpers/AbstractClassFileDumper.java` và các dumper enum/interface/record: modifier hợp lệ cho class cục bộ, tên ngắn.
6. Kiểu: `transformers/ObjectTypeUsageRewriter.java`, generic placeholder trong local class (`L03Generic`).

Mẫu có sẵn để chép: xử lý member inner class (`InnerClassConstructorRewriter`) và anonymous class đơn giản đã có; nhưng mỗi ngữ cảnh hỏng là một tương tác khác (G1 RISK thấp). Không có cài đặt tham chiếu port được (Vineflower/Procyon kiến trúc khác hẳn).

## Cổng G1–G15

| # | Kết luận | Bằng chứng |
|---|---|---|
| G1 mẫu trong repo | RISK (thấp) | member inner class và local class đơn giản đã chạy (L01, L05, M03, M07); các ngữ cảnh hỏng là tương tác riêng (lambda, kế thừa, anonymous subclass, javac 25) |
| G2 port từ tham chiếu | PASS | Vineflower/Procyon/Fernflower xử lý local class theo kiến trúc khác, không chép từng dòng vào op4 rewriters của CFR |
| G3 PR/nhánh làm cùng | PASS | không PR (mọi trạng thái), không nhánh fork nào (bước 4, 7) |
| G4 all_used > 0 | RISK | 5/50 bài ẩn; người khai thác round-trip đang sửa các issue số (#339, #342, #361, #386, #389) và pattern matching (maintainer). Local class không là "chỗ thiếu hiển nhiên nhất"; #275/#265 là issue mở có thể bị nhắm |
| G5 obvious gap / test suite chính thức | PASS | không có bộ test chính thức; `cfr_tests` chỉ so output dịch ngược với expected text |
| G6 ≥ 3 tầng | PASS | 6 tầng ở trên, mỗi tầng ứng với ít nhất một probe hỏng |
| G7 phạm vi hành vi | PASS | một bất biến (round-trip) + danh sách nhóm ngữ cảnh; 283 từ, ~13 mệnh đề |
| G8 repo nổi tiếng | PASS | 2,8K stars, 5/50 |
| G9 thư viện nền làm sẵn | PASS | CFR không có dependency |
| G10 lần thử đầu sai | PASS (dự đoán, chưa đo) | bản đầu: bỏ `static` cho local enum/interface + sửa tên `1Outer1` → hết lỗi cú pháp, nhưng mỗi lần biên dịch lại mới lộ tầng kế: `super(n2)`/số đối số constructor (M02, L02), `this$0`/`requireNonNull` javac 25 (M04, M05), chỗ khai báo khi dùng chéo (L02 `stat`), và `M01Lambda` biên dịch được nhưng chạy khác (chỉ thấy khi so output) |
| G11 một chiều hay phối hợp | PASS | thông tin capture lấy từ phân tích class lồng phải khớp với lời gọi constructor ở method ngoài, với lambda và với chỗ khai báo; thứ tự xử lý class lồng/ngoài quyết định kết quả |
| G12 prechecks | n/a | chưa push (pilot) |
| G13 ≥ 6 ngữ cảnh, không hook chung | PASS | 11 ngữ cảnh hỏng ở ≥ 6 nhóm file khác nhau (bảng trên); không một hàm chung |
| G14 vòng thử đắt | PASS (vừa) | xem "Đo vòng thử" bên dưới |
| G15 oracle ngoài | PASS | `javac` + JVM JDK 25 trong image; description chỉ đưa một ví dụ (một giá trị trả về), không có output cho các ngữ cảnh khác |

## Đo vòng thử (G14)

Container probe (`olympus-base-jvm` + JDK 8, `--memory 1200m --cpus 2`, máy đang chạy 2 rollout): sửa 1 file → `mvn -o -q -T 1 -DskipTests package` 94 s (biên dịch lại toàn bộ); round-trip 5 chương trình 37 s (~7 s mỗi chương trình).

Image cuối `olympus-task-cfr-local-classes:dbbb4847fce8` (uid 1000, `HOME=/home/model`, `--network none`, `--memory 1200m --cpus 2`, máy đang chạy 2–3 rollout; `probes/measure-image.txt`): `touch LambdaRewriter.java` → `mvn -o -q -T 1 -DskipTests package` 88 s; `mvn -o compile` không đổi gì 41 s; round-trip `M01Lambda` 11 s (OUTPUT-DIFF như probe), `M02Extends` 5 s (7 lỗi như probe). Một vòng sửa→thấy kết quả ≈ 1,5–2 phút qua Maven.

Rủi ro P3: agent có thể chỉ `javac` lại vài file vào `target/classes` (vài giây) thay vì Maven; vẫn phải round-trip từng chương trình (~7 s).

## Hành vi test cần phủ (mỗi dòng một chương trình round-trip, so output)

- local class trong lambda bắt tham số lambda + biến cục bộ (output, không chỉ biên dịch)
- local class kế thừa local class có capture; anonymous class kế thừa local class có capture
- local class dùng từ local class khác; local record làm type argument trước khai báo
- `Loc::new`, `new Loc()::m`, lambda tạo local class trong vòng lặp
- member class và static method trong local class (Java 16+)
- local enum (có constant body, implements local interface), local interface có default method, local record có compact constructor và static method
- anonymous class có field riêng + dùng field của instance bao ngoài; anonymous class implements interface trong method instance
- local class trong constructor, static initializer, instance initializer
- local class trong method generic dùng type parameter
- regression: các probe đang đúng (L01, L05, M03, M07, M08) và `mvn test` của repo (decompilation-test với test-data)

## Mệnh đề yêu cầu (~13)

1 source dịch ngược của local/anonymous class biên dịch lại được; 2 chạy giống class gốc; 3 đọc biến cục bộ/tham số bao quanh, kể cả từ field initializer và constructor; 4 đọc field của instance bao ngoài; 5 kế thừa local class khác; 6 làm lớp cha cho anonymous class; 7 member class và static member; 8 dùng từ local class khác hoặc lambda; 9 `Loc::new`; 10 type parameter của method generic; 11 local record/enum/interface; 12 local class trong lambda; 13 anonymous class có field riêng; oracle: javac JDK 25 mặc định → CFR → javac → cùng output.

## Rủi ro

- Độ dài run chưa đo (dự đoán sai 12/12). Nguy cơ: vòng rebuild rẻ nếu agent biên dịch từng file; agent có thể tự viết harness round-trip và fuzz như brython (248K, cận ngưỡng).
- Quá khó: 11 ngữ cảnh độc lập trong code cũ khó đọc (op4 rewriters). Khi viết test, giữ số chương trình ở mức solution tham chiếu làm được; tách ngữ cảnh nào quá sâu thì bỏ khỏi test và description (Mode B).
- Scope Gate: #275/#265 là issue mở; bài ẩn (5/50) có thể đã nhắm một phần. Description gói chúng vào bất biến chung.
- Fairness: test chỉ so stdout của chương trình deterministic; không so text dịch ngược với expected (CFR có nhiều cách in hợp lệ).
- Môi trường: Maven phải chạy trên JDK 8 (`JAVA_HOME=/opt/jdk8`, source 1.6); `java`/`javac` trên PATH là JDK 25. Agent đổi `JAVA_HOME` sang 25 sẽ không build được (javac 25 không nhận `-source 1.6`).
