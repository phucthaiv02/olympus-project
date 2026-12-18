# panic/recover in GopherJS doesn't follow the rules gc applies

(Issue viết cục bộ cho task này; không đăng lên GitHub.)

Tôi có một job runner build cho cả Go native và GopherJS. Mỗi job chạy dưới một
`defer` có `recover()`: handler ghi log rồi chạy job tiếp. Một số job dùng
method của một kiểu giá trị làm handler (`defer h.Recover()` với `h` là interface),
một số handler tự panic lại khi gặp lỗi nặng, và handler ghi log (block trên I/O).
Log của hai bản build được so với nhau trong CI. Với GopherJS, có job bị panic
thoát ra ngoài dù gc chặn được, có job lại bị chặn dù gc không chặn, và có lúc
chương trình crash bằng lỗi JavaScript.

## Ví dụ (GopherJS @ c70ca09, chạy trong image; gc = `go run`, Go 1.21.13)

```go
type T struct{ name string }
func (t T) Rec() { fmt.Println(t.name, "recovered:", recover()) }
type I interface{ Rec() }

func f() {
	var i I = T{"iv"}
	defer i.Rec()   // gc: recovered: b
	panic("b")      // GopherJS: recovered: <nil>, panic thoát khỏi f
}
```

Đã chạy (`probes/rc_*`, mỗi chương trình một ngữ cảnh, so với `go run`):

| Ngữ cảnh | gc | GopherJS |
|---|---|---|
| `defer i.Rec()`, receiver giá trị qua interface | recover được | nil, panic thoát |
| method promote từ field nhúng giá trị, gọi qua interface | recover được | nil |
| method của kiểu generic qua interface | recover được | nil |
| method value lấy từ interface, `f := i.Rec; defer f()` | recover được | nil |
| method expression `defer T.Rec(T{})` | recover được | nil |
| hàm tạo bằng `reflect.MakeFunc` rồi defer | recover được | nil, sau đó crash `Cannot read properties of undefined` |
| `defer recover()` | không chặn | chặn (issue #1127) |
| deferred panic thay panic cũ, recover panic mới | chạy tiếp bình thường | panic cũ vẫn thoát (issue #1126) |
| ba panic nối tiếp | chạy tiếp | panic thoát, crash `Error: first` |
| `defer reflect.ValueOf(f).Call(nil)` | không chặn | không chặn (đã giống) |
| method con trỏ, method expression con trỏ, field nhúng con trỏ, Goexit, `panic(nil)`, hàm deferred block, panic trong handler | như nhau | như nhau |

## Mong đợi

`recover()` theo đúng spec của Go ("recover was not called directly by a deferred
function" thì trả về nil), với mọi cách viết lời gọi deferred; panic mới trong
hàm deferred thay thế panic cũ; chương trình in giống `go run`. Spec và test của
gc (`test/recover*.go` trong GOROOT) đều quy định hành vi này; GopherJS nói
trong `doc/compatibility.md` là tuân thủ đầy đủ spec, chỉ có vài khác biệt được
liệt kê (không có mục nào về recover).
