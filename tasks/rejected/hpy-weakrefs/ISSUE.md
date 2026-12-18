# Weak references to objects of HPy types (and a weakref API)

(Issue tự viết, chỉ lưu local, không đăng lên GitHub.)

## Người dùng muốn làm gì

Tôi đang port một extension C (một cache/registry) sang HPy. Bản C API cũ khai báo `tp_weaklistoffset` cho kiểu của nó, để người dùng Python giữ `weakref.ref(obj)` hay đặt đối tượng vào `weakref.WeakValueDictionary`; bản thân extension cũng giữ `PyWeakref_NewRef(obj, callback)` tới các đối tượng Python khác và đọc lại bằng `PyWeakref_GetObject`.

Với HPy thì không làm được:

- kiểu tạo bằng `HPyType_FromSpec` không có cách nào khai báo hỗ trợ weak reference (HPy giấu layout của đối tượng, `HPyType_Spec.flags` chỉ có `HPy_TPFLAGS_DEFAULT`, `HPy_TPFLAGS_BASETYPE`, `HPy_TPFLAGS_HAVE_GC`);
- `hpy/tools/autogen/public_api.h` không có hàm nào cho weak reference, nên extension universal không tạo hay đọc được weakref.

## Ví dụ nhỏ

```c
static HPyType_Spec Node_spec = {
    .name = "mymod.Node",
    .basicsize = sizeof(NodeObject),
    .flags = HPy_TPFLAGS_DEFAULT | HPy_TPFLAGS_HAVE_WEAKREF,
    .defines = Node_defines,
};
```

```python
import weakref, gc
n = mymod.Node()
r = weakref.ref(n, lambda ref: print("dead"))
assert r() is n
del n; gc.collect()       # in ra "dead"
assert r() is None
```

Hiện tại: không có cờ `HPy_TPFLAGS_HAVE_WEAKREF`; bỏ cờ đi thì `weakref.ref(n)` báo `TypeError: cannot create weak reference to 'mymod.Node' object`.

Mong đợi: như một class Python bình thường hoặc một kiểu C API có `tp_weaklistoffset`: `ref`, `proxy`, `WeakValueDictionary`, `finalize` dùng được; callback chạy đúng một lần khi đối tượng chết (kể cả khi GC thu một chu trình); kiểu con kế thừa hỗ trợ đó. Từ C: `HPyWeakref_NewRef(ctx, obj, callback)` và `HPyWeakref_GetRef(ctx, ref)` chạy ở mọi ABI (CPython, universal, debug, trace).

## Vì sao hợp với HPy

- HPy là C API thay cho C API của CPython; mục "Direct C API to HPy mappings" của porting guide (`docs/porting-guide.rst`) không có hàm `PyWeakref_*` nào, và cả repo không có chỗ nào nhắc tới weak reference (grep `weak` chỉ ra `tp->tp_weaklist = NULL` trong `ctx_type.c`), dù đây là tính năng cơ bản của `PyTypeObject` và của C API.
- HPy giấu layout đối tượng, nên người dùng không tự đặt được con trỏ weaklist như `tp_weaklistoffset` (với kiểu pure HPy, struct của người dùng nằm sau header do runtime quyết định, và ở universal ABI không có `PyObject *`). HPy đã giải bài tương tự cho vectorcall: `HPy_tp_call` khiến runtime tự thêm một field ẩn (porting guide, mục "Calling Protocol → Limitations"). Weak reference cần runtime lo tương tự.
- Mọi hàm API mới của HPy đi qua `public_api.h` và có bản cài đặt cho CPython ABI, universal, debug và trace; đối tượng được trả về là handle mới, theo nguyên tắc không dùng tham chiếu mượn của HPy.
