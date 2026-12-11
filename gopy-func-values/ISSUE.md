# Go func values cannot cross into Python (results, fields, vars, containers)

(Issue viết local, không đăng lên GitHub.)

Người dùng bind một package Go có API kiểu "trả về closure" (factory, middleware, handler) bằng gopy. Python chỉ truyền được callable vào tham số func của Go (và Go phải gọi nó trước khi trả về, README:15). Chiều ngược lại không có: hàm trả func bị bỏ qua ("ignoring python incompatible function", `bind/symbols.go:175-177`), field/biến/phần tử kiểu func không được sinh (`symbols.go:131-133, 866, 895, 931`; signature có `go2py: "?"` ở `symbols.go:1104`). Maintainer đã mở #184 và #233 ("should be possible"), `_examples/funcs/test.py:65` còn khối `# TODO: not currently supported`.

```go
func Counter() func() int { n := 0; return func() int { n++; return n } }
var Hook func(int) int
func Keep(f func(int) int) { kept = f }
func CallKept(i int) int   { return kept(i) }
```
```python
c = m.Counter(); c(); print(c())      # mong đợi 2
m.Keep(m.Double()); print(m.CallKept(21))   # mong đợi 42: Go gọi func gốc sau khi Keep trả về
```
Hiện tại (suy ra từ code, chưa chạy): `Counter` không có trong module.

Mong đợi: func Go thành callable Python ở mọi ngữ cảnh, đưa ngược về Go thì là func gốc, nil ↔ None, closure sống theo tham chiếu Python, trên cả 5 backend (`GOPY_BACKEND`).
