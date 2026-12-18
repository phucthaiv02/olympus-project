# Ideation report — hpyproject/hpy (2026-12-18, pilot Mode A)

Repo: https://github.com/hpyproject/hpy @ `0a1d8791dfb28ea7d928bd1aabe37cc40dfb8146` (master, commit 2026-09-05), MIT, 1.140 sao. Slot: toàn platform 0/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need` không in repo → còn hạn). `repo_check.sh`: OK.
Clone: `hpy-weakrefs/hpy` (đầy đủ, 48 nhánh remote, `core.autocrlf=false`).

Ý tưởng tìm bằng đọc code: `hpy/tools/autogen/public_api.h` (danh sách API, so với C API của CPython), `hpy/devel/src/runtime/ctx_type.c` (tạo kiểu, dealloc, field ẩn của vectorcall), `ctx_module.c`, `docs/porting-guide.rst`, `docs/module-state.txt`, các slot `NOT SUPPORTED` trong `public_api.h`.

## Ứng viên

### 1. Weak reference cho kiểu HPy + API `HPyWeakref_*` (CHỌN)

Chỗ thiếu: không có cách nào khai báo một kiểu HPy nhận weak reference (HPy giấu layout, không có `tp_weaklistoffset`), và `public_api.h` không có hàm weakref nào. Cả repo, mọi nhánh, mọi commit không có chữ `weakref` (`git log --all -S weakref` rỗng; grep `weak` chỉ ra `tp->tp_weaklist = NULL`).

P1 (ngữ cảnh, mỗi cái một đường code riêng):
1. Kiểu pure shape Object không có destroy/traverse: dealloc mặc định của CPython (`subtype_dealloc`) — `ctx_type.c` `create_slot_defs`.
2. Kiểu có `HPy_tp_destroy` hoặc `HPy_tp_traverse`: dealloc riêng `hpytype_dealloc` (`ctx_type.c:230`) không gọi `PyObject_ClearWeakRefs`.
3. Kiểu GC có `HPyField`, đối tượng chết trong chu trình: `hpytype_clear` + gc của CPython (callback weakref trong gc).
4. Kiểu con HPy có struct riêng (struct kế thừa struct của base): field ẩn nối sau `basicsize` của base trùng với field của kiểu con (cùng cơ chế vectorcall `ctx_type.c:713`).
5. Kiểu có `HPy_tp_call`: đã có một field ẩn (vectorcall), field thứ hai phải xếp không chồng; `__vectorcalloffset__` tường minh.
6. Builtin shape Float/Unicode/List/Dict/Type (header khác nhau, `_HPy_GetHeaderSize`), và Long/Tuple (itemsize ≠ 0: không nối field được → `TypeError` như class Python con của `int`/`tuple`).
7. Kiểu legacy (`HPyType_BuiltinShape_Legacy`, `basicsize = 0` kế thừa) và metaclass (`HPyType_SpecParam_Metaclass`, `PyType_FromMetaclass`).
8. Class Python kế thừa kiểu HPy (có và không có cờ): `type_new` tự thêm `__weakref__` hay không, `subtype_dealloc` dọn weakref ở tầng nào.
9. API ở CPython ABI: cài đặt riêng trong `hpy/devel/include/hpy/cpython/` (macro/inline, `PyWeakref_GetObject` trả tham chiếu mượn → phải incref).
10. API ở universal ABI: `public_api.h` → autogen (`autogen_ctx.h`, trampoline `universal/autogen_trampolines.h`, `universal/src/autogen_ctx_def.h`) + cài đặt `ctx_*` trong runtime (file mới phải vào `setup.py` và danh sách source của `hpy.devel` cho CPython ABI).
11. Debug mode: wrapper sinh tự động `hpy/debug/src/autogen_debug_wrappers.c`; handle trả về phải được mở/đóng đúng (leak detector của test).
12. Trace mode: `hpy/trace/src/autogen_trace_*` (bảng tên hàm, đếm lượt gọi).

Không có hook chung: autogen phủ (9)–(12) một phần nhưng không viết `ctx_*` và CPython ABI; (1)–(8) là các đường khác nhau trong `ctx_type.c` + hành vi của CPython (`subtype_dealloc`, `inherit_special`, `type_new`).

P2 oracle: CPython. Cùng hành vi với class Python bình thường (agent so ngay trong image: `weakref.ref` trên class Python, class con của `int`/`float`/`list`...) và với extension C API thuần có `tp_weaklistoffset`; debug mode của HPy bắt rò handle. Description không đưa ví dụ vào/ra cho từng ngữ cảnh.

P3: mỗi vòng = (autogen nếu đổi `public_api.h`, 0,7 s) + `make` build lại `hpy.universal`/debug/trace và static lib `hpy-ctx-cpython` (15–28 s) + mỗi test compile một extension C cho từng ABI (~0,3–1 s mỗi ABI). Một vòng sửa runtime → thấy kết quả ≈ 30–90 s (đo trong image, `TASK.md` G14). Trung bình: chậm hơn brython (~1 s) nhiều, nhanh hơn llgo (build compiler).

P4 (bản đầu hợp lý sai khi chạy, mỗi cái độc lập):
- (a) chỉ thêm field ẩn + `__weaklistoffset__` theo mẫu vectorcall → **đã kiểm bằng probe** (`probe_test_weak_member_hack.py`): kiểu không GC dùng nhánh non-GC của `subtype_dealloc` (CPython 3.12), nhánh này không gọi `PyObject_ClearWeakRefs`, nên sau `del` ref vẫn trả đối tượng đã giải phóng rồi segfault (cả universal, cpython, debug); kiểu có `HPy_tp_destroy`/traverse đi qua `hpytype_dealloc`, cũng không dọn weakref;
- (b) field ẩn nối sau struct của base → kiểu con HPy có field riêng ghi đè con trỏ weaklist → hỏng bộ nhớ khi tạo/dọn weakref, chỉ lộ khi chạy kiểu con;
- (c) `HPy_tp_call` + cờ mới: hai field ẩn tính offset từ cùng `basicsize` → chồng nhau, gọi đối tượng hoặc dọn weakref crash;
- (d) dùng `Py_TPFLAGS_MANAGED_WEAKREF` của 3.12 cho gọn → ràng buộc của CPython (GC, kế thừa, pre-header) lộ ra lúc tạo kiểu/dealloc (cần kiểm trong image);
- (e) CPython ABI: `PyWeakref_GetObject` trả tham chiếu mượn → thiếu incref, refcount âm, crash muộn; chỉ lộ ở ABI cpython;
- (f) shape Long/Tuple: nối field vào đối tượng có phần biến đổi → hỏng dữ liệu thay vì `TypeError`.

G1 (mẫu chép): RISK — field ẩn của vectorcall (`ctx_type.c:690–733`) là mẫu cho phần layout; nhưng dealloc, kế thừa, GC, API 4 ABI không có mẫu. G2: không port được từ đâu (CPython làm ở `typeobject.c` với layout khác). G3: không có PR/nhánh/fork (xem `TASK.md`). G9: CPython làm phần nặng (weakref list, callback, gc) — RISK: phần việc là tích hợp, không phải thuật toán; nhưng chính các điểm tích hợp là nơi sai lúc chạy.

### 2. Module state (`HPyModuleDef.size > 0`, `HPyModule_GetState`) — DROP (G3)

`ctx_module.c:96`: "Module state is not supported yet in HPy" (GH-328). Có PR mở #328 "RFC: Basic module state support" và issue mở #286 "Provide API for module state" → trùng (G3 DROP).

### 3. Slot `HPy_tp_iter` / `HPy_tp_iternext` (và `tp_getattro`/`setattro`/`descr_set`) — DROP (G1, G13)

`public_api.h:1518–1525` để các slot này `//` (chưa hỗ trợ). Thêm slot đi theo đúng mẫu của các slot đã có (`HPySlot` autogen, trampoline sinh tự động): một hook chung (autogen), có mẫu chép (G1), không có ngữ cảnh lúc chạy khác nhau (G13 < 6).

### 4. Exception state API (`HPyErr_Fetch`/`Restore` hoặc `GetRaisedException`) — DROP (G13, G10)

`public_api.h` chỉ có `HPyErr_Occurred/Clear/SetObject...`. Thêm 2–3 hàm qua autogen, cài đặt 1–2 dòng gọi C API; ngữ cảnh < 6, bản đầu gần như chắc đúng (G10).

## Kết luận

Chỉ ứng viên 1 qua G13 và G15; G14 là RISK trung bình (30–90 s/vòng), không DROP. Rủi ro chính: G1 (mẫu vectorcall cho phần layout) và P3 trung bình (vòng compile C vài chục giây, không phải build compiler).

Rủi ro repo: README (commit 8a0a89e1, 2026-09-04) ghi "HPy is no longer actively maintained" nhưng "Contributions are welcome"; commit cuối 2026-09-05 nên vẫn qua điều kiện "có commit trong 12 tháng". PR mở #494 (Python 3.13, managed dict) sửa cùng `hpytype_clear` trong `ctx_type.c`, khác cơ chế.
