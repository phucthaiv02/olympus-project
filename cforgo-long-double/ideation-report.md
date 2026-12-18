# Ideation report: xlab/c-for-go (2026-12-18, Mode A, pilot)

Repo: https://github.com/xlab/c-for-go, MIT, 1.684 sao, commit cuối 2026-03-05 (`repo_check.sh` OK), slot toàn platform 0/50 (kiểm 2026-12-17, `slots.sh need` không in ra). Pin `6dd1c017f91eea5364499f7926d94583eaddaadb` (master).

Kiến trúc đọc được: `translator/` (cc/v4 AST → `CTypeSpec`/`CStructSpec`, bảng ánh xạ `type_mapping.go`, `CGoSpec`), `generator/` (`gen_bindings.go`: proxy tham số / kết quả / pack-unpack slice và mảng; `gen_struct_helpers.go`: `PassRef`/`PassValue`/`Deref`/alloc; `gen_callbacks.go`: proxy C trong `cgo_helpers.h/.c` + hàm Go `//export`; `gen_typedef.go`, `gen_declares.go`, `gen_const.go`), `process.go` (ghép file). Repo không có test end-to-end (chỉ `translator/ast_walker_test.go`).

Mọi hành vi hiện tại dưới đây **đã kiểm** bằng cách build c-for-go trong container `olympus-base-go` (Go 1.26.10, gcc 12.2), sinh binding cho header thử, `go build` với cgo (thư mục thử: `probes/ex1..ex3`, `probes/cgoprobe`, `probes/smoke`).

## Ứng viên

### A. `long double` dùng được trong binding sinh ra (CHỌN)

Hiện tượng: `type_mapping.go:105` ánh xạ `long double -> float64`, nhưng chỉ cần một khai báo được chấp nhận nhắc tới `long double` (trực tiếp, qua typedef, hay qua struct chứa nó) là cả package hỏng: `cgo: demo/cgo_helpers.go:190:20: unexpected: 16-byte float type - long double` (ex3). cgo không dịch được `long double` và cả struct chứa nó (`cgoprobe`: `C.ld_t` với field `long double` cũng lỗi y hệt; chỉ dùng con trỏ `*C.ld_t` trả từ C, không đọc field nào, cũng lỗi). gcc trong image: `{int n; long double x;}` có sizeof 32, offset của `x` là 16; struct `{sample_t s; int k;}` có sizeof 48, offset `k` 32 (`smoke-image.log`). Vì vậy code sinh ra không được để cgo thấy kiểu đó ở bất kỳ đâu: phải có shim C cho hàm, cách khác cho struct bị "nhiễm", chuyển đổi ở proxy callback, chuyển ngược sau lời gọi cho con trỏ.

- P1 (G13) ngữ cảnh, mỗi cái một đường code riêng: (1) tham số theo giá trị (`proxyArgFromGo` + shim C); (2) giá trị trả về (`proxyRetToGo`); (3) typedef `real_t` (`writeTypeTypedef`, resolve typedef ở translator); (4) con trỏ `long double*` với ptr tip slice/ref, C ghi vào và Go phải thấy sau lời gọi (`unpackSlice`/`packSlice`, `getUnpackHelper`/`getPackHelper`); (5) mảng cố định làm tham số `long double v[3]` (`unpackArray`); (6) field và mảng field trong struct (`getPassRefSource`/`getDerefSource`, alloc theo `sizeof`); (7) struct chứa `long double` truyền/trả theo giá trị (`PassValue`, `NewXRef`; cgo không gọi tên được `C.ld_t`); (8) con trỏ/slice của struct đó (`unpackArgS*`/`packS*`, stride = `sizeof`, ví dụ 32 với `{int; long double}`); (9) struct chỉ chứa struct bị nhiễm (nhiễm bắc cầu, field `int` của struct ngoài cũng không đọc được qua cgo); (10) callback có tham số/kết quả `long double` (header proxy C ở `getCallbackHelpers`, `proxyCallbackArgToGo`, kết quả qua `proxyArgFromGo`); (11) callback nhận con trỏ tới struct bị nhiễm, Go ghi và C phải thấy. 11 ngữ cảnh, trải trên translator + 4 file generator + phía C (`cgo_helpers.c/.h`). Hook chung: có thể làm một lớp "struct gương" (mirror) ở translator đổi `long double` → `double`, nhưng vẫn phải xử lý riêng con trỏ (ghi ngược, số phần tử), callback (proxy C chuyển đổi hai chiều), nhiễm bắc cầu. Kết luận: PASS có rủi ro (RISK thấp).
- P2 (G15): oracle ngoài = chương trình C build bằng `gcc` trong image (giá trị sau chuyển `(double)`/`(long double)`, `sizeof`/`offsetof`, alignment 16 của `long double` trên x86-64). Description không đưa bảng vào/ra; chỉ một ví dụ `LdHalf(3)` = 1.5. PASS.
- P3 (G14): một vòng sửa generator → build c-for-go → sinh binding → `go build` cgo → chạy. Đo trong image của task (`--network none --memory 1200m --cpus 2`, cache đã ấm, `smoke-image.log`): 8,0 s rồi 2,3 s (build tool 5,0/1,0 s; sinh 0,3/0,1 s; cgo build 2,6/1,2 s; chạy 0,1 s). Lần đo đầu trong container base chưa ấm cache, lúc máy chạy song song 2 rollout: 39,9 s và 32,8 s. Với header thử nhiều ngữ cảnh và chương trình C đối chiếu, ước khoảng 5–10 s/vòng. Đây là "vài giây": **RISK cao**. Không có ý tưởng nào trên repo này tránh được, vì mọi thay đổi đều đi qua cùng vòng build tool → sinh → cgo build (tool nhỏ, ~7K dòng).
- P4 (G10), bản đầu hợp lý (shim C cho hàm + chuyển `float64` ở Go) sai lúc chạy ở: (a) con trỏ `long double*`: shim/Go cấp buffer tạm, gọi C nhưng không chép ngược → slice Go không đổi (compile được, sai giá trị); (b) stride: buffer 8 byte/phần tử hay đọc 8 byte đầu của ô 16 byte như `float64` → rác; (c) offset field: `long double` align 16 nên `{int n; long double x;}` có `x` ở offset 16, size 32; tự tính offset theo align 8 → C đọc sai; (d) callback nhận `ld_t*`: proxy chuyển C→Go nhưng không chép thay đổi của Go về C; (e) struct trả theo giá trị: wrapper giữ ref vào bản sao tạm/`Deref` đọc layout gương thay vì layout thật; (f) nhiễm bắc cầu: struct ngoài không có `long double` trực tiếp nên agent bỏ sót → lỗi cgo (compile) hoặc đọc field `int` sai offset. ≥ 3 chỗ chỉ lộ khi chạy: PASS.
- G1: không có kiểu nào trong repo cần shim C cho lời gọi hàm; mẫu gần nhất là chuyển `const char*` ↔ `string` (`getUnpackStringHelper`/`getPackStringHelper`) và proxy callback phía C, chỉ chép được một phần. RISK thấp.
- G3: không có PR/issue/commit/Discussion "long double", "longdouble", "16-byte float"; #144 (`_Float128` panic) đóng bằng PR #156 (chỉ cho parser nhận `_FloatN`, ánh xạ sang nhánh `long double`), #148 (`__int128`, chỉ parser). 15 fork mới nhất: 3 fork 2026-11-29 (upaya-ovca, illvannak, igrenokq) ahead 0; tomas-mraz ahead 17 (dependencies, macro, duplicate types, android) không đụng `long double`; josephGuo ahead 2 (workflow sync). `gh search code "long double" repo:xlab/c-for-go` chỉ ra `type_mapping.go`. PASS.
- G4: `all_used` = 0. PASS (cảnh báo chung: 0 không có nghĩa là chưa ai làm).
- G6: translator + generator (bindings, struct helpers, callbacks, typedef) + phía C (`cgo_helpers.c/.h`) ≥ 3 tầng. PASS.
- G7: một quy tắc ("float64 ở Go, chuyển như C, nguyên vẹn ở mọi chỗ") + oracle gcc; description 3 đoạn. PASS.
- G9: cc/v4 cho sẵn kích thước/offset/alignment nhưng không làm phần nặng (sinh shim và chuyển đổi). PASS.
- G11: phải phối hợp ba tầng (translator đánh dấu kiểu nhiễm, generator Go, generator C) và hai chiều Go↔C. PASS.
- Kiểm trùng 8 bước: xem `TASK.md`.

### B. Bit-field trong struct (#26, #109 mở) + member union ẩn danh (#23, #123 mở)

Hiện tượng (ex1): struct có bit-field làm package không compile (`ref3463da70.a undefined (type *_Ctype_flags_t has no field or method a)`); field kiểu union/struct ẩn danh bị bỏ khỏi struct Go (`TaggedT` mất field `anon`). Commit 2015 "Added struct bitfields support" (cc v1) đã mất khi lên cc/v4.
- G13: DROP. Mọi đường (tham số theo giá trị, slice, trả về, struct lồng) đều đi qua đúng một chỗ: vòng lặp member trong `getPassRefSource`/`getDerefSource` (`unpackArgS*` gọi `PassValue`, trả về dùng `NewXRef`). Một hook chung.
- P4 yếu: cách tự nhiên là sinh accessor C (`static inline`) cho từng bit-field; gcc lo layout và dấu, bản đầu gần như đúng ngay.
- Trùng ý tưởng với `llgo-c-bitfields` trong project (khác repo, nhưng cùng khái niệm).

### C. Kiểu phức `float _Complex` / `double _Complex`

Hiện tượng (ex2): sinh ra kiểu Go không tồn tại `Complexfloat`/`Complexdouble`, header proxy callback in `complex complexdouble z` (lỗi gcc). Sửa gốc ở `ast_walker.go:400-409` (Base `"double"` thay vì `"complexdouble"`) rồi vẫn còn lỗi riêng ở slice phần tử, field struct, mảng trong struct (`[3]_Ctype_double` vs `_Ctype_complexdouble`), `NewRef`.
- P1 có (nhiều đường code riêng) nhưng P4 DROP: `complex128` trùng layout với `double _Complex` và cgo hỗ trợ sẵn, nên mọi lỗi đều là lỗi compile; compile xong là đúng giá trị. Không có chỗ sai chỉ lộ khi chạy.

### D. Nhiều callback Go khác nhau cho cùng một kiểu con trỏ hàm

Hiện tượng (đọc `gen_callbacks.go:66-80`): mỗi kiểu callback chỉ có một biến Go toàn cục, `if xFunc == nil { xFunc = x }`, nên hàm Go thứ hai truyền cho C âm thầm gọi hàm đầu. P1, P2, P4 mạnh.
- G3/bước 5: DROP. Issue #158 "Callback generation" đóng với nhãn `wontfix`, maintainer: "all my uses cases were using global callbacks, so generating just one was fine" (gợi ý chép code sinh ra rồi sửa tay).

## Chọn

A (`long double`), ý tưởng mạnh nhất trên repo: G13 và G15 PASS, P4 có ≥ 3 chỗ sai chỉ lộ khi chạy. Rủi ro chính: P3 yếu (2–8 s/vòng đo trong image), giống brython-exception-context (P3 ~1 s, 248K). Theo SKILL.md (mục 5), ứng viên thiếu P3 thì không tốn rollout; G14 cho giữ khi G13 và G15 rất mạnh. G13 ở đây mạnh nhưng không tuyệt đối (lớp "struct gương" gom được một phần). Đề xuất: chỉ rollout thử nếu hàng đợi còn chỗ, ưu tiên thấp; dự đoán 150K–300K. Rủi ro phụ: có thể quá khó (11 ngữ cảnh phải cùng đúng).
