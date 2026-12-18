# Python numbers, booleans and characters are not converted to the Java wrapper type that the method, field or interface declares

(Issue viết local, không đăng GitHub.)

## Tôi đang muốn làm gì

Tôi gọi một thư viện Java có API dùng kiểu bao (`Long`, `Double`, `Boolean`, `Character`, `Short`, `Byte`) ở tham số, field và interface callback. Từ Python tôi truyền thẳng số, `True`/`False` và chuỗi một ký tự, như cách tôi vẫn truyền cho `int`, `double`, `boolean`, `char`.

## Ví dụ

```java
public class Probe {
    public static String kind(Object o) { return o == null ? "null" : o.getClass().getName() + ":" + o; }
    public static String takeLong(Long v) { return kind(v); }
    public static String takeObject(Object v) { return kind(v); }
    public static Long longField;
    public static String longs(Long... v) { return java.util.Arrays.toString(v); }
    public static Character retCharacter() { return 'y'; }
    public interface LongSupplier2 { Long get(); }
    public static String callLong(LongSupplier2 s) { return kind(s.get()); }
}
```

Đo trong image của task (OpenJDK 17, pyjnius @ 052a4f98, script `probe/probe.py`, 2026-12-18):

| Gọi từ Python | Hiện tại | Mong đợi |
|---|---|---|
| `Probe.takeLong(5)` | `TypeError: Invalid instance of 'java/lang/Integer' passed for a 'java/lang/Long'` | `java.lang.Long:5` |
| `Probe.takeObject(True)` | `java.lang.Integer:1` (issue #602) | `java.lang.Boolean:true` |
| `Probe.takeObject(1.5)` | `java.lang.Float:1.5` | `java.lang.Double:1.5` |
| `Probe.takeObject(2**40)` | `OverflowError: value too large to convert to jint` | `java.lang.Long:1099511627776` |
| `Probe.longs(1, 2)` | `JavaException: Invalid variable (1, 2) used for L array` | `[1, 2]` |
| `Probe.longField = 7` | không lỗi, nhưng field `Long` giữ một `Integer` (Java đọc ra sẽ `ClassCastException`) | field giữ `Long` |
| `Probe.retCharacter()` | `TypeError: ord() expected string of length 1, but int found` | `'y'` |
| `Probe.callLong(obj)` với `get()` Python trả `5` | `ClassCastException: Integer cannot be cast to Long` | `java.lang.Long:5` |
| callback `char apply(char)` cài bằng `PythonJavaClass` | `TypeError` trong callback, Java nhận `NullPointerException` | ký tự trả về đúng |
| lambda Python cho `Double apply(Double)` | Java nhận `null` | `java.lang.Double:3.0` |

## Vì sao hành vi mong đợi suy ra được

- Tài liệu pyjnius (`docs/source/api.rst`, mục "Java signature format") ghi `J` = `java/lang/Long`, `D` = `java/lang/Double`, `C` = `java/lang/Character`…: pyjnius đã coi kiểu nguyên thủy và kiểu bao tương ứng là một; kiểu nguyên thủy (`long`, `double`, `char`) đã nhận số/chuỗi Python, nên kiểu bao cũng phải nhận.
- Chính pyjnius đã xử lý cùng một giá trị theo hai cách: callback trả `int` cho kiểu `Object` thì tạo `Long`, còn truyền `int` vào tham số `Object` thì tạo `Integer`; `float` lúc thành `Double` lúc thành `Float`.
- Commit 40d712a ("Match Python ints to Java Integer overloads", 2026-10-04) đã làm cho riêng `Integer` trong một chỗ chọn overload; các kiểu bao khác và các đường khác (field, mảng, varargs, callback) vẫn hỏng.
- Java tự kiểm kiểu: đưa `Integer` vào `Long[]` là `ArrayStoreException`, callback trả sai kiểu bao là `ClassCastException`, nên kết quả đúng/sai do JVM quyết định.
