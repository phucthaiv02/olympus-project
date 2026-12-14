Hãy sửa GopherJS để lỗi lúc chạy (run-time panic) của chương trình giống với khi build bằng toolchain Go chuẩn. Chương trình của tôi dùng `recover()` để biến các lỗi này thành giá trị `error`, ghi log thông báo lỗi rồi tiếp tục chạy. Ví dụ, với `s := "abc"` và `i := 5`, biểu thức `s[i]` phải panic ngay tại đó.

Khi một thao tác gây ra lỗi lúc chạy theo spec của Go, chương trình phải panic tại đúng thao tác đó. Giá trị mà `recover()` trả về phải thoả mãn `runtime.Error`. Chuỗi `Error()` của nó phải giống hệt chuỗi mà cùng chương trình đó cho ra khi chạy bằng `go run`.

Tôi cần điều này khi đọc, ghi hoặc lấy địa chỉ phần tử của string, mảng, con trỏ tới mảng hay slice bằng chỉ số nằm ngoài phạm vi, kể cả chỉ số âm và chỉ số có kiểu 64-bit. Tôi cũng cần nó khi cắt string, mảng hay slice, kể cả biểu thức cắt ba chỉ số. Tôi cũng cần nó khi chuyển slice sang mảng hoặc sang con trỏ tới mảng. Phép dịch bit với số lượng dịch âm cũng vậy, trên số nguyên 32-bit lẫn 64-bit.

Với map, điều này áp dụng khi ghi vào một map nil, và khi dùng một giá trị không hash được làm key của map có key kiểu interface. Với channel, nó áp dụng khi đóng một channel nil hoặc một channel đã đóng, và khi gửi vào một channel đã đóng, kể cả trong `select`. Nó cũng áp dụng cho type assertion thất bại, và cho việc gọi method hoặc lấy method value từ một interface nil. Mọi lỗi kể trên cũng phải như vậy khi xảy ra bên trong một hàm generic.

Sau khi `recover()`, phần còn lại của chương trình phải in ra đúng như khi chạy bằng `go run`.
