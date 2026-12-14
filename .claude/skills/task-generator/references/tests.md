# Test (`test.patch` + `test.sh`)

Ghi chú theo ngôn ngữ: `languages.md`.

## Thiết kế: ma trận đường × trục

Trước khi viết test, ghi vào `TASK.md` hai danh sách:
- **Đường**: mọi nơi trong repo xử lý khái niệm mới bằng code riêng, ví dụ compiler, so sánh và hash lúc chạy, reflection, cầu FFI/ABI, khởi tạo tĩnh, cấp phát theo metadata kiểu, từng backend.
- **Trục**: mọi chiều mà một bản cài đặt có thể làm đúng một phần, ví dụ kiểu thành phần, độ rộng và căn lề, vị trí trong aggregate, mọi dạng cú pháp khai báo, kiểu ở package khác, mọi nguồn giá trị (literal, biến, giá trị có điều kiện, không suy ra được), vòng đời và đồng thời (giải phóng, gọi từ thread khác, thoát tiến trình sạch), tổ hợp tham số.

Mỗi ô (đường × trục) mà description bao phủ phải có test, hoặc ghi lý do loại. Phủ cả lớp, không phủ từng ô lẻ. Quy tắc hai chiều, và quy tắc về nil, rỗng hay thiếu, thì test cả hai chiều.

## Mutant

- Với mỗi ô, viết lối tắt "một solution bỏ ô này vẫn qua mọi test", cài nó vào solution trong container, rồi chạy: phải có test mới fail vì đúng lý do (không phải nhờ may).
- Mảnh solution nào không có test ép thì thêm test (nếu description hứa) hoặc bỏ mảnh đó khỏi solution.
- Mỗi test phải fail với ít nhất một lời giải thiếu hợp lý.
- Mutant vi phạm điều description nói thẳng thì phải bị bắt; mutant chỉ vi phạm điều description không nói thì không cần.

## Công bằng

- Mỗi assertion truy về một câu của description. Không assert thông báo lỗi chính xác hay kiểu exception, không assert hành vi của input hay target mà description không nêu.
- Không thêm test chỉ để chứng minh reference sửa một lỗi mà description không nói: sửa solution, không thêm test.
- Kỳ vọng lấy từ oracle ngoài chạy trong image khi có thể, không hardcode output của reference. Mỗi file test một ngữ cảnh.
- Không đo thời gian trong test.

## Test có sẵn

- Không sửa test có sẵn. Nếu hành vi cũ bị đảo có chủ đích thì sửa tối thiểu và ghi lý do.
- Test chạy ở mode base không được đổi kỳ vọng sang hành vi mới: kỳ vọng mới đặt ở test mới chạy ở mode new, và loại ca cũ khỏi base.

## `test.sh`

- Hai mode `base` / `new`. Chuẩn hoá `--output_path` thành đường dẫn tuyệt đối trước mọi `cd`. Xuất JUnit.
- Không cờ fail-fast, không nuốt lỗi (`|| true`, bỏ qua lỗi liệt kê test), chỉ dùng flag hợp lệ.
- Không cài hay tải gì. Build tool đã sửa ở mode new thì được.
- Mode `100755` trong header của patch.
- Base và new chạy hai tập tách rời: mọi wildcard ở base (`./...`, `pytest .`) loại thư mục test mới, kèm comment giải thích.
- Mỗi `package + tên test` xuất hiện một lần trong JUnit; mỗi test thuộc đúng một runner.
- Package mới không biên dịch được ở base thì báo fail dưới đúng tên test, không tạo testcase tên lạ. Bỏ phần thay đổi theo lần chạy (identity hash) khỏi tên test.
- Test làm crash cả binary ở base thì đặt cuối, hoặc bọc để vẫn báo fail.
- Mọi test mới fail ở base vì đúng lý do; test "không hồi quy" trong tập new phải có phần positive.
- Chạy được với `--network none`, user thường, `ulimit -s unlimited`; test cần mạng hay quyền root thì skip ở base.
- JUnit giữ đủ chẩn đoán (got/want trong `<failure>`); tool phụ phải có trong image, không chỉ trên máy mình.

## Tên và vị trí

- File test mới có hash ngẫu nhiên ngay trong **tên file** (`openssl rand -hex 3`), không chỉ ở thư mục.
- Harness và fixture nằm ở chỗ runner thấy được; fixture lớn không phải test thì có comment.

## Code test

- Bảng test có cột kỳ vọng riêng, không suy kỳ vọng từ nhãn.
- Helper dùng chung đặt một chỗ; hằng lạ có lý do; comment không trỏ tới tên không tồn tại.
- Kiểm hành vi quan sát được, không gọi hàm nội bộ.
- Tiến trình con có deadline; không chờ theo thời gian thực, không để goroutine hay thread chạy mãi.
- Thông báo lỗi in cả giá trị nhận được lẫn giá trị mong đợi.
