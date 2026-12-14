# Support C bit-fields in Go structs (`bits:"N"` field tag)

(Issue viết local, không đăng lên GitHub.)

## Người dùng muốn gì
Gọi thư viện C có struct dùng bit-field (header phần cứng, giao thức mạng, cờ trạng thái) từ Go biên dịch bằng llgo, mà không phải tự viết accessor dịch bit bằng tay. llcppg hiện sinh mảng byte `_xgo_bits_N` kèm accessor (goplus/llcppg #770, #942), nghĩa là compiler chưa có khái niệm bit-field; người dùng muốn viết thẳng field Go và để compiler xếp bit giống clang.

## Ví dụ
```go
type Flags struct {
    Ready uint32 `bits:"1"`
    Mode  uint32 `bits:"3"`
    Delta int32  `bits:"4"`
    _     uint32 `bits:"0"`
    Level uint32 `bits:"6"`
    ID    int32
}
```
C tương ứng: `struct { unsigned ready:1, mode:3; int delta:4; unsigned :0; unsigned level:6; int id; }` → clang x86-64: `sizeof` 12, `offsetof(id)` 8.

- Hiện tại (suy ra từ code, chưa chạy): tag bị bỏ qua, mỗi field chiếm trọn kiểu của nó → `unsafe.Sizeof(Flags{})` 24, `f.Delta = 9` đọc lại 9.
- Mong đợi: kích thước/căn lề/offset như clang; `f.Delta = 9` đọc lại -7; ghi một field không đụng field chung đơn vị; giá trị đúng khi đi qua con trỏ, mảng, literal tĩnh, map, interface, generic, reflect, và khi truyền cho hàm C.

## Vì sao suy ra được
llgo đặt mục tiêu interop C trực tiếp (README "C/C++ interop", `doc/Type-Mapping-between-C-and-Go.md`), đã có int128 (`//llgo:link`), HostLayout, và đang có C union. Bit-field là cấu trúc layout C còn thiếu được ghi rõ trong #2982 ("does not independently provide: ... C unions, bitfields").
