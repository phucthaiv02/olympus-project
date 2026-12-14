# Solution (`solution.patch`)

Solution Quality đọc description như hợp đồng, probe reference ở mọi dạng tương đương, đo hiệu năng và đọc code. Mọi lỗi có repro cụ thể trong ngữ cảnh mà description nêu thì sửa ngay, đừng chờ platform báo.

## Đúng ở mọi dạng

- Lời hứa đúng ở mọi dạng tương đương: biến thể cú pháp, mọi nguồn giá trị, mọi nhánh song song (theo package, OS, reflection, generic, compiler và runtime).
- Một quy tắc cài một lần, mọi đường dùng chung, và nhánh song song gọi helper với đúng tham số của nhánh chính. Nhánh "không chạy tới" vẫn bị đọc như code thật.
- Danh tính của tính năng nhất quán với mọi cache và khoá (theo identity kiểu, chuỗi kiểu, tên symbol, hash). Dùng cờ tường minh, không đoán từ cấu trúc.
- Lời hứa về identity hay kiểu đích đúng ở mọi chỗ tạo hoặc cache object: grep mọi constructor và cache.
- Thuộc tính tính trong ngữ cảnh thật (offset thật trong aggregate ngoài cùng, không phải offset 0).
- Chuyển đổi hay aliasing giữa kiểu tính năng và kiểu thường thì xử lý đúng hoặc từ chối, không đọc rác.
- Helper trả thêm thông tin (cờ, alternatives) thì mọi caller dùng thông tin đó.
- Gộp alternatives giữ cả sự có mặt. "Không suy ra được" nghĩa là "không khớp".
- Giới hạn kích thước hay độ sâu fail closed; chặn vòng lặp bằng tập đã thăm.
- Không giới hạn nhân tạo hay bỏ qua lặng lẽ (số tham số, backend).
- Tính năng phụ thêm vào để giữ test cũ xanh: làm đủ, hoặc giữ hành vi base.
- Không làm thêm skip hay fail ở base.

## Hiệu năng

- Không làm chậm đường nóng dùng chung cho code không dùng tính năng (ngưỡng khoảng 10%), không thêm cấp phát cho mỗi lời gọi.
- Benchmark trước và sau, trên một chương trình không dùng tính năng và một chương trình dùng (chạy xen kẽ, lấy lần nhanh nhất). Ghi số vào `TASK.md`.
- Sửa code runtime dùng chung thì kiểm cả ngữ nghĩa lẫn chi phí cho mọi kiểu khác đi qua cùng nhánh.

## Đồng thời, FFI, thoát

- Giữ thread OS khi cầm khoá của runtime ngoài; giữ object sống tới hết lời gọi FFI; không lấy khoá trong finalizer hay callback GC khi khoá đó có thể đang bị giữ; đúng độ rộng kiểu số qua biên FFI.
- Thoát an toàn khi còn thread đang gọi; không in gì ra stderr lúc tắt.

## Gọn

- Không helper trùng, không code, biến hay comment chết, không chép fallback.
- Không tính trước early return thứ chỉ dùng sau nó; không bỏ giá trị trả về.
- Không hằng chờ cứng, không tra cùng một thứ hai lần, không duyệt toàn bộ khi lọc trước được.
- Tránh dựa vào chi tiết nội bộ của runtime khi có cách khác.
- Code khó đọc thì comment giải thích biểu diễn; không comment chỉ kể lại code.
- Doc trong solution không định nghĩa quy tắc mà test dựa vào nhưng description không nêu.
- Gate thay đổi trên đường mới, không sửa toàn cục. Thêm node hay field thì rà mọi chỗ duyệt cây.

## Build

- Sau mọi lần sửa: build, vet và lint trong image trước khi lưu version.
- Patch gồm mọi thư mục đã sửa; test chính file patch trên worktree sạch ở cả `base` và `new`.
- Lưu patch, probe và script trong thư mục task.
