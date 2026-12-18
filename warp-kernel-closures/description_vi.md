Thêm hỗ trợ cho biểu thức `lambda` và hàm `def` lồng viết ngay trong thân một `@wp.kernel` hoặc `@wp.func`. Ví dụ, trong một kernel có `s = p[0]` và `b = p[1]`, người dùng viết `f = lambda v: v * s + b` rồi gọi `f(x[i])` nhiều lần, hoặc viết một `def` lồng có `if` và `return` sớm để kẹp giá trị.

Hàm lồng là một closure giống như trong Python. Nó đọc được tham số và biến cục bộ của hàm bao quanh, và đọc giá trị của chúng tại thời điểm gọi chứ không phải lúc định nghĩa, kể cả khi biến đó được gán lại trong vòng lặp. Tham số, biến cục bộ và lệnh `return` của hàm lồng chỉ thuộc về hàm lồng. Tham số của hàm lồng không cần chú thích kiểu, kiểu lấy theo đối số lúc gọi, nên cùng một hàm lồng gọi được với số, vector, ma trận hay struct, và trả về được các kiểu đó.

Hàm lồng dùng được ở những chỗ nhận một `@wp.func`: gọi trực tiếp, truyền làm đối số cho một `@wp.func` khác có tham số kiểu hàm, và truyền cho `wp.tile_map`. Khi lấy đạo hàm bằng `wp.Tape`, gradient đi qua lời gọi hàm lồng về cả đối số lẫn các biến mà nó bắt được. Hai kernel chỉ khác nhau ở thân hàm lồng, hoặc ở giá trị mà hàm lồng lấy từ phạm vi Python bên ngoài, phải cho kết quả của riêng từng kernel.

Kết quả của kernel phải giống như khi chạy cùng đoạn code đó bằng Python thuần với numpy, và gradient phải khớp với đạo hàm tính bằng sai phân hữu hạn.
