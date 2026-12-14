# jpype-project/jpype — ý tưởng task (scout 2026-12-11)

- Repo: https://github.com/jpype-project/jpype (Apache-2.0, ~1.3K stars, slot 0/50)
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/jpype`
- HEAD: `95ba5d3c6d263186b91a70888995e460c19526a7` (2026-12-05, "Make a second JVM shutdown a no-op (#1697) (#1703)")
- Không chạy được gì trên host (không Docker, không JDK build) → mọi hành vi hiện tại dưới đây là **đọc code, chưa kiểm** trừ khi ghi khác.

## Bối cảnh repo (quan trọng cho kiểm trùng)

- Tốc độ sửa lỗi cực cao: ~95 PR open, phần lớn mở trong 2 tuần gần nhất (1640–1746), gần như toàn bộ là bug-fix quét có hệ thống (crash, leak, overload cache, buffer/numpy, char, dbapi2, javadoc, signal). Issue mở cũng đều là bug đang được sửa. ⇒ **Mọi ý tưởng dạng bug-fix gần như chắc chắn trùng hoặc sắp trùng.** Chỉ ý tưởng dạng *tính năng mới* mới còn đất.
- Kiến trúc **tập trung**: mọi chuyển đổi Python→Java đi qua `JPClass::findJavaConversion` + `JPClassHints` (`native/common/jp_classhints.cpp`), user conversion qua `JConversion` (`jpype/_jcustomizer.py`, `jpype/protocol.py`). Java→Python đi qua `JPClass::convertToPythonObject`. Tức là ý tưởng "thêm một ánh xạ kiểu" thường chỉ cần sửa một chỗ → P1 yếu. Đây là lý do chính phần lớn ý tưởng dưới đây yếu.
- Build: scikit-build-core + CMake (`CMakeLists.txt`, `native/CMakeLists.txt`, 56 file C++ ~19.5K dòng) + Ant cho `org.jpype.jar` (`native/build.xml`, 41 file Java; CMake gọi ant mỗi lần build editable khi có JDK, `CMakeLists.txt:72-108`). Test harness Java: `test/build.xml` (ant), và test có thể tự compile Java lúc chạy bằng `javax.tools` (vd `test/jpypetest/test_imports.py:146-170`) → hidden test viết class Java ngay trong test, không cần sửa harness.
- Dockerfile gợi ý (chưa kiểm): base `olympus-base-python` + `apt-get install -y openjdk-17-jdk-headless ant cmake ninja-build g++` + `pip install scikit-build-core pytest packaging numpy` lúc build, rồi `pip install --no-build-isolation -e .` (editable "redirect", `pyproject.toml:[tool.scikit-build]`) và `ant -f test/build.xml`. Ant không cần mạng (không dùng ivy cho jar chính). Chạy offline được.
- P3 ước lượng (chưa đo): sửa Python thuần → 0 s build (editable redirect), mỗi lần pytest ~2–5 s (khởi JVM). Sửa C++ → rebuild incremental ~20–60 s (+ cmake reconfigure của scikit-build-core). Sửa Java → ant ~10–20 s. Ý tưởng chỉ chạm Python ⇒ vòng thử vài giây (mốc brython 248K).

---

## Ý tưởng 1 (xếp hạng 1): Dùng kiểu generic khai báo (`List<Integer>`, `Map<String, Short>`, `Function<Integer,Integer>`) để chuyển đổi phần tử/giá trị trả về từ Python

**Title kiểu issue:** "Python containers and callables passed to parameterized Java types ignore the declared type arguments (List<Integer> receives Longs)"

**Hành vi muốn:** khi một giá trị Python được chuyển sang một kiểu Java *có tham số kiểu* mà tham số kiểu xác định được (từ chữ ký method/constructor/field khai báo, hoặc giải được qua class con `class IntRepo extends Repo<Integer>`), thì mỗi phần tử / key / value / giá trị trả về của callable được chuyển như thể truyền vào một tham số có kiểu đó. Không xác định được (raw type, `T` chưa ràng buộc, `?`, `Object`) thì giữ nguyên hành vi cũ.

**Ví dụ nhỏ:**
```java
public class Sink {
  public static int sum(List<Integer> xs) { int s = 0; for (int x : xs) s += x; return s; }
  public static int apply(Function<Integer,Integer> f) { Integer r = f.apply(1); return r; }
  public Map<String, List<Short>> table;
}
```
```python
Sink.sum([1, 2, 3])          # hiện tại (đọc code, chưa kiểm): ClassCastException Long→Integer
Sink.apply(lambda x: x + 1)  # hiện tại: ClassCastException (proxy trả java.lang.Long)
s.table = {"a": [1, 2]}      # hiện tại: HashMap<String, ArrayList<Long>> → đọc ra lỗi ở Java
```
Lý do (đọc code): `_JSequenceConvert` gọi `Arrays.asList(obj)` (`jpype/protocol.py:91-94`), `_JMapConvert` đặt `hm[p] = v` (`protocol.py:106-111`), cả hai chuyển phần tử theo đích `Object`; Python `int` → `Object` luôn box thành `java.lang.Long` (`native/common/jp_classhints.cpp:821-866`, closure `_java_lang_Long` dòng 849). Chữ ký chỉ mang kiểu đã xóa: `TypeManager.populateMethod` gửi `getParameterTypes()`/`getReturnType()` (`native/jpype_module/src/main/java/org/jpype/manager/TypeManager.java:262-299`), field gửi `field.getType()` (`TypeManager.java:584-588`); proxy gửi `method.getReturnType()` (`native/jpype_module/src/main/java/org/jpype/proxy/JPypeProxy.java:105-116`). Toàn repo không có `getGeneric*`/`ParameterizedType` (grep rỗng).

**P1 – ngữ cảnh (mỗi cái một đường code riêng, không có hook chung):**
1. Tham số method/constructor: Java `TypeManager.populateMethod` → JNI `TypeFactoryNative.populateMethod` (`native/common/jp_typefactory.cpp:429-441`) → `JPMethod::setParameters` (`native/common/jp_method.cpp:41`) → match/convert từng tham số (`jp_method.cpp:64,195,201`) → converter Python `JConversion(jcls, obj)` gọi qua `JPPythonConversion` (`jp_classhints.cpp:153-170`) — callback hiện chỉ nhận `jcls`, phải đưa thêm thông tin generic.
2. Gán field: `TypeManager.java:584-588` → `defineField` (`jp_typefactory.cpp:382`) → `JPField` (`native/common/jp_field.cpp:19`) set attribute.
3. Giá trị trả về của proxy `@JImplements`: `JPypeProxy.invoke` (`JPypeProxy.java:97-150`) → `hostInvoke` (`native/common/jp_proxy.cpp:137-200`, `returnClass` dòng 179). `Method` mà `java.lang.reflect.Proxy` đưa vào là method của interface khai báo (vd `Supplier.get` trả `T`) → phải giải `T` theo interface con mà proxy implement (`interface IntSource extends Supplier<Integer>`).
4. Python callable → functional interface tại tham số `Function<Integer,Integer>`: `JPConversionFunctional` (`native/common/jp_functional.cpp:35-140`) tạo `JPProxyFunctional`; kiểu `R` chỉ biết ở *điểm gọi* (tham số khai báo), phải mang vào proxy instance rồi dùng ở `hostInvoke`.
5. Lồng nhau: `Map<String, List<Short>>`, `List<List<Integer>>`, `List<int[]>` — đệ quy trong converter Python (`protocol.py`) với kiểu con.
6. Biến kiểu ràng buộc qua kế thừa: method kế thừa `void saveAll(List<T>)` gọi trên `IntRepo extends Repo<Integer>` — phải giải theo class của receiver (Java reflection `getGenericSuperclass`/`getGenericInterfaces`, JDK không có sẵn hàm giải).
7. Wildcard `List<? super Integer>` (→ Integer), `List<? extends Short>` (→ Short), `Collection<Integer>`/`Iterable<Integer>` từ list, `Set<Byte>` từ Python set (`protocol.py:97-103`).
8. Varargs `List<Integer>...` (packing riêng, `jp_method.cpp:133,195`; issue #1598 nói chính phần offset/skip này đang rải rác).

**P2 – oracle:** ngữ nghĩa Java: chương trình Java tương đương (`Sink.sum(List.of(1,2,3))`, `Function<Integer,Integer> f = x -> x + 1`) chạy được, phần tử là `Integer`; test kiểm bằng code Java (vòng `for (int x : xs)`, `xs.get(0).getClass()`), compile lúc chạy bằng `javax.tools` với JDK trong image. Quy tắc "như thể truyền vào tham số kiểu E" tham chiếu hành vi chuyển đổi một-tham-số sẵn có của JPype. Offline, tất định.

**P3:** mỗi vòng thường đụng cả Java (ant ~10–20 s) + C++ (incremental ~20–60 s + reconfigure) + pytest có JVM (~3–5 s) ⇒ ~1–2 phút/vòng (chưa đo). Đổi chữ ký JNI native (`TypeFactoryNative`) mà lệch giữa Java và C++ thì chỉ lộ khi khởi JVM.

**P4 – bản đầu tiên agent viết và chỗ sai chỉ lộ khi chạy:**
- Dùng `method.getGenericReturnType()` trong `JPypeProxy.invoke` → nhận `TypeVariable R` của `Function`/`Supplier`, không phải `Integer` (proxy được tạo từ interface raw) → vẫn trả Long. Phải mang tham số kiểu từ điểm chuyển đổi.
- Giải biến kiểu chỉ theo class khai báo → method kế thừa trên `IntRepo` vẫn ra `T` → fallback Long.
- Chỉ sửa đường tham số method, quên field và constructor (constructor không qua nhánh "thêm self" ở `TypeManager.java:276-284`, lệch chỉ số tham số generic vs `paramPtrs` vì instance method có `self` ở vị trí 0 → lệch một vị trí, chỉ lộ khi chạy).
- Cache overload/chuyển đổi (vùng đang có PR #1653/#1655/#1723) dùng lại conversion của lần gọi trước có kiểu phần tử khác.
- Lồng nhau: chuyển list ngoài đúng nhưng list trong vẫn Long; dict key đúng, value sai.
- Wildcard `? super`/`? extends` lấy nhầm bound.
- Đổi chữ ký native/JNI lệch → `UnsatisfiedLinkError`/crash lúc start JVM.

**Tầng phải sửa:** `native/jpype_module/src/main/java/org/jpype/manager/{TypeManager,TypeFactory,TypeFactoryNative,ClassDescriptor}.java` (thu thập/giải kiểu generic), `native/jpype_module/src/main/java/org/jpype/proxy/JPypeProxy.java`; `native/common/{jp_typefactory,jp_method,jp_methoddispatch,jp_field,jp_proxy,jp_functional,jp_classhints}.cpp` + header (`jp_match.h`, `jp_method.h`, `jp_field.h`, `jp_proxy.h`); `native/python/pyjp_classhints.cpp`; `jpype/protocol.py`, `jpype/_jcustomizer.py` (chữ ký callback converter).

**G1:** không có mẫu generic-aware nào trong repo. **G2:** không có cài đặt tham chiếu (Py4J/pyjnius không làm việc này). **G9:** JDK chỉ cho `ParameterizedType`/`TypeVariable`; việc giải biến kiểu qua cây kế thừa phải tự viết.

**Kiểm trùng** (gh search issues/prs: "generic type", "generics", "type erasure", "List<Integer>", "Long cannot be cast", "ClassCastException Integer", "getGenericParameterTypes", "parameterized"; branch của repo và 4 fork mới nhất):
- Không có PR/issue nào về chuyển đổi theo kiểu generic khai báo.
- **Liền kề, cần cân nhắc:** PR #835 "Work on generic support" (đóng 2026-07-11) và PR #1437 "Test generic rebase" (đóng 2026-10-15): thêm `ArrayList.typed(String)` (kiểu generic do người dùng tự tạo lúc chạy). Maintainer (Thrameos) đóng #1437 với lý do: một kiểu generic tạo lúc chạy không đáng giá vì type erasure nên `.typed()` không ép được gì, và gợi ý dùng stub `.pyi`. Ý tưởng ở đây khác (không có kiểu mới cho người dùng, chỉ đọc chữ ký đã khai báo để chuyển đổi đúng), nhưng Scope Gate hoặc reviewer có thể coi là "maintainer đã từ chối hỗ trợ generic". Khi viết issue phải nói rõ khác biệt, không nhắc `.typed()`/`Cls[T]`.
- Issue #1098 (đóng): Python int → boxed `Integer` không tự chuyển; maintainer giải thích int không có kích thước xác định. Ý tưởng này khớp tinh thần (kích thước lấy từ kiểu khai báo).
- PR #1563 (open) "Require an implicit conversion for proxy return values" chạm cùng đường trả về proxy: không trùng nhưng có thể xung đột nếu được merge.

**G7:** gói được trong khoảng 8–10 mệnh đề: kiểu đích có tham số kiểu → phần tử/key/value/kết quả callable chuyển như tham số kiểu đó; giải biến kiểu theo class receiver và interface mà proxy implement; wildcard lấy bound; không xác định → hành vi cũ; áp dụng cho tham số, constructor, field, varargs, giá trị trả về proxy/lambda, lồng nhau.

**Rủi ro:** (a) nguy cơ "maintainer từ chối" ở trên; (b) phạm vi rộng nên Scope Gate có thể chê quá lớn, khi đó cắt bớt (bỏ varargs/wildcard); (c) agent có thể làm tắt bằng cách chỉ sửa converter Python và đoán kiểu, nhưng callback hiện không có thông tin generic nên vẫn phải sửa C++/Java; (d) xung đột với các PR overload cache đang mở nếu chúng được merge trước khi pin.
**Ước lượng:** khó; vòng thử ~1–2 phút, ≥6 ngữ cảnh ở 3 ngôn ngữ. Đoán 300–550K (chưa pilot). Đây là ý tưởng duy nhất trong repo gần khuôn int128.

---

## Ý tưởng 2 (xếp hạng 2, yếu): Java enum dùng như Python `enum`

**Title:** "Java enum classes should support Python's enum protocol (iteration, len, lookup by name, str → constant conversion, pickling by name)"

**Hành vi muốn:** `list(Color)`, `len(Color)`, `Color["RED"]` hay `Color.__members__`, `"RED"`/`Color.RED in Color`, `pickle` của hằng enum theo tên, truyền `str` vào tham số/field/mảng kiểu enum (như `valueOf`), hằng có thân riêng (`RED { ... }` → class `Color$1`) vẫn thuộc `Color`.
**Hiện tại:** repo không có hỗ trợ enum riêng (grep "enum" trong `jpype/` và `native/` chỉ thấy `jpype/_jclass.py:234` cho docstring). Chưa kiểm.

**P1:** (1) giao thức mức class (iter/len/subscript) phải nằm ở metatype C `PyJPClass` (`native/python/pyjp_class.cpp`); `Cls[...]` đã dùng để tạo mảng (`pyjp_class.cpp:1093-1130`) nên lookup theo tên đụng cú pháp mảng; (2) converter str→enum (`jpype/protocol.py` / `JConversion`); (3) `_jcustomizer` cho `java.lang.Enum`; (4) pickle (`jpype/pickle.py`, `__reduce__`); (5) mảng `Color[:]` gán từ list str (đi qua conversion, nên tự động); (6) hằng có thân (`getEnumConstants()` của `Color$1` trả null). Nhiều ngữ cảnh dùng chung đường conversion ⇒ thực ra ~4 điểm sửa.
**P2:** `Enum.valueOf`/`values()` của Java + ngữ nghĩa module `enum` của CPython. **P3:** phần lớn Python (vài giây); riêng slot metatype phải rebuild C++. **P4:** đụng cú pháp `Color[3]`/`Color[:]`; hằng có thân là class con ẩn danh; trùng tên với field/method Java `name`/`value` (issue #1123 đã gặp); thứ tự overload `foo(String)` vs `foo(Color)` khi truyền str.
**G1/G2/G9:** không có mẫu; không port. **Kiểm trùng:** ("enum") chỉ có bug cũ đã đóng #608, #970, #992, #1123; không có PR/feature tương tự.
**Rủi ro/ước lượng:** quyết định thiết kế nhiều (str→enum có thể làm overload mơ hồ); vòng thử chủ yếu vài giây. Đoán 120–200K. Không đủ P1/P3.

---

## Ý tưởng 3 (yếu): `java.math.BigInteger` ↔ Python `int` ở mọi nơi

**Title:** "Python ints beyond 64 bits should convert to java.math.BigInteger, and BigInteger should behave as a Python int"

Python int > 64 bit → tham số `BigInteger`/`Number`/`Object`, phần tử list/map, giá trị trả về proxy; `BigInteger` trả về hoạt động như `int` (số học, `hash`, so sánh với float, `__index__`, `format`).
**P1 yếu:** chuyển sang `Object` chỉ một chỗ (`JPConversionBoxLong`, `jp_classhints.cpp:821-866`) + một `JConversion`; chiều về có mẫu sẵn `_JBigDecimal` (`jpype/protocol.py:150-153`) → **G1 trượt**. Cài đặt đúng nhất là làm `BigInteger` thành lớp con của `int` (như boxed `Long`, `native/python/pyjp_number.cpp`) thì số học đúng hết, P4 mất. **P2:** CPython int (oracle mạnh nhưng agent tự fuzz trong vài giây). Kiểm trùng: "BigInteger" không có gì. Đoán 80–150K. Không khuyên.

---

## Ý tưởng 4 (yếu): Structural pattern matching (PEP 634) và Java record

**Title:** "Support `match` statements on Java objects: records as class patterns, Maps as mapping patterns"

`case Point(x, y)` với record (`__match_args__` từ record components), `case {"k": v}` trên `java.util.Map`, `case [a, *rest]` trên List/mảng.
**Đọc code:** List/Map/array đã `Sequence.register`/`Mapping.register` (`jpype/_jcollection.py:79-81,197-198`; mảng: issue #1252). Mapping pattern của CPython gọi `subject.get(key, default)` 2 tham số, mà Java `Map.get` chỉ 1 tham số → **có lẽ** ném TypeError (chưa kiểm). Đây là bug sửa một dòng ở `_JMap`. Record chỉ cần thêm customizer Python.
**P1/P3 trượt:** gần như toàn Python, 2–3 chỗ, vòng thử vài giây. Kiểm trùng: "pattern matching", "match statement", "__match_args__", "record", "PEP 634" không có gì. Đoán <120K. Không khuyên (dạng "module có API nêu tên"/"bugfix vòng vài giây").

---

## Ý tưởng 5 (yếu): `CompletableFuture`/`CompletionStage` ↔ asyncio

`await` một `CompletableFuture`, `async def` làm method proxy trả `CompletableFuture`, huỷ và ngoại lệ đi hai chiều.
Toàn Python (customizer + JConversion), callback trên thread Java → rủi ro flaky cao; oracle (asyncio + Java) không chặt. Kiểm trùng: không thấy. Không khuyên.

---

## Xếp hạng và khuyến nghị

1. **Ý tưởng 1 (generic-aware conversion):** đáng pilot nhất và là ý tưởng duy nhất gần đủ P1–P4. Có ≥6 ngữ cảnh ở Java + C++ + Python, không có hook chung. Oracle là ngữ nghĩa Java (code Java compile lúc test). Vòng thử ~1–2 phút. Bản đầu tiên hợp lý sai khi chạy ở proxy/lambda (`R` chưa giải), kế thừa và lồng nhau. Rủi ro chính: maintainer đã đóng hai PR generic (#835, #1437, kiểu `.typed()`). Ý tưởng này khác hướng, nhưng phải viết issue cẩn thận và để Scope Gate quyết.
2. Ý tưởng 2 (enum): cùng lắm làm phương án dự phòng; P1/P3 yếu.
3–5: không đạt khuôn (Python thuần, vòng vài giây, có mẫu hoặc sửa một chỗ).

**Đánh giá thẳng:** jpype là repo khó cho khuôn này, vì chuyển đổi đi qua hệ thống tập trung và maintainer đang quét bug rất nhanh (~95 PR open). Ngoài ý tưởng 1, repo **không hợp**. Nếu ý tưởng 1 bị Scope Gate hoặc maintainer-rejection chặn, bỏ repo.
