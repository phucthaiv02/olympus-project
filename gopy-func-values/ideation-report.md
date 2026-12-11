# gopy: ý tưởng task (scout 2026-12-11)

- Repo: `go-python/gopy`, BSD-3-Clause, 2342 sao, 138 fork, slot 2/50.
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/gopy`, HEAD `e466e0df15e000958f9b3876c20ea9b089f115bf` (release 0.6.1, 2026-12-01). Repo còn hoạt động: 0.5.x–0.6.1 phát hành từ 08/2026 đến 12/2026.
- Kiến trúc hiện tại (khác nhiều so với gopy cũ): `bind/` sinh 3 thứ cho mỗi package: (1) `<pkg>.go` là shim cgo `//export`, build bằng `go build -buildmode=c-shared`; (2) `build.py`, gồm các dòng `mod.add_function(...)`; (3) `<pkg>.py`, lớp Python bọc handle. Có **5 backend** chọn qua `GOPY_BACKEND` (`bind/backend.go:20-35`):
  - `pybindgen` (mặc định) và `capi`: shim gọi thẳng CPython C API (`cpythonShim`, `bind/shim.go`).
  - `cffi`, `pybind11`, `nanobind`: shim "plain-C" (`bind/plainc.go`), có `cffi_build.py`, `pybind11_build.py`, `nanobind_build.py` riêng.
  - Callback có 3 cài đặt khác nhau: C-API trong `bind/symbols.go:554-700, 993-1110`; cffi trong `bind/cffi_callback.go` và `cffi_build.py:172`; C++ registry trong `bind/pybind11_callback.go`, `pybind11_build.py:169` và `nanobind_build.py:180`.
- Test: `main_test.go` build `gopy` (TestMain), rồi với mỗi `_examples/<x>` chạy `gopy build`, chạy `test.py` và so stdout với chuỗi `want`. Backend lấy từ biến môi trường `GOPY_BACKEND`: CI chạy lại cả bộ test cho từng backend (`.github/workflows/ci.yml:166-192`). Test mới viết theo đúng kiểu này: thêm `_examples/<mới>/{x.go,test.py}` và một `TestBindX` kèm `want`.
- Không chạy được `go test` hay `gopy` trên host này, nên mọi "hành vi hiện tại" dưới đây đều suy ra từ đọc code: **chưa kiểm** bằng chạy thật.

---

## Ý tưởng 1 (xếp hạng 1): Giá trị func của Go trở thành đối tượng gọi được ở Python, đi qua mọi ngữ cảnh

**Title kiểu issue:** "Support Go func values as first-class Python callables (results, fields, vars, slices, maps, callback args) and pass them back to Go unchanged"

**Hành vi người dùng muốn.** Hiện tại func chỉ đi được một chiều: Python truyền callable vào tham số func của Go, và Go chỉ được gọi nó trước khi trả về. Theo chiều ngược lại thì không có gì:
- hàm/method trả về func bị bỏ qua: `isPyCompatFunc`, `bind/symbols.go:175-177` ("return type is signature");
- field kiểu func bị bỏ: `isPyCompatField`, `symbols.go:131-133`;
- slice/array/map có phần tử func bị từ chối: `symbols.go:866, 895, 931`;
- symbol của signature có `go2py: "?"` (`symbols.go:1104`), tức là không có đường Go→Python.

Issue #184 (maintainer rcoreilly) và #233 (cũng maintainer, "should be possible") đều còn mở. `_examples/funcs/funcs.go` đã khai sẵn `F1 func()`, `F2 Func`, `S1{F1 Func; F2 []Func; F3 [4]Func}`, `S2{...}`, `F5 []func()`, `F7 [2]func()`..., và `_examples/funcs/test.py:65` có khối `# TODO: not currently supported`.

Muốn có:
1. Mọi chỗ một giá trị func đi từ Go sang Python, Python nhận một đối tượng gọi được: kết quả hàm/method (kể cả `(func, error)`), field struct, biến package, phần tử slice/array, giá trị map, và tham số mà Go truyền vào một callback Python.
2. Gọi đối tượng đó thì tham số và kết quả được chuyển đổi như một hàm gopy thường: error thì raise, struct pointer thì thành lớp bọc, string và số giữ nguyên.
3. Đưa đối tượng đó ngược về Go (tham số func, setter field/var, set phần tử slice/map) thì Go nhận **đúng giá trị func gốc**, không phải callback Python bọc lại. Hệ quả: giữ lại gọi sau khi call trả về vẫn chạy (khác callback Python), và gọi được từ goroutine.
4. Func `nil` thành `None`, và `None` thành `nil`. Gán func không tên cho field có kiểu func có tên (`Func`) theo luật gán của Go.
5. Closure giữ trạng thái giữa các lần gọi, và còn sống chừng nào Python còn giữ tham chiếu.
6. Kiểu func có tên mà có method (`type HandlerFunc func(int) int; func (f HandlerFunc) Twice(x int) int`) thì đối tượng Python vừa gọi được, vừa có method.
7. Chạy được trên cả 5 backend, hoặc tập backend mà task chọn.

**Ví dụ nhỏ.**
```go
func Counter() func() int { n := 0; return func() int { n++; return n } }
type S struct{ F func(string) (string, error) }
var Hook func(int) int
func Keep(f func(int) int) { kept = f }; func CallKept(i int) int { return kept(i) }
func Each(n int, cb func(step func() int))   // Go truyền func vào callback Python
```
```python
c = m.Counter(); c(); print(c())         # 2
m.Hook = m.Double(); m.Keep(m.Hook); print(m.CallKept(21))   # 42, Go gọi func gốc sau khi Keep trả về
s = m.S(); print(s.F)                      # None
```
Hành vi hiện tại: chưa kiểm. Theo code thì `Counter` bị in "ignoring python incompatible function", còn field `F` không có property.

**P1: ngữ cảnh và nơi xử lý (không có hook chung).**

| # | Ngữ cảnh | File / hệ con |
|---|---|---|
| 1 | kết quả hàm/method, `(f, error)` | `bind/symbols.go:146-203` (isPyCompatFunc), `bind/gen_func.go:120-190, 470-530` (genFuncSig/Body, bọc kết quả ở `.py`) |
| 2 | field struct get/set | `bind/gen_struct.go:180-283`, `symbols.go:126` |
| 3 | biến package get/set | `bind/gen_varconst.go:50-105` |
| 4 | phần tử slice/array (get/set/append, iter) | `bind/gen_slice.go:320-390`, `symbols.go:860-935` |
| 5 | giá trị map | `bind/gen_map.go:290-350` |
| 6 | symbol, handle converter của kiểu func (có tên và không tên) | `symbols.go:993-1110` (addSignatureType: `go2py "?"`), `bind/gen_type.go:61-160` |
| 7 | lớp Python bọc func (`__call__`, method của kiểu func có tên), trampoline `<id>_Call` export | `bind/gen.go` (preamble `go.GoClass`), mới |
| 8 | unwrap khi truyền ngược vào tham số func: C-API | `symbols.go:993-1110` (py2go closure `PyCallable_Check`) |
| 9 | unwrap ở cffi | `bind/cffi_build.py:120-215` (wrapper, callback_setup), `cffi_callback.go` |
| 10 | unwrap ở pybind11/nanobind | `pybind11_build.py:84-260`, `nanobind_build.py`, `pybind11_callback.go` |
| 11 | Go truyền func vào callback Python | `bind/callback.go:131-180` (newCallbackParam chỉ nhận handle ptr/iface), `symbols.go:554-636` (buildTuple), cộng phía Python của từng backend |
| 12 | func nhận func và trả func (curried, compose), nhiều tham số func trong một hàm | `symbols.go:193-198` (chỉ cho một tham số func, issue #332) |

Không có hàm nào mà sửa một chỗ là xong. Ba cài đặt callback và năm file build.py/py wrapper mỗi cái cần đổi riêng.

**P2: oracle.** Ngữ nghĩa Go: viết chương trình Go tương đương (`go run`) thay phần Python bằng closure Go, output phải trùng. Thêm ràng buộc nhất quán giữa các backend: cùng `test.py` phải ra cùng output trên mọi backend. Python thì dùng CPython trong image. Cài đặt:
- base `olympus-base-go` (Go 1.26), cộng `apt install python3-dev python3-pip g++`;
- `pip install pybindgen cffi pybind11 nanobind` lúc build image;
- `go install golang.org/x/tools/cmd/goimports` (gopy gọi goimports khi build, `bind/gen.go:448`);
- `go mod download` cho gopy và cho module `dummy` mà test tạo (`main_test.go:writeGoMod`, replace về repo).

Chạy offline được, vì mọi thứ đã tải sẵn trong image.

**P3: thời gian một vòng.** Gồm build lại `gopy` (TestMain, khoảng 10–20 s), rồi với mỗi example: sinh code, `goimports`, `go build -buildmode=c-shared` (khoảng 20–60 s, có cgo), build extension (pybindgen/capi biên dịch C khoảng 5–15 s; pybind11/nanobind biên dịch C++ khoảng 20–40 s; cffi thì không), rồi chạy python. Ước lượng 1–2 phút cho một example trên một backend, 5–8 phút nếu chạy đủ 5 backend. Đạt P3.

**P4: bản cài đặt đầu tiên agent sẽ viết, và những chỗ sai chỉ lộ khi chạy.**

Bản đầu tiên hợp lý: cho signature có handle (`handleFromPtr_<id>`), sinh lớp Python có `__call__` gọi `<id>_Call(handle, args...)`, và bỏ các chặn ở `symbols.go`. Những chỗ nó sai:
1. **Truyền ngược không unwrap.** Đối tượng bọc có `__call__` nên `PyCallable_Check` vẫn qua, và mọi thứ "chạy" qua một vòng Python. Nhưng `Keep(goFunc); CallKept()` thì sai: plain-C từ chối và trả zero value (`cffi_callback.go:15-25`, scope đóng), pybindgen/capi thì gọi callable đã hết hạn. Chỉ lộ khi chạy, và mỗi backend sai một kiểu.
2. **Kiểu func có tên và không tên.** Handle lưu `func()`, nhưng converter của `funcs.Func` lại làm `p.(funcs.Func)`, nên type assertion panic khi chạy (`gen_type.go:77` dùng `p.(%s)`). Ví dụ `s1.F1 = funcs.F1` với F1 kiểu `func()`, field kiểu `Func`: Go cho gán, nhưng gopy crash.
3. **nil.** `gopyh.Register` trả -1 cho func nil (`gopyh/handle.go`, IfaceIsNil có Func). Bọc handle -1 rồi gọi thì `VarFromHandle` trả nil, assertion trên nil làm process crash, không phải `None`. Không có `recover()` nào trong code sinh ra (grep `recover()` = 0).
4. **GIL.** Trampoline `<id>_Call` viết tay mà quên `saveThread` (`gen_func.go:382`, cpythonShim) thì: Go func bên trong chạy goroutine gọi callback Python, cần GIL, và deadlock. Chỉ xảy ra trên pybindgen/capi, vì plain-C tự nhả GIL.
5. **Callback nhận func.** `newCallbackParam` (`callback.go:131-160`) chỉ nhận handle ptr/iface, nên hàm có callback kiểu `func(step func() int)` bị **bỏ qua lặng lẽ** ("ignoring function not supported by GOPY_BACKEND"). Test gặp `AttributeError` khi chạy. Sửa xong Go side thì phía Python của từng backend (cffi `callback_setup`, C++ `callback_trampoline`, C-API `buildTuple`) phải bọc int thành đối tượng gọi được. Thiếu một backend là trên backend đó callback nhận một số nguyên.
6. **Lifetime handle.** Gọi `m.Counter()()` liên tiếp: đối tượng tạm bị GC và DecRef. Nếu IncRef/DecRef lệch (vd. getter tạo handle mới mỗi lần nhưng `__init__` không IncRef) thì func bị xoá khỏi bảng handle trong khi Go vẫn cần. Khi đó trạng thái closure mất, hoặc `VarFromHandle` trả nil.
7. **Array of func** (`[2]func()`, `S1.F3 [4]Func`). gopy trả array theo kiểu deptr/copy, nên `funcs.F7[0] = f` có thể không ghi vào biến Go. Ngữ nghĩa copy hay alias chỉ thấy khi chạy.

**Các tầng phải sửa.**
- Lọc và symbol: `bind/symbols.go`, `bind/package.go`, `bind/types.go`.
- Sinh code: `bind/gen_func.go`, `bind/gen_struct.go`, `bind/gen_varconst.go`, `bind/gen_slice.go`, `bind/gen_map.go`, `bind/gen_type.go`, `bind/gen.go`.
- Callback: `bind/callback.go`, `bind/cffi_callback.go`, `bind/pybind11_callback.go`.
- Backend: `bind/cffi_build.py`, `bind/pybind11_build.py`, `bind/nanobind_build.py`, `bind/capi_build.py` (wrapper C-API).
- Có thể sửa `gopyh/handle.go` (chuyển kiểu func có tên và không tên).
- Test: `_examples/funcs` (mở khối TODO) hoặc `_examples/funcvals` mới, cộng `TestBind...` trong `main_test.go`.

**Cổng.**
- G1: không có đường Go→Python cho func ở đâu trong repo. Callback Python→Go có sẵn nhưng là chiều ngược và cơ chế khác, nên không chép được.
- G2: không có cài đặt tham chiếu tương ứng. gomobile cũng không hỗ trợ func type. gopy trước 2019 (#33, đóng 2015) là kiến trúc khác hẳn, đã bị viết lại.
- G9: không thư viện nào làm sẵn.
- G7: khoảng 8–10 mệnh đề (danh sách 1–7 ở trên).
- G3, kiểm trùng (đã tải 181 PR và 242 issue mọi trạng thái về local rồi grep):
  - regex `func(tion)? value|func-typed|function pointer` chỉ ra #33 (CLOSED COMPLETED 2015, gopy cũ);
  - #184 và #233 OPEN, không có PR nào;
  - từ khoá "callback" ra #423, #366, #332, #187 (OPEN, không PR) và PR #361 (CLOSED, về GIL).
  - Fork theo `pushed_at` gần nhất: MooseTheRebel (fix/issue-381), IgorOffline, satarsa (fix-395), andypeng2015: ahead=0. josephliao73 ahead=4 (commit "a"), FObersteiner ahead=6 (segfault fix, release). Không fork nào làm func value.
  - `gh search` bị rate-limit giữa chừng, nên đã thay bằng dump `gh pr list/issue list --state all`.

**Rủi ro.**
1. Rất rộng (12 ngữ cảnh × 5 backend), có thể không model nào pass. Khi cần thì thu hẹp: bỏ nanobind (gần giống pybind11), hoặc giữ đủ 5 backend nhưng bỏ map và array.
2. Phải quyết định thiết kế trong description (đối tượng gọi được là lớp gì; method của kiểu func có tên; copy hay alias của array). Nhưng phải giữ ≤ 330 từ.
3. Test cần chạy cùng example trên nhiều backend. Hiện `main_test.go` lấy backend từ env của process, nên test.patch phải tự set `GOPY_BACKEND` cho process `gopy` con (`runGopy` dùng env mặc định).
4. Issue #423 (exception trong callback) đang có kế hoạch "Step 2" từ b-long. Đừng đưa chuyện exception của callback Python vào task.

**Ước lượng.** Khó. Agent phải làm qua 3 cài đặt callback và 4 file build.py, và mỗi vòng build mất vài phút. Dự đoán run dài 450K–800K, gần int128 nhất trong các ý tưởng ở đây. Khả năng Orion giải trọn ≤25% là hợp lý. Vega có thể giải nếu test chia nhỏ theo backend.

---

## Ý tưởng 2 (xếp hạng 2): Hỗ trợ channel (`chan T`, `<-chan T`, `chan<- T`) xuyên ranh giới

**Title:** "Support Go channels: send/recv/close/iterate from Python, as params, results, fields, vars, slices, maps" (issue #67, mở từ 2015. sbinet gợi ý mô hình hộp mờ hoặc generator, "wouldn't be against a PR".)

**Hiện tại.** Bị chặn ở 5 chỗ: `symbols.go:102-104, 119-121, 762-763, 828-829`, `package.go:390`. Hàm có chan bị bỏ qua.

**Hành vi muốn.**
- Đối tượng `Chan` ở Python có `send(v)`, `recv()` trả `(v, ok)`, `try_send`, `try_recv`, `close()`, `len()`, `cap`, và `for v in ch` dừng khi channel đóng.
- Tạo channel từ Python được, có buffer.
- Thao tác Go sẽ panic (send lên channel đã đóng, close hai lần, close channel nil) thì raise exception Python, không crash.
- Channel một chiều không có thao tác bị cấm. Channel hai chiều truyền được vào tham số một chiều.
- Phần tử là handle (struct pointer, slice) thì nhận về lớp bọc.
- Thao tác chặn phải nhả GIL.

**P1:** param, kết quả, `(chan, error)`, field, var, phần tử slice, giá trị map, tham số callback, `chan chan T`, và phần tử complex trên plain-C (đi qua dạng 2 số float, `plainc.go:106-120`). Hook: một symbol handle mới ở `symbols.go`, một `gen_chan.go` mới (send/recv/close export), lớp Python trong `gen.go`. Phần chuyển đổi phần tử dùng lại `goToCgo`/`cgoToGo` (`plainc.go:205-260`). Nhận về `(v, ok)` cần 2 kết quả, nên mỗi backend phải xử lý riêng: cffi có kiểu trả struct như complex, pybindgen thì không trả struct được.

**P2:** ngữ nghĩa channel của Go (`go run`), cộng CPython. Offline được.

**P3:** như ý tưởng 1, 1–2 phút cho mỗi backend.

**P4: sai khi chạy.**
- Handle lưu `chan int`, converter của `<-chan int` làm assertion `p.(<-chan int)`, nên panic khi truyền vào hàm nhận channel một chiều.
- `recv` viết tay không `saveThread`: trên pybindgen/capi giữ GIL khi chặn, nên test có thread Python send song song bị deadlock (plain-C không bị).
- Send lên channel đã đóng làm Go panic. Không có `recover()` nên process chết.
- Channel nil: `Register` trả -1, `recv` treo vĩnh viễn.
- Iterator không dừng đúng lúc channel đóng, hoặc nuốt phần tử còn trong buffer sau `close`.
- Phần tử struct trả về là int handle, chưa bọc.

**Tầng phải sửa:** `bind/symbols.go`, `bind/package.go`, một `bind/gen_chan.go` mới, `bind/gen_type.go`, `bind/gen.go`, các `*_build.py` (nếu recv trả 2 giá trị), `bind/callback.go`.

**Cổng.**
- G1: `gen_slice.go` (elem/set/append qua `goToCgo`) là **một mẫu gần sát để chép**. Đây là rủi ro "thêm biến thể theo mẫu" (81K–126K).
- G2, G9: OK.
- G3: regex `\bchan(nel)?s?\b` chỉ ra #67 (OPEN) và các PR không liên quan (#393, #117, #61). Không fork nào làm.

**Ước lượng:** 200K–400K. Phần ngữ nghĩa khi chạy (GIL, panic, chiều channel) tốt, nhưng lớp chuyển đổi chép được từ slice.

---

## Ý tưởng 3 (xếp hạng 3): Embedding struct theo đúng luật selector của Go

**Title:** "Struct embedding: promote fields and methods from every embedded field (value, pointer, interface, unexported) following Go's depth and ambiguity rules"

**Hiện tại.** Chỉ hỗ trợ embedding ở **field đầu tiên**, theo kiểu struct value:
- `Struct.FirstEmbed` (`bind/types.go:93-110`) cho lớp Python kế thừa lớp của struct nhúng (`gen_struct.go:15-19`);
- runtime `gopyh.Embed` (`gopyh/handle.go:71-95`) chỉ đi field 0, kind Struct;
- method gọi qua `gopyh.Embed(...)` (`gen_func.go:505`, `gen_type.go:77,156`);
- `sortStructEmbeds` (`package.go:624`);
- field nhúng bị bỏ (`symbols.go:126-128`);
- kiểu không export thì báo lỗi (`symbols.go:767`).

**Hành vi muốn.**
- Mọi field và method được promote (nhúng ở vị trí bất kỳ, nhúng `*T`, nhúng interface, nhúng kiểu chưa export như `struct{ inner }`) đều truy cập được từ Python, đúng luật độ sâu của Go: nông hơn thì thắng, cùng độ sâu thì mơ hồ và không có thuộc tính.
- Setter ghi xuyên vào struct ngoài.
- Con trỏ nhúng là nil thì raise thay vì crash.
- `String()` được promote thì dùng làm `__str__`.
- Truyền Outer vào tham số interface mà Outer chỉ thoả qua method được promote thì vẫn chạy.

**P1:** đọc/ghi field promote ở độ sâu 1 và 2, nhúng con trỏ, method có receiver value hoặc pointer, interface nhúng, che khuất và mơ hồ, nhúng kiểu chưa export, `__str__`, thứ tự tham số positional của `__init__`, phần tử `[]Outer`. File: `types.go`, `gen_struct.go`, `gen_func.go`, `gen_type.go`, `package.go`, `symbols.go`, `gopyh/handle.go`. Backend không liên quan: getter và setter đều đi qua `mod.add_function` chung.

**P2:** luật selector của Go (`go run`). Offline được.

**P3:** 1–2 phút mỗi vòng. Chỉ cần một backend, nên vòng thử ngắn hơn ý tưởng 1.

**P4: sai khi chạy.**
- Agent mở rộng mô hình kế thừa sang **đa kế thừa Python**. Khi đó MRO chọn sai, ví dụ Outer{A; B}, A{C}, C.X, B.X: Go chọn B.X (độ sâu 1), còn MRO (Outer, A, C, B) trả C.X. Hai field cùng độ sâu thì Python vẫn trả một giá trị, trong khi Go coi là mơ hồ.
- `gopyh.Embed` chỉ đi field 0, nên method của struct nhúng ở field thứ hai gọi trên Outer bị assertion nil và panic.
- Nhúng `*Inner` là nil thì panic khi chạy.
- Promote từ `struct{ inner }`: kiểu `inner` bị loại hẳn ở `symbols.go:767`, nên property thiếu lặng lẽ.

**Cổng.**
- G1: **đã có mẫu first-embed** để mở rộng. Rủi ro "đọc là thấy hết điểm cần hook" (181K), vì `FirstEmbed` và `Embed` grep ra ngay.
- G3: regex `embedded|promot|anonymous field` chỉ ra #203, #65 (không liên quan, đã đóng). Không có PR.

**Ước lượng:** 180K–350K.

---

## Ý tưởng 4 (xếp hạng 4): Package có generics: bỏ qua khai báo generic, bind các instantiation

**Title:** "Packages using generics: skip generic declarations and constraint interfaces, bind instantiated types (Box[int], Pair[string, *T]) reachable from the API, with their fields and methods" (issue #283 OPEN. Ví dụ zap sinh ra `ptrFromHandle_zap_ObjectMarshalerPtr_T any_`.)

**P1:**
- đặt tên id và lớp Python cho type có tham số (`symbols.go:426-450`, typeGoName/typeIdName);
- method của instance;
- field;
- slice và map của instance;
- alias generic (`type IntBox = Box[int]`);
- interface constraint phải loại (`addInterfaceType`, `symbols.go:1150`);
- hàm generic phải bỏ (`isPyCompatFunc`);
- tham số kiểu đến từ package khác (import).

**P2:** trình biên dịch Go, cộng `go run`.

**P4 yếu.** Phần lớn lỗi là **lỗi biên dịch** của code sinh ra: phản hồi nhanh, lộ ngay. Lỗi chỉ lộ khi chạy có ít: Python NameError khi tên lớp ở `.py` lệch với tên ở Go, hoặc hai instance cùng id thì ghi đè nhau.

**G3:** regex `generic|type param` ra #283 OPEN, không PR.

**Ước lượng:** 120K–250K. Không khuyên dùng.

---

## Ý tưởng 5 (xếp hạng 5, dự phòng): Callback Python nhận và trả mọi kiểu gopy bind được, trên mọi backend

**Tóm tắt.**
- Callback trả `str` (plain-C hiện từ chối: `callback.go:169-179`; README ghi "The plain-C backends skip it". C-API thì SIGSEGV vì `PyBytes_AsString` trên `str`, issue #366, `symbols.go:652`).
- Trả struct pointer hoặc slice dưới dạng lớp bọc.
- Tham số handle đến Python thành lớp bọc thay vì int (test hiện ghi "a Go struct arrives as a handle").
- Tham số complex.
- Nhiều tham số func trong một hàm (#332, `symbols.go:193-198`; `_fun_arg` là tên cố định).

**P4 tốt.**
- Đối tượng mới tạo mà callback trả về bị `__del__` DecRef ngay khi wrapper trả, nên handle bị xoá trước khi Go đọc, và `VarFromHandle` trả nil (tất định trên CPython).
- Thời gian sống của `char*` trả về ở cffi.
- C++ `std::string` ở pybind11.

**Rủi ro trùng cao.** #423 (exception trong callback, mở 2026-12-01, có kế hoạch "Step 2: the real fix"), #366, #332 đều mở và gần chủ đề, rất dễ có PR sớm. Phần "thêm kiểu vào switch callback" giống "thêm biến thể theo mẫu". Chỉ dùng nếu ý tưởng 1 bị loại. Có thể gộp phần "callback nhận func value" vào ý tưởng 1 (đã gộp, ngữ cảnh 11).

---

## Xếp hạng và khuyến nghị

1. **Ý tưởng 1 (func values)**: đáng pilot nhất.
   - Là khái niệm mới hoàn toàn theo chiều Go→Python.
   - Phải đúng ở khoảng 12 ngữ cảnh, nằm trong khoảng 15 file của 3 tầng: shim Go, wrapper `.py`, và build.py/C++ của từng backend.
   - Có 3 cài đặt callback độc lập phải unwrap.
   - Oracle là Go cộng sự nhất quán giữa các backend.
   - Mỗi vòng build c-shared cộng extension mất phút.
   - Ít nhất 5 lỗi chỉ lộ khi chạy: Keep/CallKept bị từ chối, assertion sai giữa func có tên và không tên, nil crash, GIL deadlock, callback bị skip lặng lẽ.
   - Được maintainer mong muốn (#184, #233), có sẵn khung `_examples/funcs`, không có PR và fork nào.
   - Đây là ý tưởng gần khuôn int128 nhất.
2. **Ý tưởng 2 (channels)**: dự phòng tốt. Ngữ nghĩa khi chạy mạnh, nhưng `gen_slice.go` là mẫu để chép.
3. **Ý tưởng 3 (embedding)**: P4 có lỗi MRO hay, nhưng hook lộ rõ và có mẫu first-embed.
4. Ý tưởng 4 và 5: không khuyên dùng (P4 yếu, hoặc rủi ro trùng).

**Gợi ý pilot ý tưởng 1.**
- Bắt đầu với 3 backend: `pybindgen` (mặc định), `capi`, `cffi`. Mỗi cái có cơ chế callback khác nhau.
- Nếu run quá ngắn thì thêm `pybind11`. Không cần thêm `nanobind`, vì gần như bản sao của pybind11.
- Test: một example `_examples/funcvals` với `want` theo Go. Mỗi backend một `TestBindFuncValues_<backend>` để chấm từng phần.
- Dockerfile cần: `python3-dev`, `g++`, `pip install pybindgen cffi pybind11`, `goimports`, `go mod download`.
