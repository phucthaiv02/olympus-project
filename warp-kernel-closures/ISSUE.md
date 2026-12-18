# Support `lambda` expressions and nested `def` functions inside Warp kernels and user functions

(Issue viết local, không đăng lên GitHub.)

## Người dùng muốn gì
Viết kernel gọn hơn bằng các hàm phụ nhỏ định nghĩa ngay trong thân `@wp.kernel` / `@wp.func`, bắt tham số và biến cục bộ của hàm bao quanh, như closure trong Python: một `lambda` làm phép biến đổi phần tử dùng lại nhiều lần trong kernel, một `def` lồng làm bước tính toán có `return` sớm, truyền một phép toán nhỏ cho `wp.tile_map` hay cho một `@wp.func` nhận tham số hàm mà không phải khai báo một `@wp.func` toàn cục rồi truyền mọi giá trị bắt được bằng tay. Và vẫn lấy gradient qua kernel bằng `wp.Tape`.

## Ví dụ
```python
@wp.kernel
def k(x: wp.array(dtype=float), p: wp.array(dtype=float), y: wp.array(dtype=float)):
    i = wp.tid()
    s = p[0]
    b = p[1]
    f = lambda v: v * s + b

    def clamp_pos(v: float):
        if v < 0.0:
            return 0.0
        return v

    acc = float(0.0)
    for j in range(3):
        b = b + 1.0          # late binding: f thấy b mới ở mỗi vòng, như CPython
        acc += f(x[i])
    y[i] = clamp_pos(acc)
```
- Hiện tại (suy ra từ code, chưa chạy): `lambda` → lỗi codegen "Construct `ast.Lambda` not supported" (`node_visitors` không có `ast.Lambda`); `def` lồng bị `emit_FunctionDef` eval thân tại chỗ định nghĩa (không tạo hàm, `return` trong thân thoát kernel) → kết quả sai hoặc lỗi, không thông báo rõ.
- Mong đợi: cùng kết quả với chạy thân kernel bằng Python thuần + numpy cho từng `i`; `tape.backward()` cho gradient theo `x` và `p` khớp sai phân hữu hạn (gradient chảy qua `s`, `b` bị bắt).

## Vì sao suy ra được
Kernel Warp viết bằng cú pháp Python và đã hỗ trợ closure ở tầng Python (kernel/func định nghĩa trong closure, closure constants), lambda của host cho `wp.map` (`create_warp_function`), và tham số `wp.Function` cho `@wp.func` (đặc hoá lúc compile, không cần con trỏ hàm). Lambda / `def` lồng trong thân kernel là phần còn thiếu của cùng mô hình: danh tính hàm vẫn tĩnh lúc compile, chỉ môi trường bắt được là giá trị lúc chạy, nên không mâu thuẫn với lý do "dynamic language features" trong `docs/user_guide/limitations.rst`.
