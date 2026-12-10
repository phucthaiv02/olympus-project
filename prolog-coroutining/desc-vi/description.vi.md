Thêm `freeze/2`, `frozen/2` và `dif/2` vào trình thông dịch. Chẳng hạn `freeze(X, write(woke)), X = 1.` phải in `woke` rồi thành công.

Tôi cần `freeze(Var, Goal)` hoãn Goal cho đến khi Var được gắn với một term không phải biến, và gọi Goal ngay nếu Var đã là term không phải biến. Trong lúc chờ, Var vẫn là biến. Goal chạy ngay sau phép hợp nhất đã gắn Var, trước mục tiêu kế tiếp. Điều này đúng khi phép hợp nhất đến từ `=/2`, từ đầu mệnh đề của một vị từ người dùng kể cả fact, hoặc bên trong `\+`, `call/N`, `catch/3` và `findall/3`. Ví dụ với fact `p(1).`, câu `freeze(X, write(w)), p(X), write(after).` in `wafter`.

Các goal hoãn trên cùng một biến chạy theo thứ tự đã thêm. Khi hai biến đang có goal hoãn được hợp nhất với nhau thì chưa goal nào chạy, và chúng chạy khi biến chung được gắn. Nếu goal được đánh thức thất bại thì phép gắn biến thất bại. Nếu nó ném ngoại lệ thì ngoại lệ lan ra từ chính phép gắn biến đó. Quay lui hoàn tác phép gắn biến và cả các `freeze/2` đã thêm sau điểm lựa chọn.

`frozen(Term, Goal)` cho Goal là phép hội của các `freeze(V, G)`, mỗi cái ứng với một goal G còn hoãn bởi `freeze/2` trên biến V của Term. Biến lấy theo thứ tự của `term_variables/2` và goal theo thứ tự đã thêm. Nếu không có goal nào thì Goal là `true`.

`dif(A, B)` thất bại ngay nếu `A == B`, và thành công vĩnh viễn nếu A và B không thể hợp nhất. Trong các trường hợp còn lại nó thành công, nhưng được kiểm tra lại mỗi khi một biến trong A hoặc B được gắn, hoặc hai biến trong chúng được hợp nhất, và thất bại khi A và B trở nên đồng nhất. Ví dụ `dif(X, Y), X = Y` thất bại còn `dif(X, a), X = b` thành công.

`copy_term/2` sao chép các goal hoãn sang biến mới, để biến gốc và biến sao chép đánh thức độc lập với nhau.
