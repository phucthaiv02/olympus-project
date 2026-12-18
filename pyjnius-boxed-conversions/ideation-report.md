# Ideation — kivy/pyjnius (Mode A, pilot 2026-12-18)

- Repo: https://github.com/kivy/pyjnius (MIT, 1.483 sao, commit cuối 2026-11-30, `repo_check.sh` OK 2026-12-18)
- Commit pin: `052a4f98ca452598dbdd884490c3523ce775ee41` (master, 2026-11-30, "Merge pull request #854 …")
- Slot: all_used 0/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need` không in repo → còn hạn)
- Clone: `pyjnius-boxed-conversions/pyjnius` (clone đầy đủ, `core.autocrlf=false`)

## Kiến trúc liên quan (đọc code)

Lõi là một extension Cython duy nhất: `jnius/jnius.pyx` include mọi `jnius/*.pxi` (≈ 3.600 dòng), cộng `jnius/reflect.py` (autoclass, protocol_map), `jnius/src/org/jnius/NativeInvocationHandler.java` (proxy cho `PythonJavaClass`). Khác jpype (mọi chuyển đổi Python→Java đi qua một chỗ `findJavaConversion`), pyjnius **chia chuyển đổi theo từng đường gọi**, mỗi đường tự dispatch theo ký tự kiểu JNI:

| Đường | Chỗ code (file:dòng ở commit pin) |
|---|---|
| tham số method/constructor | `populate_args` `jnius_conversion.pxi:34-152`; giải phóng `release_args` `:8-32` |
| chọn overload | `calculate_score` `jnius_utils.pxi:275-470`; `JavaMultipleMethod`, `call_constructor` `jnius_export_class.pxi:294-416` |
| field thường/static (ghi) | `write_field`, `write_static_field` `jnius_export_class.pxi:524-701` → `convert_python_to_jobject` |
| object Python → jobject | `convert_python_to_jobject` `jnius_conversion.pxi:460-597` (nhánh `L` và nhánh `[` có bảng `conversions` riêng) |
| list Python → mảng Java | `convert_pyarray_to_java` `jnius_conversion.pxi:615-807` (nhánh `L` không nhận số; nhánh `Object` đoán theo phần tử đầu) |
| Java → Python | `convert_jobject_to_python` `:155-237`, `convert_jarray_to_python` `:258-372`, `call_method`/`call_staticmethod`, `read_field`… |
| callback Python cài interface Java | `py_invoke0` `jnius_proxy.pxi:76-142` (bảng `convert_signature` riêng, đoán kiểu trả về `Object` riêng), `PythonJavaClass.invoke` nuốt exception |
| lambda → functional interface | `convert_python_callable_to_jobject` `jnius_conversion.pxi:401-457` (đi lại qua proxy) |
| collection Python-style | `protocol_map` `reflect.py:391-412` (`m[k] = v` → `put(Object,Object)`) |

Mỗi vòng thử: sửa `.pyx/.pxi` → `python3 setup.py build_ext --inplace` (cythonize cả `jnius.pyx` rồi gcc) → nếu thêm class Java thử thì `ant all`/`javac` → chạy pytest (khởi JVM). Thời gian đo trong image: xem `TASK.md` (G14).

## Ứng viên

### 1. (chọn) Python `bool`/`int`/`float`/`str` một ký tự → đúng kiểu bao Java được khai báo, ở mọi đường chuyển đổi

Chỗ thiếu: "hai tính năng xử lý cùng một input theo hai cách khác nhau" + bug sâu chứng minh bằng input ngắn. Đọc code (chưa kiểm, kiểm trong image ở `TASK.md`):
- `populate_args`: mọi `int` → `Integer`, mọi `float` → `Float`, rồi `check_assignable_from_str` → tham số `Long`/`Short`/`Byte`/`Double`/`Number` bị từ chối; `True` (là `int`) → `Integer(1)` (issue #602).
- `calculate_score`: chỉ `Integer` (commit 40d712a, 2026-10-04) và `Object` nhận số; `Long`, `Double`, `Boolean`, `Character` → -1 ("No methods matching").
- `convert_python_to_jobject`: `int` cho `Ljava/lang/Long;` tạo `Integer` (bảng ở `:483-492`); `float` cho `Double` → "Invalid python object"; nhánh `C` gọi `FindClass('java/lang/Char')` (class không tồn tại).
- `convert_pyarray_to_java` nhánh `L`: phần tử `int`/`float`/`bool` → "Invalid variable" (`Long[]`, `Integer[]`, varargs `Integer...`; issue #509 `Arrays.asList(1, 2, 5)` segfault).
- `convert_python_to_jobject` nhánh `[` (field `Long[]`): bảng `conversions` → `Integer` vào mảng `Long[]` → `ArrayStoreException` (lộ khi chạy).
- `py_invoke0`: kiểu trả về `Object` → `int` thành `Long`, `float` thành `Double` (ngược với `populate_args`); kiểu trả về `Long`/`Double` khai báo → qua `convert_python_to_jobject` → sai kiểu / null; tham số `char` của callback → `Character` → `convert_jobject_to_python` gọi `ord()` trên số → `TypeError`.
- `convert_jobject_to_python` nhánh `Character`: `ord(CallCharMethod(...))` → `TypeError` (giá trị `Character` trả về Python hỏng).

P1 (≥ 6 ngữ cảnh, mỗi cái một đường code, không hook chung): tham số method/constructor; chọn overload; varargs; field thường; field static; list → mảng kiểu bao; list → `Object[]`/mảng nhiều chiều; giá trị trả về của `PythonJavaClass` (nguyên thủy/kiểu bao/`Object`); lambda; tham số `char`/`Character` của callback; `Character`/kiểu bao Java → Python (trả về, field, mảng). ≈ 11 ngữ cảnh, 9 hàm khác nhau ở 4 file. Có thể gom thành một helper, nhưng phải tự tìm hết chỗ gọi; `calculate_score`, `py_invoke0`, nhánh `[` không nhắc tên `Integer`.
P2: JVM — `ArrayStoreException`, `ClassCastException` của `Proxy` khi kiểu trả về sai, `NullPointerException` khi unbox, `getClass()`, `equals`/`hashCode` (`Long.valueOf(5).equals(Integer.valueOf(5))` là false) quyết định đúng/sai; test viết class Java so. Quy tắc ánh xạ (kiểu nào → kiểu nào) nằm trong description → P2 mức trung bình.
P3: rebuild Cython toàn bộ extension mỗi vòng (đo trong image, `TASK.md`), cộng `ant`/`javac` khi agent viết class Java để thử.
P4: bản đầu hợp lý: sửa `populate_args` + nhánh `L` của `convert_python_to_jobject` cho 8 kiểu bao. Sai khi chạy ở: (a) `calculate_score` vẫn -1 → "No methods matching" cho overload `Long`; (b) varargs/mảng `Long[]` ở `convert_pyarray_to_java` vẫn "Invalid variable"; (c) field `Long[]` qua nhánh `[` → `ArrayStoreException`; (d) `bool` lọt nhánh `int` vì `isinstance(True, int)` ở các chỗ còn lại (thứ tự kiểm); (e) `jvalue` sai thành viên (`j_ret.i` cho constructor `(J)V`) → giá trị rác chỉ thấy khi chạy; (f) callback `char`/`Character` và `FindClass('java/lang/Char')`; (g) `Object` trả về từ callback vẫn `Long`/`Double` khác với tham số. Mỗi chỗ chỉ lộ khi chạy JVM.
G1: không có mẫu: chỉ `Integer` được xử lý (một nhánh trong `calculate_score`); không có tầng bên cạnh làm sẵn. PASS.
G2/G9: không có cài đặt chuẩn để port; JNI không làm boxing. jpype làm boxing theo kiểu khai báo nhưng kiến trúc C++ khác hẳn, không chép được. PASS (LOW: ý tưởng phổ biến).
G5: RISK — "chỗ thiếu hiển nhiên" (có issue #602, #509 mở, không PR).
Kiểm trùng: xem `TASK.md` (không có PR; #602/#509 mở, không có PR, không có maintainer từ chối; #157 đóng bởi PR #400 (Py2 int/long, revert ngày sau) — khác hướng).

### 2. (loại) Exception đi xuyên biên Python ↔ Java trong callback

Hiện tại `PythonJavaClass.invoke` và `invoke0` bắt mọi exception, in traceback và trả `null` (`jnius_proxy.pxi:46-52, 145-150`); `check_exception` (`jnius_utils.pxi:41-79`) xoá throwable Java và chỉ giữ chuỗi. Ý tưởng: exception Python trong callback thành exception Java bắt được, throwable Java gốc được ném lại nguyên vẹn, quay về Python thì ra đúng exception Python gốc; JVM tự bọc checked exception không khai báo thành `UndeclaredThrowableException`.
P2 mạnh (JVM: try/catch/finally, cause chain), P4 khá (thêm class Java phải sửa `setup.py` danh sách javac). Nhưng **P1/G13 DROP**: chỉ hai hook chung (`check_exception` cho chiều Java→Python, `invoke0`/`py_invoke0` cho chiều Python→Java); sửa hai chỗ là phủ hết ngữ cảnh.

### 3. (loại) Đối tượng `PythonJavaClass` khứ hồi nguyên vẹn + `equals`/`hashCode`/`toString`

Truyền một `PythonJavaClass` vào Java rồi lấy lại (trả về, field, phần tử mảng, tham số callback) nên ra đúng object Python; Java gọi `hashCode`/`equals`/`toString` trên proxy (HashMap, HashSet) hiện đi vào `invoke` → `NotImplementedError` bị nuốt → `null` → NPE. **G13 DROP**: chiều ra Python gom ở `convert_jobject_to_python` (một hook, `__instancecheck__` đã có sẵn đoạn lấy con trỏ Python từ proxy `jnius_export_class.pxi:92-110` để chép), chiều Object-method gom ở `py_invoke0`.

### 4. (loại) Chọn overload theo JLS 15.12

`calculate_score` dùng điểm heuristic. P2 mạnh (javac), nhưng một điểm quyết định duy nhất (`calculate_score`) và có thuật toán chuẩn (JLS) → G13 DROP, G2 RISK; Python `int` không có kiểu tĩnh Java nên oracle javac không áp trực tiếp (ví dụ `f(Long)` với hằng `5` là lỗi compile trong Java).

## Kết luận

Chỉ ứng viên 1 qua G13 (≥ 6 đường code riêng) và G15 (JVM quyết định ArrayStore/ClassCast/NPE/equals; mức trung bình vì quy tắc ánh xạ nằm trong description). G14 phụ thuộc thời gian rebuild Cython đo trong image (`TASK.md`).
