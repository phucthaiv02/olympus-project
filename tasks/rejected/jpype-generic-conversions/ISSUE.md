# Python containers and callables passed to parameterized Java types ignore the declared type arguments

(Issue viết local, không đăng lên GitHub.)

```java
public class Sink {
  public static int sum(List<Integer> xs) { int s = 0; for (int x : xs) s += x; return s; }
  public static int apply(Function<Integer,Integer> f) { Integer r = f.apply(1); return r; }
  public Map<String, List<Short>> table;
}
```
```python
Sink.sum([1, 2, 3])          # hiện tại (đọc code, chưa chạy): ClassCastException Long→Integer
Sink.apply(lambda x: x + 1)  # hiện tại: ClassCastException (proxy trả java.lang.Long)
s.table = {"a": [1, 2]}      # hiện tại: phần tử là Long, lỗi khi Java đọc
```
Nguyên nhân (đọc code): Python `int` → `Object` luôn box thành `Long` (`native/common/jp_classhints.cpp:849`); `_JSequenceConvert`/`_JMapConvert` chuyển phần tử theo đích `Object` (`jpype/protocol.py:91-111`); chữ ký chỉ mang kiểu đã xoá (`TypeManager.java:262-299, 584-588`; `JPypeProxy.java:105-116`); không có `getGeneric*` trong repo.

Khác với `.typed()`/`Cls[T]` (PR #835, #1437 đã đóng): ở đây không tạo kiểu generic mới cho người dùng; chỉ đọc chữ ký Java đã khai báo để chuyển đổi đúng kích thước số (tinh thần của #1098: kích thước lấy từ kiểu đích).
