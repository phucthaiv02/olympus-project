# Ideation — leibnitz27/cfr @ c4145259dfcd8ad3e99004e4d9ecb0aed55dcc5a (2026-12-18)

Repo: MIT, Java, 2.773 stars, slot toàn platform 5/50, của mình 0/12, kiểm 2026-12-17 (`slots.sh usable`: `leibnitz27/cfr,2026-12-17,yes,MIT,5,50,0,12,`; `slots.sh need` không in). `repo_check.sh`: OK, commit cuối 2026-06-04 (trong 12 tháng), nhánh `master`, SHA trên là HEAD.

Cách làm: không đoán, viết chương trình probe cho từng khái niệm ứng viên và chạy round-trip trong container từ `olympus-base-jvm` (`--memory 1200m --cpus 2`): `javac` JDK 25 (mặc định, class file v69) → chạy → CFR (jar build từ HEAD bằng JDK 8, Maven `-T 1`) → `javac` lại → chạy → diff. Probe ở `probes/src/`, script `probes/run25.sh`, bảng kết quả `probes/matrix25.txt`, output và source dịch ngược ở `probes/out/<probe>/`. (Lượt đầu cũng chạy `--release 11/17/21` và javac 17: các lỗi local class giữ nguyên, trừ M05 chỉ hỏng với javac 25.)

Kết quả 23 probe: 6 OK, 2 chạy ra output khác, 15 không biên dịch lại được.

G4: các slot ẩn (5/50) và các PR/issue mới nhất (Nash21979 #391–#393, nbauma109 nhiều nhánh `fix/issue-*`, issue #386/#387/#389 tháng 6–9/2026 kiểu "output does not recompile", "silent semantic change") cho thấy đã có người khai thác repo theo kiểu round-trip. "Chỗ thiếu hiển nhiên nhất" là pattern matching Java 21 (record pattern, switch pattern): maintainer đang làm (commit cuối "prep for record patterns", "Don't lose intermediate record in switch"). Tránh.

## Ứng viên

### 1. Local class và anonymous class round-trip đúng — CHỌN

- Chỗ thiếu: CFR có hỗ trợ "method scoped classes" từ 2013 (commit `c5c922e4`, `ca4e357c`, `f7bd7802`, `a2547c3c`) nhưng sai ở nhiều ngữ cảnh mà javac hiện đại sinh ra.
- P1 (11 ngữ cảnh sai, mỗi cái một đường code; 6 ngữ cảnh đang đúng để làm regression):
  - local class khai báo trong lambda, bắt tham số lambda + biến cục bộ: **chạy ra khác** (`M01Lambda`: gốc `in24in34`, dịch ngược `in42in43`, đối số capture đảo chỗ) — LambdaRewriter / thứ tự tham số synthetic;
  - local class kế thừa local class có capture (`M02Extends`, 7 lỗi: `super(n2)` biến không tồn tại, `extends Base` không thấy) — rewriter constructor + chỗ khai báo;
  - anonymous class kế thừa local class có capture (`L02Capture`: `new Cap(this, 4){ { super(n3); } }`) — AnonymousClassConstructorRewriter;
  - local class được dùng từ local class khác (`L02Capture` `stat`: `Cap2` bị khai báo trong method của `User`, `new Cap2(n, string)` sai số đối số) — LocalClassScopeDiscoverImpl / chỗ khai báo;
  - member class của local class (`L04Nested`, `M09Member`: tên in ra `1Outer1.Inner1`, `class 1Out.In`) — InnerClassInfo / tên class trong dumper;
  - local enum / local interface (`P02Inner`, `M06Iface`, `L04Nested`: in `static interface`, `static enum` trong thân method → lỗi cú pháp, phần sau của method rơi ra ngoài) — dumper modifier;
  - anonymous class có field riêng + instance bao ngoài với javac 25 (`M05Anon`: `this$0` gán trước `super()`, biến `m05Anon` không tồn tại; `new Comparator<String>(this){}` "anonymous class implements interface; cannot have arguments") — rewriter constructor anonymous, issue #265;
  - local class trong constructor với javac 25 (`M04Ctor`: `Objects.requireNonNull(m04Ctor)` còn sót trong constructor của local class, javac 18+ bỏ `this$0` không dùng nhưng giữ null check) — SyntheticOuterRefRewriter / InnerClassConstructorRewriter;
  - method reference tới local class có capture (`L02Capture` `lambdas`: `K::new`, `new K()::v`) — LambdaRewriter;
  - local class trong method generic dùng `T` (`L03Generic`: `Comparable cannot be converted to T`) — type/generic;
  - local record dùng làm type argument trước khi khai báo (issue #275, chưa probe riêng) — chỗ khai báo.
  - Đang đúng: local class trong vòng lặp/khối if/switch cùng tên (`L01Scope`, `L05Same`), `this(...)` (`M03ThisCtor`), field initializer + khối khởi tạo (`M07Init`), generic đơn giản (`M08Generic`), static initializer (`M04Ctor` phần `SI`).
  - Không có hook chung: code liên quan nằm rải ~40 file ở `entities/` (ClassFile, AttributeInnerClasses, AttributeEnclosingMethod, classfilehelpers dumpers), `bytecode/analysis/types/InnerClassInfo*`, `opgraph/op4rewriters/` (InnerClassConstructorRewriter, AnonymousClassConstructorRewriter, SyntheticOuterRefRewriter, LambdaRewriter, NonStaticLifter), `parse/utils/scope/LocalClassScopeDiscoverImpl`, `structured/statement/StructuredDefinition`, `parse/expression/ConstructorInvokationSimple`.
- P2: `javac` + JVM JDK 25 trong image (round-trip). Description không đưa output nào ngoài một ví dụ một dòng.
- P3: đo trong container probe (2 CPU, máy đang chạy 2 rollout): `mvn -o package -DskipTests` sau khi sửa 1 file = 94 s (maven-compiler biên dịch lại cả ~700 file); round-trip 1 chương trình ≈ 7 s. Đo lại trong image cuối: xem `TASK.md`.
- P4: bản đầu hợp lý (bỏ `static` cho local enum/interface, sửa tên `1Outer1` → `Outer1`) chỉ làm hết lỗi cú pháp; sau đó mỗi lần biên dịch lại mới lộ lỗi kế: đối số capture sai thứ tự (chỉ lộ khi chạy, không có lỗi compile), số đối số constructor khi tạo từ local class khác, anonymous subclass có capture, `requireNonNull`/`this$0` trước `super()` của javac 25, chỗ khai báo khi local class dùng chéo nhau.
- Trùng: không PR/nhánh/fork nào (chi tiết `TASK.md`). Issue mở liên quan: #275 (local record khai báo sau chỗ dùng, 0 comment), #265 (synthetic field trước `super`, 1 comment), #240 (nested class lặt vặt).
- Gates: G13 PASS, G14 PASS (vừa), G15 PASS, G10 PASS (dự đoán).

### 2. try/finally lồng nhau và `return`/`throw` trong `finally` — LOẠI (G7, G13)

- Probe `P01Finally`: chạy ra khác (exception `b` thoát ra thay vì bị bắt; `f3` sai luồng). `P07TWR` (try-with-resources) OK.
- Loại: structuring try/finally là một bài toán thuật toán lớn trong một hệ con (`op3rewriters` finally analysis), không phải một khái niệm đi qua nhiều tầng; hành vi không gom được thành vài quy tắc đóng (G7); repo có hàng chục issue "Unable to fully structure code" mở (#360, #382, #387) — dễ trùng với bài ẩn.

### 3. Biến pattern của `instanceof` trong điều kiện phức (`||`, `!`, vòng `while`) — LOẠI (G13, G4)

- Probe `P08Instanceof`: `(object2 = (CharSequence)object).length()` không biên dịch; switch pattern trên sealed interface in case bị dominated.
- Loại: tập trung ở `InstanceofMatchTidyingRewriter` + switch pattern (một hook); maintainer vừa làm (#380 "Partfix j18 instanceof", #385 đóng 2026-05, commit cuối về record pattern) — đúng chỗ G4 cảnh báo.

### 4. Nối chuỗi `makeConcatWithConstants` toàn hằng / suy luận generic — LOẠI (G13)

- Probe `P03Arith`: recipe toàn hằng (`"" + 1 + 2 + '3' + ... + null + 1.0f`) in ra lời gọi `StringConcatFactory.makeConcatWithConstants(...)` thô. `P05Generics`, `M10Shadow`: kiểu suy ra sai (`TreeMap<Object,List>`, `List<Long>` cho `List.of(1, 2.5, 3L)`, biến `String` thành `Object`).
- Loại: nối chuỗi là một điểm quyết định trong một rewriter; suy luận generic không có tập quy tắc đóng (G7) và không có khái niệm chung.
