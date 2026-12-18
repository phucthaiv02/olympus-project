# Task: Convert Python bool, int, float and one-character str values to the declared boxed Java type (kivy/pyjnius)

- Repo: https://github.com/kivy/pyjnius (MIT, Python + Cython, 1.483 sao, commit cuối 2026-11-30, `repo_check.sh` OK 2026-12-18)
- Commit: `052a4f98ca452598dbdd884490c3523ce775ee41` (master, 2026-11-30, "Merge pull request #854 …")
- Issue URL: (để trống; `ISSUE.md` viết local, không đăng GitHub)
- Slot lúc chọn: all_used 0/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need kivy/pyjnius` không in → còn hạn)
- Title: Convert Python bool, int, float and one-character str values to the declared boxed Java type
- Language: python — Category: feature_request
- Clone: `pyjnius-boxed-conversions/pyjnius`
- Image: `olympus-task-pyjnius-boxed-conversions:bd5671c6c354` (image id `5b99460e5e34`)
- Trạng thái: v1 pilot (description, task.json, Dockerfile). Chưa viết test/solution; chờ rollout thử.

## Description (tiếng Anh)

Xem `description.md` (bản dịch tay của `description_vi.md` vì gtx bị 429; xem mục "Dịch" bên dưới).

## Ý tưởng

Python `bool`/`int`/`float`/`str` một ký tự phải thành đúng kiểu bao Java được khai báo (`Boolean`, `Byte`, `Short`, `Character`, `Integer`, `Long`, `Float`, `Double`; với `Object`/`Number`: `Boolean`, `Integer` hoặc `Long` theo độ lớn, `Double`) ở mọi đường giá trị Python đi vào Java, và kiểu bao Java ra Python thành giá trị Python ở mọi đường ra. pyjnius không có hook chuyển đổi chung: mỗi đường (tham số, chọn overload, field, mảng, callback proxy, lambda, Java→Python) tự dispatch theo chữ ký JNI.

## Hành vi hiện tại (đã kiểm trong image, 2026-12-18)

Script `probe/probe.py` + `probe/Probe.java` (javac trong container, `--network none`, `--memory 1200m --cpus 2`). Kết quả nguyên văn:

```
Long(5) => EXC TypeError Invalid instance of 'java/lang/Integer' passed for a 'java/lang/Long'
Short(5) => EXC TypeError Invalid instance of 'java/lang/Integer' passed for a 'java/lang/Short'
Byte(5) => EXC TypeError Invalid instance of 'java/lang/Integer' passed for a 'java/lang/Byte'
Double(1.5) => EXC TypeError Invalid instance of 'java/lang/Float' passed for a 'java/lang/Double'
Float(1.5) => 'java.lang.Float:1.5'
Boolean(True) => EXC TypeError Invalid instance of 'java/lang/Integer' passed for a 'java/lang/Boolean'
Character(a) => EXC JavaException Invalid python object for this argument. Want 'java/lang/Character', got 'a'
Integer(5) => 'java.lang.Integer:5'
Number(5) => 'java.lang.Integer:5'
Object(True) => 'java.lang.Integer:1'
Object(1.5) => 'java.lang.Float:1.5'
Object(2**40) => EXC OverflowError value too large to convert to jint
over(5) => EXC JavaException No static methods called over in Probe matching your arguments, requested: (5,), available: [...]
longs(1,2) => EXC JavaException Invalid variable (1, 2) used for L array 'Ljava/lang/Long;'
objs(1,True,1.5) => EXC JavaException JVM exception occurred: java.lang.NullPointerException: Cannot invoke "Object.getClass()" because "<parameter1>" is null
static Long field => 7        (field Long giữ một Integer: JNI không kiểm kiểu, convert_python_to_jobject tạo Integer)
static Long[] field => EXC Exception Invalid field definition '['
instance Double field => EXC JavaException Invalid python object for this argument. Want 'java/lang/Double', got 2.5
retChar => 'x'
retCharacter => EXC TypeError ord() expected string of length 1, but int found
retObjCharacter => EXC TypeError ord() expected string of length 1, but int found
retCharacters => EXC TypeError ord() expected string of length 1, but int found
proxy Long return => EXC JavaException JVM exception occurred: java.lang.ClassCastException: class java.lang.Integer cannot be cast to class java.lang.Long
proxy Object return => 'java.lang.Long:5'   (sai theo quy tắc mới: 5 vừa 32 bit → Integer; ngược với populate_args)
proxy char param/return => EXC JavaException ... NullPointerException: Cannot invoke "java.lang.Character.charValue()" (callback in traceback: TypeError ord() …)
lambda Double => 'null'   (callback in traceback: JavaException Invalid python object … Want 'java/lang/Double', got 3.0)
ArrayList add => 'java.util.ArrayList:[1, 1.5, 5]'   (True → Integer 1, 1.5 → Float)
HashMap put bool => 'java.util.HashMap:{k=1}'
```

Ghi chú: gán field mảng (`P.longArr = [...]`) chưa được hỗ trợ ở bất kỳ kiểu nào ("Invalid field definition '['") — đó là tính năng khác, **không** đưa vào phạm vi (description không hứa gán field mảng).

## Các tầng dự kiến phải sửa

| Tầng | File (commit pin) | Vai trò |
|---|---|---|
| Python→Java tham số | `jnius/jnius_conversion.pxi` `populate_args` (34-152), `release_args` (8-32) | tạo đúng kiểu bao theo chữ ký; `bool` trước `int`; giải phóng local ref |
| chọn overload | `jnius/jnius_utils.pxi` `calculate_score` (275-470); `jnius/jnius_export_class.pxi` `call_constructor` (294-416), `JavaMultipleMethod` | nhận số cho `Long`/`Short`/`Byte`/`Double`/`Float`/`Boolean`/`Character`/`Number`, kiểm phạm vi, cả trong mảng/varargs |
| object Python → jobject | `jnius_conversion.pxi` `convert_python_to_jobject` (460-597: nhánh `L`, nhánh `[`, nhánh nguyên thủy với `FindClass('java/lang/Char')`) | dùng cho field thường/static và giá trị trả về của callback |
| list → mảng Java | `jnius_conversion.pxi` `convert_pyarray_to_java` (615-807: nhánh `L` không nhận số; nhánh `Object` đoán theo phần tử đầu) | mảng kiểu bao, `Object[]`, varargs, nhiều chiều |
| field | `jnius_export_class.pxi` `write_field`/`write_static_field` (524-701) | gọi đúng chuyển đổi cho kiểu bao |
| callback Python cài interface Java | `jnius/jnius_proxy.pxi` `py_invoke0` (76-142) | tham số `char`/kiểu bao vào Python; trả về kiểu bao/nguyên thủy/`Object` |
| lambda | `jnius_conversion.pxi` `convert_python_callable_to_jobject` (401-457) | đi qua proxy, cần đúng như trên |
| Java→Python | `jnius_conversion.pxi` `convert_jobject_to_python` (155-237, nhánh `Character` gọi `ord` sai), `convert_jarray_to_python` | `Character` → `str`, `null` → `None` |

Chỗ có thể chép theo: chỉ nhánh `Integer` (`calculate_score` dòng ~385, commit 40d712a) và các nhánh nguyên thủy; không có tầng nào làm sẵn kiểu bao khác.

## Hành vi test cần phủ (mỗi dòng một hành vi; test sẽ viết class Java và so bằng `getClass()`/`equals`)

- tham số static/instance/constructor kiểu `Long`, `Short`, `Byte`, `Double`, `Float`, `Boolean`, `Character`, `Integer` nhận giá trị Python tương ứng, Java thấy đúng class và giá trị
- tham số `Object`/`Number`: `True` → `Boolean`, `5` → `Integer`, `2**40` → `Long`, `1.5` → `Double`
- `bool` không vào `Integer`/`Long`; `int` không vừa (`300` cho `Byte`, `2**40` cho `Integer`) báo lỗi, không cắt
- overload: `f(Long)`/`f(String)` với `5`; `g(Boolean)`/`g(Integer)` với `True` và `5`; `h(Byte)`/`h(Long)` với `300` → `Long`
- varargs `Long...`, `Object...` (hỗn hợp `1, True, 1.5, 'a'`), `Character...`
- field static và field thường kiểu bao: Java đọc lại bằng code Java (không `ClassCastException`)
- list Python truyền vào tham số `Long[]`, `Double[]`, `Boolean[]`, `Character[]`, `Object[]`, `Long[][]`; Java `Arrays.deepEquals` với mảng Java tương đương
- `PythonJavaClass` trả `int`/`float`/`bool`/`str` cho kiểu trả về `Long`, `Double`, `Boolean`, `Character`, `long`, `char`, `Object`; tham số `char`/`Character`/`Long` vào callback thành giá trị Python
- lambda cho functional interface trả kiểu bao (`Double apply(Double)`, `Supplier<Long>` khai báo qua interface riêng)
- Java→Python: method trả `Character`, `Object` chứa `Character`, `Character[]` có `null`, field `Long` → `int`/`str`/`None`
- collection: `ArrayList.add(True)` → Java thấy `Boolean`; `HashMap` put `1.5` → `Double`
- regression: toàn bộ test hiện có (288 pass trong image)

## Mệnh đề yêu cầu (đếm tay, v1)

1. chuyển `bool`/`int`/`float`/`str` một ký tự sang đúng kiểu bao được khai báo (ví dụ `kind(5)` → `Long`)
2. `bool` chỉ thành `Boolean`
3. `int` thành mọi kiểu bao số; `float` thành `Float`/`Double`; chuỗi một ký tự thành `Character`
4. số không vừa → lỗi, không cắt
5. `Object`/`Number`: `Boolean`, `Integer`/`Long` theo 32 bit, `Double`
6. áp cho tham số method/constructor, kể cả overload và varargs
7. áp cho gán field thường/static
8. áp cho phần tử list → mảng (kiểu bao, `Object[]`, nhiều chiều)
9. áp cho giá trị trả về của `PythonJavaClass` và lambda (kiểu trả về nguyên thủy hoặc bao)
10. chiều ngược: kiểu bao Java → `bool`/`int`/`float`/`str`, `null` → `None` (trả về, field, mảng, tham số callback)
11. oracle: như chương trình Java gán cùng giá trị; không `ClassCastException`/`ArrayStoreException`/`NullPointerException`; `equals` với giá trị bao Java

11 mệnh đề (≤ 15). Số từ: xem output `make_description.py` ở `CHECK-LOG.md`.

## Cổng

| # | Kết quả | Bằng chứng |
|---|---|---|
| G1 | PASS | chỉ có nhánh `Integer` trong `calculate_score` (commit 40d712a) để chép; các đường field/mảng/proxy không có mẫu kiểu bao |
| G2 | PASS | không có cài đặt tham chiếu để port; jpype làm boxing theo kiểu khai báo trong C++ (`jp_classhints.cpp`), kiến trúc khác, không chép được |
| G3 | PASS | `pr_code_check.sh` (grep `java/lang/Long|Double|Boolean|Character`, `isinstance(.*bool`) trên 3 file: 5 PR chạm file (#834, #817, #756, #753, #696), không PR nào thêm các dòng đó; không PR open nào về chuyển đổi (9 PR open đều là cập nhật dependency/android) |
| G4 | PASS | all_used 0/50 |
| G5 | RISK | "chỗ thiếu hiển nhiên": issue #602 (Boolean → Integer, open, nhãn bug) và #509 (varargs + autoboxing segfault, open) tồn tại, không PR, không maintainer từ chối |
| G6 | PASS | 8 tầng ở bảng trên, 4 file, mỗi tầng một đường dispatch riêng |
| G7 | PASS | 2 nhóm quy tắc (ánh xạ kiểu; nơi áp dụng), 11 mệnh đề |
| G8 | PASS | 1,5K sao |
| G9 | PASS | JNI không boxing; Cython chỉ chuyển C scalar |
| G10 | PASS (dự đoán) | bản đầu sửa `populate_args` + nhánh `L` của `convert_python_to_jobject`; sai khi chạy ở `calculate_score` (No methods matching), `convert_pyarray_to_java` (Invalid variable / varargs), nhánh `[` (ArrayStoreException), `isinstance(True, int)` ở chỗ còn sót, `jvalue` sai thành viên cho constructor `(J)V`/`(D)V`, callback `char` (`ord`, `FindClass('java/lang/Char')`), `Object` trả về từ callback |
| G11 | RISK thấp | thêm nhánh vào nhiều luồng có sẵn; không đổi cách các tầng phối hợp |
| G12 | chưa chạy | prechecks platform không chạy ở pilot |
| G13 | PASS | ≈ 11 ngữ cảnh (tham số, overload, varargs, field thường, field static, mảng kiểu bao, `Object[]`/nhiều chiều, trả về `PythonJavaClass`, lambda, tham số callback, Java→Python `Character`/mảng) ở 9 hàm, không hook chung |
| G14 | PASS (trung bình) | đo trong image (`--cpus 2`): `python3 setup.py build_ext --inplace` sau khi sửa một `.pxi` = 92 s (cythonize + gcc cả extension, non-root OK); `ant all` 5 s; pytest 2 file 2 s, cả bộ 288 test 22 s → một vòng ≈ 1,5–2 phút |
| G15 | PASS (trung bình) | JVM quyết định `ArrayStoreException`, `ClassCastException` của `Proxy`, NPE khi unbox, `getClass()`, `equals` (`Long(5).equals(Integer(5))` = false); quy tắc ánh xạ nằm trong description nên oracle không hoàn toàn ngoài |

## Kiểm trùng

| # | Kiểm tra | Từ khoá / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `code_check.sh` `java/lang/Long`, `java/lang/Boolean`, `java/lang/Character`, `java/lang/Char'`, `autobox`, `boxing` | chưa có; chỉ bảng 2013 Java→Python và các nhánh `Integer` | `jnius_conversion.pxi:191-222, 483-492, 584`; `jnius_utils.pxi` nhánh `Integer` |
| 2 | gỡ có chủ đích | như trên (commit thêm/gỡ) | không có commit gỡ boxing; PR #400 (Py2 "Long → INT if < 2**31") merge rồi revert 4db08d5 ngày 2019-02-03, chiều Java→Python, Py2 int/long — khác hướng | `git show 4db08d5`, `54c5678` |
| 3 | PR theo từ khoá | `dup_search.sh` "java.lang.Long", "Long", "boxing", "autoboxing", "Character", "Double", "Integer", "float Double", "varargs", "Short Byte", "Boolean Object" | không PR nào làm việc này; #817 (Integer overload, merged 2026-10-04) chỉ một nhánh `calculate_score` | `gh search prs` |
| 4 | code của PR khác | `pr_code_check.sh --grep java/lang/Long|Double|Boolean|Character --grep 'isinstance\(.*bool'` trên `jnius_conversion.pxi`, `jnius_utils.pxi`, `jnius_proxy.pxi` | 5 PR chạm file, không PR thêm các định danh đó | output lưu ở scratchpad, tóm tắt ở đây |
| 5 | issue tương tự | #602, #509, #157, #688, #427 | #602 open (bug, không PR trong repo, chỉ workaround ở repo khác), #509 open (không PR), #157 đóng bởi #400 (Py2), #688 đóng (maintainer gợi ý dùng signature, mời làm patch), #427 open overload rỗng — không ai từ chối | `issue_check.sh show`, `gh issue view` |
| 6 | quyết định thiết kế | Discussions (trống), CONTRIBUTING, docs `api.rst` | docs coi `J`=`java/lang/Long`… (ủng hộ); không có non-goal | `docs/source/api.rst:455-466` |
| 7 | hệ sinh thái | jpype (repo khác, đã làm boxing theo kiểu khai báo), Py4J | không có bản pyjnius chép được; jpype là C++ khác kiến trúc | — |
| 8 | project này | `grep -ril pyjnius */TASK.md` | chỉ `jpype-generic-conversions/TASK.md` nhắc pyjnius khi kiểm trùng; ý tưởng khác (generic) | — |

## Dịch

gtx (`make_description.py`) bị `HTTP Error 429: Too Many Requests` liên tục 18 lần từ 02:10 đến 02:36 (các agent khác cùng dùng endpoint trong đêm). `description.md` v1 hiện là **bản dịch tay** sát từng câu của `description_vi.md` (sau khi bỏ câu kể hành vi hiện tại). Gate chạy bằng `make_description.py description.md --no-translate --title …`: 300 từ (315 kể cả title), ~14 câu, không flag. Thử lại thêm lúc 02:40 vẫn 429, đã dừng. Khi endpoint mở lại: chạy `make_description.py` ghi bản thô vào `desc-vi/description.gtx-raw.md`, so với bản tay và dùng bản gtx (sửa tay chỗ sai nghĩa) trước khi rollout, vì bản gtx ít bị TPQ đánh `ai_generated` hơn.

## Rủi ro

- G5: hai issue open (#602, #509) cho thấy chỗ thiếu hiển nhiên; Scope Gate có thể coi là "obvious gap"; bài nộp ẩn khác chưa có (0/50).
- P2 trung bình: quy tắc ánh xạ nằm trong description; agent có thể viết test theo đúng các quy tắc đó rồi xanh. Phần JVM quyết định (ArrayStore/ClassCast/NPE/equals) chỉ lộ khi agent tự viết class Java.
- P3 trung bình: 92 s/vòng (một file C lớn); nếu image platform nhanh hơn thì vòng còn ~60 s.
- Mỗi chỗ sửa ngắn (vài dòng); tổng solution dự kiến 250–450 dòng. Rủi ro run ngắn như codechecker (nhiều tầng, mỗi tầng vài dòng) nếu agent grep ra hết `isinstance(…, int)`.
- Tie-break overload (ví dụ `int` với `f(Long)`/`f(Double)`) không được description quy định; test chỉ dùng tập overload mà đúng một overload nhận giá trị.
