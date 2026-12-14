Hãy cho `grep.Replace` viết lại cả những match nằm bên trong một match khác, từ trong ra ngoài, thay vì chỉ viết lại match ngoài cùng.

Ví dụ với Rust, pattern `$E.unwrap()` và template `$E?` trên `a.unwrap().unwrap()` phải cho ra `a??`. Với Go, pattern `$E.Unwrap()` và template `must($E)` trên `f(a.Unwrap(), b.Unwrap()).Unwrap()` phải cho ra `must(f(must(a), must(b)))`. Khi lồng ba hay bốn cấp, kết quả cũng phải đúng theo cách đó.

Khi template của một match dùng `$E`, nó nhận code của `$E` sau khi mọi match nằm trong đó đã được viết lại. Nếu template dùng một metavariable hai lần thì cả hai chỗ đều nhận bản đã viết lại. Ví dụ `$E.Twice()` với template `pair($E, $E)` trên `a.Twice().Twice()` cho ra `pair(pair(a, a), pair(a, a))`. Code do template sinh ra không được đem đi tìm match thêm lần nữa. Vì vậy template `$E.Unwrap().Unwrap()` trên `a.Unwrap()` chỉ cho ra `a.Unwrap().Unwrap()`.

Trong `Edits` của kết quả, mỗi match ngoài cùng đã được viết lại ứng với đúng một edit. Các edit không chồng lên nhau, và `ApplyEdits` với các edit đó cho ra code cuối cùng. `Diagnostics` không có mục nào cho các match lồng nhau. Việc kiểm tra lỗi parse mới được làm trên code cuối cùng đó.

`RunQuery` với `replace { ... }` cũng làm như vậy. Điều kiện `where { ... }` được xét trên code gốc của từng match. Match không qua `where` thì không được viết lại, nhưng các match nằm bên trong nó vẫn được viết lại nếu chúng qua. Ví dụ với `where { not matches($E, "^b$") }` và `must($E)`, code `f(b.Unwrap(), c.Unwrap()).Unwrap()` được đổi thành `must(f(b.Unwrap(), must(c)))`. Lệnh `gotreesitter grep -r` cũng viết lại theo cùng quy tắc.
