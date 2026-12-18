# long double in a header makes the generated package unbuildable

(Issue tự viết, chỉ lưu local, không đăng lên GitHub.)

## Người dùng muốn làm gì

Tôi sinh binding cho một thư viện số học C. Thư viện có vài hàm và struct dùng `long double` (tham số, giá trị trả về, field trong struct cấu hình, một callback nhận `long double`). `translator/type_mapping.go` đã ánh xạ `long double` sang `float64` (`// long double -> float64`), nên tôi chờ đợi binding dùng `float64` ở phía Go.

## Ví dụ nhỏ

```c
// demo.h
typedef long double real_t;
typedef struct { int n; long double x; long double arr[3]; real_t r; } ld_t;
typedef long double (*ld_cb)(long double x, ld_t *p);
long double ld_half(long double x);
ld_t ld_make(long double x);
void ld_scale(long double *xs, int n, long double k);
long double ld_call(ld_cb cb, long double x);
```

```yaml
TRANSLATOR:
  Rules:
    global:
      - {action: accept, from: "^ld|^real"}
      - {transform: export}
    post-global:
      - {load: snakecase}
```

Hiện tại: `c-for-go` sinh ra `type RealT float64`, `LdT` với field `X float64`, `func LdHalf(X float64) float64`… nhưng `go build` của package sinh ra hỏng ngay:

```
cgo: demo/cgo_helpers.go:190:20: unexpected: 16-byte float type - long double
```

cgo không biểu diễn được `long double` (kể cả struct chứa nó: `C.ld_t` cũng không dùng được), nên mọi chỗ trong code sinh ra nhắc tới `C.longdouble` hay tới struct chứa `long double` đều làm hỏng cả package, kể cả các hàm không liên quan.

Mong đợi: package build được; `LdHalf(3)` trả `1.5`; `LdMake(2)` trả struct có `X == 2`, `Arr == [0 2 4]`; `LdScale(xs, 3, 10)` nhân từng phần tử của slice Go và Go thấy giá trị mới sau lời gọi; callback Go truyền cho `LdCall` nhận đúng `x` và struct mà C đưa, và giá trị nó trả về tới được C.

## Vì sao hành vi mong đợi suy ra được

- `type_mapping.go` đã quyết định `long double -> float64`; PR #156 (`_Float128`, `_Float64x`…) và #148 (`__int128`) cho thấy dự án muốn các kiểu này qua được parser; bước sinh code là phần còn thiếu.
- C quy định chuyển đổi giữa `double` và `long double` (C11 6.3.1.5); `gcc` trên cùng máy là oracle cho giá trị, kích thước và vị trí field.
- Cách dự án đã làm cho các kiểu phải chuyển biểu diễn (`const char*` ↔ `string`, struct ↔ struct Go qua `PassRef`/`Deref`): giá trị phải nguyên vẹn ở mọi chỗ kiểu đó xuất hiện (tham số, kết quả, field, mảng, con trỏ, callback).
