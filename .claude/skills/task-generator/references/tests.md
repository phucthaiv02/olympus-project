# Viết test (`test.patch` + `test.sh`)

Bằng chứng: `docs/lessons/2026-12-14-draft-tasks.md` (L, G), `docs/lessons/2026-12-14-rejected-tasks.md`, `docs/CHECKLIST.md` mục 3. Ghi chú theo ngôn ngữ: `languages.md`.

Test bị chấm bởi Verify Tests/Solution/Flakiness (máy), Test Quality (AI: "A solution that <lối tắt> passes every test, yet <hành vi sai>") và Trial QA (AI so run với description). Test Quality của llgo-c-union cần 6 vòng vì mỗi vòng chỉ vá đúng một ô bị báo. Những vòng phủ cả lớp một lần thì không bị báo lại lớp đó (L TQ1–TQ9). Vì vậy test phải được **thiết kế theo ma trận ngay từ đầu**.

## 1. Thiết kế: ma trận đường × trục

Trước khi viết dòng test đầu tiên, ghi vào `TASK.md` hai danh sách:
- **Đường cài đặt riêng**: mọi nơi trong repo xử lý khái niệm mới bằng code riêng. Ví dụ: compiler/codegen, so sánh và hash lúc chạy, reflect, cầu FFI/C ABI (libffi), static init/literal cấp package, cấp phát theo metadata kiểu (GC: `reflect.New`, `MakeSlice`, `Append`, `MakeMap`, `[]any`), mỗi backend (G: capi, cffi, pybind11, nanobind).
- **Trục thuộc tính**: kiểu member, độ rộng số nguyên 1/2/4/8, căn lề 1/2/4/8 và kích thước lẻ, vị trí trong aggregate (offset lẻ, vắt biên 8 byte), lớp ABI (toàn float, trộn), mọi dạng cú pháp khai báo (`T`, `*T`, `pkg.T`, `*pkg.T`, `G[T]`, đứng đầu hay cuối), kiểu đặt tên ở package khác, mọi nguồn giá trị (literal, biến chứa literal, annotation độ dài cố định hay không biết, giá trị có điều kiện, không suy ra được).

Mỗi ô (đường × trục) mà description bao phủ phải có test, hoặc được loại ra bằng lý do ghi trong `TASK.md`. Mỗi lần TQ báo một ô, phủ luôn cả lớp đó (L R11, R14, R20).

Thêm vào ma trận các trục mà platform đã bắt:
- **vòng đời và đồng thời**: giải phóng khi phía kia bỏ (đếm handle hoặc weakref trước và sau), callable gọi từ goroutine hay thread khác không treo, nhiều thread cùng lúc, tiến trình thoát sạch (exit 0, stderr rỗng) (G TQ1, TQ2);
- **tổ hợp tham số**: hai tham số cùng loại tính năng, tính năng ở cả tham số lẫn giá trị trả về (G SQ1);
- **so sánh lúc chạy**: struct chứa tính năng cạnh field không phải "regular memory" (string, float, interface) qua `map[K]`, `any ==`, `map[any]`, mảng (L TQ8);
- **hai chiều**: quy tắc "hoặc ngược lại" và nil/rỗng/thiếu phải test cả hai chiều; quy tắc unpack, spread hay đệ quy cần input trộn loại.

## 2. Mutant cho từng ô

Với mỗi ô, viết ra lối tắt cụ thể theo đúng câu của Test Quality: "A solution that <bỏ ô này> passes every test". Cài lối tắt đó (sửa tạm solution trong container), rồi chạy lại: phải có test mới fail. Bắt "tình cờ" (nhờ padding, nhờ thứ tự) thì không tính (L R12–R15, R20). Mảnh solution nào không có test ép thì thêm test (nếu description hứa) hoặc bỏ khỏi solution (llgo-trimpath, fastjsonschema).

Mutant chỉ vi phạm điều description không nói thì không cần bắt. Mutant vi phạm điều description nói thẳng thì **không được hạ hạng**, kể cả khi platform từng bỏ qua ô đó: L TQ8 bị chặn sau khi review local đã nêu 3 lần rồi tự hạ.

Kiểm thêm: mỗi test phải fail với **ít nhất một** lời giải thiếu hợp lý. Test chỉ dùng trường hợp dễ (union lớp INTEGER) pass ở 8/8 run không làm tính năng (L R21).

## 3. Công bằng

- Mỗi assertion truy về một câu của description (`description.md`, mục "Hai chiều"). Không assert lỗi chính xác, kiểu exception hay thông báo nếu description không nói; không assert formatter idempotent; không qua nguồn mà description không liệt kê.
- Không test ngữ cảnh hay target mà description không nêu (ARM IR, conversion: L R26), và cẩn trọng với ca quá ngách.
- **Không thêm test chỉ để chứng minh reference đã sửa một bug** mà description không nói (jedi D: 0/23; gopherjs Swapper, AddressOfDeref). Sửa solution, không thêm test.
- So với **oracle ngoài** (clang, gc, CPython) chạy trong image, mỗi file một ngữ cảnh; không hardcode output lấy từ reference (int128 `_wrap/ref.c`).
- Không đo thời gian trong test (flaky); lỗi hiệu năng chỉ sửa ở solution (L SQ2).

## 4. Test có sẵn

- Không sửa test có sẵn của repo. Nếu hành vi cũ bị đảo có chủ đích: sửa tối thiểu, giữ các assertion khác, ghi lý do (precheck WARN `no_irrelevant_changes`; icalendar xoá một assertion không liên quan).
- **Test có sẵn chạy ở mode base không được đổi kỳ vọng sang hành vi mới.** Kỳ vọng mới đặt trong test mới chạy ở mode new, còn ca cũ bị đổi thì loại khỏi base (G R8: Verify Solution FAIL `TestPlainCFuncSupported`).
- Solution không chứa file test, và reviewer SQ chạy test có sẵn chỉ với solution (G R9). Giữ các hợp đồng nội bộ mà unit test có sẵn kiểm khi có thể.

## 5. `test.sh` và harness

- Hai mode `base` / `new`, đối số `--output_path` (chuẩn hoá thành đường dẫn tuyệt đối trước mọi `cd`), xuất JUnit. Không cờ fail-fast, không `|| true` nuốt lỗi, không bỏ qua lỗi của bước liệt kê test, chỉ dùng flag hợp lệ (`go test -skip` từng bị báo không hợp lệ).
- Không cài đặt hay tải gì (`pip install`, `go install`, apt); build tool đã sửa ở mode new thì được.
- File mode `100755` trong header của patch (static gate FAIL nếu không).
- **Base và new chạy hai tập test tách rời**: mọi wildcard ở base (`./...`, `go list ./...`, `pytest .`) phải loại thư mục test mới; ghi comment khi pattern loại thư mục con (`p2p_f2p_overlap`).
- Mỗi `package + tên test` xuất hiện **một lần** trong JUnit base; mỗi test thuộc đúng một runner (`before_p2p_not_passing`: gopherjs có 205 tên trùng).
- Package mới không biên dịch được ở base thì báo fail dưới đúng tên `func Test*`, không tạo testcase tên lạ (`before_extras_not_skipped`). Java: module không compile thì ghi từng method là fail; bỏ identity hash (`@77e5c765`) khỏi tên test.
- Test làm crash cả binary ở base thì đặt cuối hoặc bọc recover để các test khác vẫn báo.
- Mọi test mới **fail ở base vì đúng lý do**; test "không hồi quy" trong tập new phải có phần positive (codechecker, goawk, pkl-recursive có test pass ở base).
- Chạy được với `--network none`, user thường (uid 4242/`model`), `ulimit -s unlimited`: skip test cần mạng hoặc quyền root ở base (xgo `domaintext-md`, llgo `TestBuildDo_DepFingerprintAndVersion`); không `cd /app` cố định nếu tool ghi file tạm.
- JUnit giữ đủ chẩn đoán: chèn got/want của Go example vào `<failure>` (go-junit-report để rỗng), fallback không chỉ giữ `tail`. Không phụ thuộc tool chỉ có trên PATH ở máy mình (go-junit-report cần fallback hoặc pin trong Dockerfile).

## 6. Tên file và vị trí

- **File test mới phải có hash ngẫu nhiên ngay trong tên file**, không chỉ ở thư mục (`openssl rand -hex 3`). Precheck `predictable_test_names` FAIL với `exc_ctx_4b9e21/test_exception_context.py` (brython) và `module_graph_test.go` (globstar). Static gate FAIL khi tên file test mới thiếu hash.
- Harness hay fixture phải nằm ở chỗ `go list ./...` hoặc runner thấy được; fixture non-test lớn thì có comment giải thích (G R2).

## 7. Chất lượng code test

Test Quality báo những điểm này là non-blocking, nhưng chúng rẻ, nên làm ngay khi viết:
- bảng test có cột `want` riêng, không suy kỳ vọng từ nhãn (`if s.name[:6] == "sizeof"`: L TQ7);
- helper dùng chung đặt một chỗ, không chép giữa các package;
- hằng hay kích thước lạ có lý do (bảng 2048 phần tử);
- comment không trỏ tới tên không tồn tại;
- kiểm hành vi quan sát được, không gọi hàm nội bộ (`funcSupported`: G TQ1, TQ2);
- tiến trình con có deadline (`exec.CommandContext`, `subprocess(timeout=)`); không chờ theo thời gian thực, không goroutine chạy mãi;
- thông báo lỗi in đủ giá trị nhận được và mong đợi.
