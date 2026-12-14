# Viết solution (`solution.patch`)

Bằng chứng: `docs/lessons/2026-12-14-draft-tasks.md` (L, G), `docs/lessons/2026-12-14-rejected-tasks.md`, `docs/CHECKLIST.md` mục 4.

Solution Quality (AI) đọc description như hợp đồng, rồi probe reference ở mọi dạng tương đương, đo hiệu năng và đọc code. Đã có 4 blocker hiệu năng, gopherjs FAIL ≥ 9 vòng liên tiếp (mỗi vòng một nhánh hay cache khác của cùng lời hứa), và llgo/gopy FAIL 3–4 vòng. Một lỗi có repro cụ thể trong ngữ cảnh description nêu sớm muộn cũng bị chặn, dù vòng trước platform chưa báo (4 ca: L identity → SQ4, L NaN → TQ8, G KeepAlive và `funcSupported` → SQ 12-14). Vì vậy **sửa ngay mọi lỗi như vậy khi tự kiểm**, đừng chờ platform.

## Đúng ở mọi dạng và mọi đường

- **Lời hứa đúng ở mọi dạng tương đương**, không chỉ dạng được test: biến thể cú pháp (comprehension nhiều `for`, unpack lồng nhau), mọi loại nguồn giá trị, mọi nhánh song song (theo package như `== "syscall"`, theo OS, reflect, generic, helper compiler và runtime).
- **Một quy tắc cài một lần, mọi đường dùng chung** (compiler + reflect/libffi; mọi backend). Nhánh song song gọi helper với **đúng các tham số** của nhánh chính; nhánh "không chạy tới" vẫn bị đọc và đánh HIGH (gopherjs `cvtDirect`). NaN: compiler đúng, pre-check ở runtime sai (L SQ1).
- **Danh tính tính năng nhất quán với mọi cache và khoá**: cache theo `types.Identical`, chuỗi kiểu, tên symbol, hash cấu trúc. Dùng cờ tường minh (TFlag, marker) thay vì đoán (offset chồng nhau, so tên). Struct ẩn danh cùng field với union bị biên dịch như union (L SQ4); `$indexPtr` cache theo vị trí, không theo kiểu (gopherjs).
- Lời hứa về identity hay kiểu đích phải đúng ở **mọi chỗ tạo hoặc cache object**: grep mọi constructor và cache, rồi probe cả round trip lẫn đổi hai lần cùng một biến.
- Tính thuộc tính trong **ngữ cảnh thật**: phân lớp ABI theo offset thật trong aggregate ngoài cùng, không theo offset 0 (L SQ1#2).
- Chuyển đổi hoặc aliasing giữa kiểu tính năng và kiểu thường cùng underlying (`S(u)`) thì xử lý đúng hoặc từ chối, không đọc rác (L SQ1#3).
- Helper trả thêm thông tin (cờ `exact`, "có thể thiếu", danh sách alternatives) thì **mọi caller** dùng thông tin đó; grep hết (jedi Q4).
- Gộp alternatives giữ cả sự có mặt, không chỉ giá trị. "Không suy ra được" nghĩa là "không khớp", không phải "không có gì".
- Giới hạn kích thước hay độ sâu **fail closed**; chặn vòng lặp bằng tập đã thăm, không bằng giới hạn đệ quy cố định.
- **Không giới hạn nhân tạo hay bỏ qua lặng lẽ** ("only one function signature arg allowed", `funcSupported` bỏ hàm): platform probe tổ hợp tham số và từng backend (G SQ1#1, SQ 12-14#1).
- Tính năng phụ thêm vào để không vỡ test cũ cũng bị soi như phần chính: làm đủ, hoặc giữ đúng hành vi base.
- Không làm thêm skip hay fail ở base (method mới thiếu docstring Example làm `test_docstrings` thêm skip: icalendar).

## Hiệu năng (blocker phổ biến nhất ở SQ)

- **Không làm chậm đường nóng dùng chung cho code không dùng tính năng.** Platform chặn ở khoảng 10% (L SQ2: `t.Equal` làm so sánh hai lần) và chặn khi chi phí mỗi lời gọi tăng 1,17–21 lần hoặc thêm cấp phát heap (G SQ1#2 `reflect.MakeFunc`, SQ2#3 lớp bọc, SQ 12-14#3 finalizer).
- Benchmark trước và sau, trên một chương trình **không** dùng tính năng và một chương trình dùng (lấy lần nhanh nhất, chạy xen kẽ). Ghi số vào `TASK.md`.
- Khi sửa code runtime dùng chung theo một finding, kiểm cả ngữ nghĩa lẫn chi phí cho mọi kiểu khác đi qua cùng nhánh (L SQ1 → SQ2).
- Đường dùng tính năng chậm hơn thì chỉ là non-blocking; vẫn tránh nếu có cách rẻ.

## Đồng thời, FFI, thoát tiến trình

- `runtime.LockOSThread()` quanh lấy GIL; `defer runtime.KeepAlive(x)`, không đặt trước lời gọi; không resolve lười dưới một khoá mà callback GC cũng cần; finalizer không lấy GIL; dùng đúng độ rộng số nguyên C (`PyLong_FromLongLong`, không `"k"`) (G SQ1–SQ 12-14).
- Thoát an toàn khi còn thread đang gọi (G R4: nanobind abort lúc thoát, chỉ lộ khi chạy song song với user thường).
- **Không in gì ra stderr lúc tắt** (`__del__` lúc tắt interpreter: bind sẵn hàm qua default arg), vì test so stdout+stderr (G SQ3).

## Gọn và sạch

Non-blocking nhưng xuất hiện ở mọi vòng SQ:
- không helper trùng, không chép fallback, không biến, field hay comment chết;
- không tính trước một early return thứ chỉ dùng sau nó, không bỏ giá trị trả về (đổi thành hàm không trả);
- hằng vào khối const, không hằng chờ cứng (1 ms × 1000);
- không tra cùng một thứ hai lần, không duyệt toàn bộ AST khi lọc trước được;
- tránh dựa vào chi tiết nội bộ runtime (`unsafe` đọc data word của interface) nếu có cách khác (G, 5 lượt liên tiếp);
- code khó đọc thì comment giải thích biểu diễn ngay chỗ đó, vì SQ từng báo nhầm do hiểu sai (gopherjs R12);
- doc trong solution không định nghĩa quy tắc mà hidden test dựa vào nhưng description không nêu (L R26);
- không sửa toàn cục cho tính năng cục bộ: gate trên đường mới. Thêm node hay field mới thì rà mọi chỗ duyệt cây;
- lint sạch, không comment chỉ kể lại code.

## Build

- **Sau mọi lần sửa, build và vet trong image** trước khi lưu version (L R32: import thừa sau khi xoá code, gofmt trên Windows không bắt, bản hỏng đã bị push).
- Build patch từ mọi thư mục đã sửa; test chính file patch trên worktree sạch ở cả `base` và `new`.
- Lưu mọi patch, probe và script trong thư mục task (scratchpad bị xoá).
