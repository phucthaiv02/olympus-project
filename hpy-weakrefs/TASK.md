# Task: Weak references to HPy objects (hpyproject/hpy)

- Repo: https://github.com/hpyproject/hpy (MIT, Python + C, 1.140 sao)
- Commit: 0a1d8791dfb28ea7d928bd1aabe37cc40dfb8146 (master, 2026-09-05, "Merge pull request #495 from hpyproject/ss/hpy-status")
- Issue URL: (không có; `ISSUE.md` viết local, không đăng)
- Slot lúc chọn: all_used 0/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`); `slots.sh need hpyproject/hpy` ngày 2026-12-18 không in gì (còn hạn). `repo_check.sh`: OK (last_commit 2026-09-05).
- Title: Weak references to HPy objects
- Language: python — Category: feature_request
- Clone: `hpy-weakrefs/hpy` (clone đầy đủ, `core.autocrlf=false`)
- Image: `olympus-task-hpy-weakrefs:5fc0e9e79c99` (image id `sha256:74c8b212c6a1…`, `image.json`)
- Trạng thái: v1 pilot (description + Dockerfile + task.json). Chưa viết test/solution (chờ rollout thử).

## Description
`description_vi.md` (nguồn) → `description.md` (gtx qua `make_description.py`). Khuôn int128: câu yêu cầu + ví dụ cú pháp (cờ, hai hàm, `weakref.ref(obj, callback)`), một bất biến rộng ("cờ chỉ là thuộc tính của kiểu, nên weak reference phải đúng ở mọi nơi kiểu HPy được dùng") kèm danh sách ngữ cảnh ở mức nhóm, oracle ngoài (extension C API tương đương với `tp_weaklistoffset`/`PyWeakref_NewRef`/`PyWeakref_GetObject`). Không có đoạn loại trừ (v1). Không có ví dụ vào/ra cho từng ngữ cảnh.

Dịch: gtx bị 429 (Too Many Requests) từ 02:3x tới 03:16, lần thử thứ 14 (03:18) thành công. Bản gtx thô: `desc-vi/description.gtx-raw.md`. Sửa tay (chỉ chỗ sai nghĩa/ngữ pháp): câu 2 gtx ghép hai mệnh đề thành "A type … has the new flag …, its instance can be used" → "If a type … has …, its instances can be used with the `weakref` module like instances of …"; "in one cycle" → "as part of a reference cycle" (chu trình tham chiếu, không phải một vòng gc); "returns the new handle" → "returns a new handle"; "Extension reads back" → "The extension reads it back"; "report `TypeError`" → "`HPyWeakref_NewRef` raises `TypeError`" (gtx mất chủ ngữ); "the weak reference must be true" → "weak references must work correctly"; "models with …/legacy models" → "types with …/legacy types" (gtx dịch "kiểu" thành "models"); "corresponding to shape … reports" → "corresponding to the shape … raises"; "(with call count)" → "(calls are counted)"; "should be the same" → "must be the same". 283 từ kể cả title; `make_description.py --no-translate` gate OK (17 câu thô, ≈ 14 mệnh đề thật).

Tên public mà description phải nêu (test sẽ dùng, người giải không tự biết): `HPy_TPFLAGS_HAVE_WEAKREF`, `HPyWeakref_NewRef(ctx, obj, callback)`, `HPyWeakref_GetRef(ctx, ref)`.

## Mệnh đề yêu cầu (≈ 14)
1. Kiểu có cờ `HPy_TPFLAGS_HAVE_WEAKREF` → instance dùng được với module `weakref` như class Python.
2. `ref()` trả đúng đối tượng khi còn sống.
3. Đối tượng chết → `ref()` trả `None`.
4. Callback chạy đúng một lần khi đối tượng chết, kể cả khi gc thu hồi trong chu trình.
5. `HPyWeakref_NewRef(ctx, obj, callback)`: callback `HPy_NULL` hoặc callable, trả handle mới tới weakref.
6. `HPyWeakref_GetRef(ctx, ref)`: handle mới tới đối tượng, hoặc tới `None` nếu đã chết.
7. Đối tượng không nhận weak reference → `TypeError`.
8. Đúng ở mọi builtin shape.
9. Đúng với kiểu có `HPy_tp_destroy`, kiểu GC có `HPyField`, kiểu có `HPy_tp_call`, kiểu legacy.
10. Đúng ở kiểu con (HPy hoặc class Python, có/không field riêng).
11. Dữ liệu đối tượng giữ nguyên.
12. Shape mà class Python con của builtin tương ứng không nhận weakref (int, tuple) → `HPyType_FromSpec` báo `TypeError`.
13. Hai hàm chạy như nhau ở CPython ABI, universal, debug (không rò handle), trace (đếm lượt gọi).
14. Kết quả giống extension C API tương đương.

## Các tầng dự kiến phải sửa (đã mở ra đọc)
| Tầng | File | Vai trò |
|---|---|---|
| Khai báo API + cờ | `hpy/tools/autogen/public_api.h`, `hpy/devel/include/hpy/hpytype.h` | hai hàm mới (`HPy_ID`), cờ `HPy_TPFLAGS_HAVE_WEAKREF` |
| Autogen | `hpy/tools/autogen/*` → `hpy/devel/include/hpy/universal/autogen_ctx.h`, `autogen_trampolines.h`, `hpy/universal/src/autogen_ctx_def.h`, `autogen_ctx_impl.h`, `hpy/devel/include/hpy/cpython/autogen_api_impl.h` | ctx struct, trampoline universal, bảng hàm |
| Runtime (dùng chung CPython ABI qua static lib `hpy-ctx-cpython` và universal) | `hpy/devel/src/runtime/ctx_type.c` (+ file `ctx_*.c` mới nếu có, phải vào `setup.py`) | layout field ẩn, `create_slot_defs` (dealloc, `__weaklistoffset__`), `hpytype_dealloc`/`hpytype_clear`, kiểm shape itemsize, kế thừa |
| CPython ABI | `hpy/devel/include/hpy/cpython/` (`hpy.h`/`misc.h` hoặc autogen_api_impl) | cài đặt inline, tham chiếu mượn của `PyWeakref_GetObject` |
| Universal | `hpy/universal/src/ctx*.c` hoặc runtime `ctx_*` | `ctx_Weakref_*` |
| Debug mode | `hpy/debug/src/autogen_debug_wrappers.c`, `autogen_debug_ctx_init.h` (sinh), `debug_ctx.c` nếu cần tay | handle mở/đóng, unwrap callback |
| Trace mode | `hpy/trace/src/autogen_trace_wrappers.c`, `autogen_trace_func_table.c` (sinh) | đếm lượt gọi |
| Docs (không bắt buộc) | `docs/api-reference/`, `docs/porting-guide.rst` | |

Chỗ có thể chép: field ẩn của vectorcall (`ctx_type.c:690–733`, `create_member_defs` `__vectorcalloffset__`) cho phần layout; mẫu hàm trả handle mới (`HPyCapsule_*`, `HPyContextVar_*`) cho phần API. Không có mẫu cho dealloc/kế thừa/GC của weakref.

## Hành vi test cần phủ (mỗi dòng một nhóm; test dùng `make_module`, chạy mọi ABI mặc định + trace)
- pure shape Object: ref/proxy/WeakValueDictionary/finalize; sống → đúng đối tượng; chết → `None`, callback 1 lần (đối tượng **không** GC, không destroy — xem P4 a).
- kiểu có `HPy_tp_destroy`; kiểu GC (`HPy_TPFLAGS_HAVE_GC` + `HPy_tp_traverse` + `HPyField`) chết trong chu trình, `gc.collect()`.
- kiểu con HPy có field riêng (struct kế thừa) và class Python con: field giữ giá trị sau khi tạo/xoá nhiều weakref; weakref tới instance kiểu con.
- kiểu có `HPy_tp_call` + cờ: gọi được, weakref đúng.
- shape Float/Unicode/List/Dict: weakref đúng, giá trị builtin giữ nguyên; shape Long/Tuple (+ itemsize ≠ 0) → `TypeError` khi tạo kiểu.
- kiểu legacy (`HPyType_BuiltinShape_Legacy`) có cờ.
- kiểu không có cờ: `weakref.ref` → `TypeError`; `HPyWeakref_NewRef` trên đối tượng không nhận weakref → `TypeError`, trả `HPy_NULL`.
- `HPyWeakref_NewRef`/`GetRef` ở cpython/universal/debug (leakdetector) và trace (`get_call_counts`).
- regression: toàn bộ `test/` hiện có.

## Kiểm trùng (8 bước, 2026-12-18)
| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `code_check.sh hpy-weakrefs/hpy weakref weaklist Weakref PyObject_ClearWeakRefs HAVE_WEAKREF` | không có (chỉ `tp->tp_weaklist = NULL` khi copy type trong nhánh metaclass; microbench C thuần `tp_weaklistoffset = 0`) | `ctx_type.c:1201`, `microbench/src/cpy_simple.c:120` |
| 1b | chạy được một phần? | probe `probe_test_weak_member_hack.py` trong image: kiểu không cờ → `TypeError` ở cả 3 ABI; mẹo khai báo member `__weaklistoffset__` thủ công → ref vẫn trỏ đối tượng đã giải phóng sau `del` (`after gc <mytest.W object at 0x…>`), rồi segfault ở cả universal/cpython/debug | không có hỗ trợ nào dùng được | lệnh `pytest -s test/test_probe_weak.py -k "step3 and universal"` |
| 2 | gỡ có chủ đích | `git log --all -S weakref` (48 nhánh) | rỗng | |
| 3 | PR theo từ khóa | `dup_search.sh hpyproject/hpy weakref "weak reference"`; `gh search prs --repo hpyproject/hpy weak` | không PR nào | |
| 4 | code của PR khác | `pr_code_check.sh --grep "weak\|Weakref\|weaklist" ctx_type.c public_api.h` | chỉ #335 (merged, metaclass) thêm `tp->tp_weaklist = NULL`; PR mở #494 (fix #493, Python 3.13 managed dict) sửa `hpytype_clear`/thêm traverse trong `ctx_type.c` — cùng file, khác cơ chế | gh pr diff 494 |
| 5 | issue tương tự | `dup_search.sh`, `gh search issues --repo hpyproject/hpy weak/__weakref__/weaklist` | không có | |
| 6 | quyết định thiết kế | Discussions (dup_search), `docs/`, `leysin-2020-design-decisions.md`, roadmap | không nhắc weakref; README 2026-09 ghi "HPy is no longer actively maintained… Contributions are welcome" | `git show 8a0a89e1` |
| 7 | hệ sinh thái | `gh search code HPyWeakref`, `"__weaklistoffset__ HPy"`, `weaklist repo:hpyproject/numpy-hpy`, `HPy_TPFLAGS weakref` | không có cài đặt công khai | |
| 8 | project này | `grep -ril hpyproject/hpy */TASK.md` | không task nào khác trên hpy | |

## Cổng (G1–G15)
| # | Kết quả | Ghi chú |
|---|---|---|
| G1 mẫu sẵn | RISK | field ẩn vectorcall là mẫu cho layout; dealloc/GC/kế thừa/API 4 ABI không có mẫu. Probe cho thấy chép đúng mẫu vectorcall (member `__weaklistoffset__`) cho ra use-after-free |
| G2 port tham chiếu | PASS | CPython `typeobject.c` làm khác (type_new, managed weakref 3.12 pre-header); không port từng dòng được |
| G3 PR/fork | PASS | không PR/nhánh/fork/code công khai |
| G4 all_used | PASS | 0/50 (không bảo đảm chưa ai làm) |
| G5 chỗ thiếu hiển nhiên | RISK thấp | weakref là chỗ thiếu thấy được khi so với C API, nhưng 0/50 |
| G6 phạm vi kiến trúc | PASS | ≥ 6 tầng: public_api/autogen, runtime ctx_type, CPython ABI header, universal ctx, debug, trace (bảng trên) |
| G7 phạm vi hành vi | PASS | 1 nhóm (weak reference), ~14 mệnh đề, ~300 từ |
| G8 repo nổi tiếng | PASS | 1.140 sao |
| G9 thư viện nền | RISK | CPython lo danh sách weakref, callback, gc; phần việc là tích hợp vào layout/dealloc/ABI của HPy — chính các điểm đó sai lúc chạy |
| G10 lần thử đầu sai | PASS | ≥ 4 chỗ độc lập, chỉ lộ khi chạy (P4 dưới); (a) đã kiểm bằng probe |
| G11 phối hợp tầng | PASS | layout + dealloc + gc + kế thừa phải khớp nhau; hai field ẩn (vectorcall + weaklist) tác động lên nhau |
| G12 prechecks seq | chưa chạy (không push) | |
| G13 phủ khắp (P1) | PASS | 12 ngữ cảnh ở `ideation-report.md`; không hook chung |
| G14 vòng đắt (P3) | RISK trung bình | đo trong image (`--cpus 2 --memory 1200m`, máy đang chạy rollout khác): `make` sau khi sửa runtime 28,1 s (15,5 s lần trước); autogen 0,7 s; một test nhỏ qua 3 ABI 2,5 s; `test_hpytype.py` (105 test) 55 s. Một vòng sửa runtime → thấy kết quả ≈ 30–90 s. Không phải build compiler như llgo, nhưng gấp ~30 lần brython (~1 s) |
| G15 oracle ngoài (P2) | PASS | CPython: class Python và class con của builtin (đã đo: float/str/list/dict/object nhận weakref, int/tuple/bytes không) và extension C API có `tp_weaklistoffset`; leak detector của debug mode. Description không có ví dụ vào/ra cho từng ngữ cảnh |

## P4 — bản đầu hợp lý sai khi chạy
- (a) **Đã kiểm**: thêm `tp_weaklistoffset` qua member `__weaklistoffset__`/field ẩn như vectorcall nhưng không gắn dealloc riêng → kiểu không GC dùng `subtype_dealloc` nhánh non-GC của CPython 3.12, nhánh này không gọi `PyObject_ClearWeakRefs` → `ref()` trả đối tượng đã giải phóng, crash muộn. Đường `hpytype_dealloc` (kiểu có destroy/traverse) cũng không dọn weakref.
- (b) field ẩn nối sau struct của base → kiểu con HPy có field riêng ghi đè con trỏ weaklist (`tp_weaklistoffset` được kế thừa nguyên offset).
- (c) `HPy_tp_call` + cờ: hai field ẩn cùng tính từ `basicsize`.
- (d) CPython ABI: `PyWeakref_GetObject` trả tham chiếu mượn → thiếu `Py_INCREF` → refcount sai, chỉ lộ ở ABI cpython.
- (e) Long/Tuple shape: nối field vào phần biến đổi → hỏng dữ liệu thay vì `TypeError`.
- (f) file runtime mới không vào static lib `hpy-ctx-cpython`/`setup.py` → symbol thiếu chỉ ở ABI cpython.

## Rủi ro
- [MEDIUM] P3 trung bình (30–90 s/vòng), oracle CPython ngay trong image: có thể giống brython (248K, agent tự fuzz đến khi khớp).
- [MEDIUM] README: "HPy is no longer actively maintained" (2026-09-05); commit cuối 2026-09-05 vẫn trong 12 tháng (prechecks không loại), nhưng "maintainer sẽ chấp nhận" yếu hơn bình thường; CI upstream chuyển sang chạy tay.
- [LOW] PR mở #494 sửa cùng `hpytype_clear` trong `ctx_type.c` (Python 3.13); image dùng 3.12 nên không ảnh hưởng hành vi.
- [LOW] Tên cờ/hàm do mình chọn (`HPy_TPFLAGS_HAVE_WEAKREF`, `HPyWeakref_NewRef`, `HPyWeakref_GetRef`); description nêu đủ.
- Ước lượng run: 200K–450K (không chắc; dự đoán đã sai 12/12 lần — cần rollout thử).
