Hãy cho extension method dùng được tham số tùy chọn và đối số có tên, giống như method thường của manifold-params.

Một extension method (tham số đầu có `@This`, hoặc `@ThisClass` với extension tĩnh) có thể khai báo giá trị mặc định cho các tham số đứng sau receiver. Ví dụ, trong class `FooExt` có `@Extension`, ta khai báo `public static String test(@This Foo foo, String bar = "", String foobar)`. Khi đó cả `new Foo().test(foobar: "x")` lẫn `new Foo().test(bar: "b", foobar: "x")` phải compile và chạy đúng như khi gọi `FooExt.test(foo, "", "x")` và `FooExt.test(foo, "b", "x")`.

Người gọi có thể bỏ bất kỳ tham số tùy chọn nào. Đối số có tên được viết theo thứ tự bất kỳ, và có thể đứng sau các đối số theo vị trí. Khi chỉ dùng đối số theo vị trí, đối số được gán vào tham số giống hệt như với một method thường có cùng danh sách tham số (không tính receiver). Điều này cũng đúng với extension method generic, method trả về `void` và tham số kiểu nguyên thủy.

Giá trị mặc định được tính lúc gọi và có thể dùng receiver cũng như các tham số đứng trước nó, ví dụ `String text = foo.getName(), int width = text.length()`. Biểu thức receiver chỉ được tính đúng một lần ở mỗi lời gọi.

Tất cả những điều trên phải hoạt động khi class extension được compile cùng module với code gọi, và cả khi nó đã được compile sẵn trong một module khác rồi dùng qua jar.

Lời gọi sai phải báo lỗi compile tại đúng lời gọi đó, như với method thường: tên tham số không tồn tại, thiếu tham số bắt buộc, đối số theo vị trí đứng sau đối số có tên, hoặc đối số sai kiểu.
