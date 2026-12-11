# llgo (xgo-dev/llgo): ý tưởng task mới cùng khuôn int128 / C union

Ngày: 2026-12-11. Người viết: subagent ideation (chỉ đọc, không chạy Docker, không chạy `go test`).

## Repo và commit

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go). Bản clone dùng để đọc: `C:/Users/phuct/Desktop/olympus-project/llgo-c-union/llgo` (chỉ đọc, không checkout).
- Commit đã đọc: `03fc93dd4e8c0d1d71dffc53febdbbba601f461c` (2026-12-09, cùng pin với llgo-c-union / llgo-trimpath / llgo-deadlock-detection; Dockerfile đã chạy được).
- Upstream main lúc kiểm (`git ls-remote`, 2026-12-11): `e1138f074736251126a4b1934acc3a45f5aeffc8`. `gh api compare 03fc93dd...e1138f07`: 92 commit, gần hết là plan9asm / cgo assembly / build (73 file `internal/build`, 35 file `internal/plan9asm`), thêm inlining ở `cl/inline.go` và xoá bucket map trong runtime (#3316). Không commit nào đụng layout struct, bit-field, half-float, alignment hay callback. Không cần clone riêng vào `_scout/llgo`; giữ pin 03fc93dd.
- Mọi "hành vi hiện tại" bên dưới suy ra từ code, **chưa kiểm** bằng cách chạy.

## Các task llgo đã có (để tránh trùng)

| Task | Khái niệm | Kết quả |
|---|---|---|
| int128 (`recovered/llgo-link-type`, accepted) | `//llgo:link T llgo.i128/u128` trên khai báo kiểu: scalar 128-bit mới | Vega 576K / Orion 441K |
| llgo-c-union | `//llgo:union` trên struct: các field chồng lên nhau ở offset 0 | pilot 259K, Scope Gate PASS ("0/714 discounted subject lines" so với int128) |
| llgo-trimpath | `-trimpath` (thay đường dẫn) | 163K |
| llgo-deadlock-detection | phát hiện deadlock trong runtime | 181K |

Điều rút ra từ Scope Gate của union (`llgo-c-union/CHECK-LOG.md:124-129`): Scope Gate so số dòng solution trùng với bài cũ và xét *khái niệm*. "analogous compiler-layout integration" chỉ bị ghi LOW khi phần cốt lõi khác hẳn. Vậy một ý tưởng mới vẫn được phép đi qua cùng các tầng (sizes, LLVM storage, truy cập field, equality, reflect, cabi), miễn là code ở mỗi tầng làm việc khác.

---

## Ý tưởng 1 (XẾP HẠNG 1, nên pilot): C bit-field qua tag `bits:"N"` của field struct

### Title kiểu issue
Support C bit-fields in Go structs with a `bits:"N"` field tag

### Hành vi người dùng muốn
Một field số nguyên hoặc `bool` có tag `bits:"N"` sẽ là bit-field rộng N bit, giống `T name : N;` trong C. Struct chứa bit-field được xếp theo quy tắc C của target (x86-64 SysV, so với clang): các bit-field liên tiếp dùng chung đơn vị lưu trữ có kiểu khai báo, không bao giờ nằm vắt qua ranh giới căn lề của kiểu đó; field `_` có `bits:"0"` đẩy field sau sang đơn vị mới; bit-field không tên không làm tăng căn lề của struct; field thường được xếp ngay sau byte cuối cùng mà bit-field dùng. Đọc bit-field có dấu thì mở rộng dấu; ghi thì cắt giá trị về N bit và giữ nguyên các bit lân cận. Với người dùng, đây là struct Go bình thường, nên giá trị phải đúng ở mọi nơi struct đi qua.

Ví dụ:
```go
type Packet struct {
    Ready uint32 `bits:"1"`
    Mode  uint32 `bits:"3"`
    Delta int32  `bits:"4"`
    _     uint32 `bits:"0"`
    Level uint32 `bits:"6"`
    ID    int32
}
```
C tương ứng `struct { unsigned ready:1, mode:3; int delta:4; unsigned :0; unsigned level:6; int id; }`: clang cho `sizeof` 12, `offsetof(id)` 8 (ví dụ lấy từ llcppg #770, nơi các offset do libclang báo). Hành vi hiện tại: tag bị bỏ qua, mỗi field chiếm trọn một `uint32`, nên `unsafe.Sizeof(Packet{})` sẽ là 24 và `p.Delta = 9` đọc lại 9 thay vì -7 (**chưa kiểm**, suy ra từ `ssa/type.go:115-150`, `ssa/type.go:161-174`: sizes của go/types không đọc tag).

Phạm vi đề xuất (G7, khoảng 12–14 mệnh đề): (1) cú pháp tag và kiểu được phép (số nguyên có/không dấu, `bool`); (2) quy tắc layout như clang: `Sizeof`/`Alignof`/`Offsetof` của field thường, struct lồng nhau và mảng; (3) đọc/ghi trực tiếp, qua con trỏ tới struct, phép gán kép (`+=`, `++`, `|=`), phần tử slice/mảng; (4) mở rộng dấu và cắt giá trị khi ghi, không đụng bit lân cận; (5) composite literal, kể cả biến cấp package và literal mảng lớn; (6) `==` và khóa map so theo giá trị các field có tên, không xét bit không dùng; (7) chuyển đổi giữa hai kiểu struct chỉ khác tag (Go cho phép) phải giữ giá trị từng field; (8) interface, generic, kiểu khai báo trong hàm; (9) reflect `Field(i)` đọc/ghi được (`Int/Uint/Bool/Set*/Interface`), `Offset` của field thường đúng như clang; (10) gọi hàm C qua `//go:linkname` nhận/trả struct có bit-field theo giá trị hoặc con trỏ. Ngoài phạm vi: lấy địa chỉ một bit-field (`&s.F`), `Offsetof` của chính bit-field, in bằng fmt, `#pragma pack`, bit-field trong union, debug info.

### P1 – các ngữ cảnh (≥ 6, mỗi ngữ cảnh ở chỗ riêng, không có hook chung)
1. **Kích thước lúc type-check** (`unsafe.Sizeof/Alignof/Offsetof` là hằng của go/types): `ssa/type.go:95-174` (`Alignof`, `Offsetsof`, `Sizeof`, `goSizeof`), `TypeSizes` `ssa/type.go:237`. Bẫy riêng: go/types gọi `Offsetsof(fields []*types.Var)`, **không có struct nên không thấy tag** (`ssa/type.go:115`). Agent phải tự tìm lại tag (vị trí field → AST, hoặc bảng đăng ký), nếu không thì `Sizeof` đúng mà `Offsetof` sai.
2. **LLVM storage**: `toLLVMStructBody` `ssa/type_layout.go:73-110` (đã có `structLayout` ánh xạ field ↔ phần tử LLVM 1-1 cho HostLayout/386/wasm. Bit-field cần nhiều field Go dùng chung một phần tử LLVM, cái này chưa có).
3. **Truy cập qua địa chỉ**: `FieldAddr` = `CreateStructGEP(idx)` `ssa/datastruct.go:47-55`, rồi `Load`/`Store` `ssa/memory.go:560-610`. Bit-field không có địa chỉ byte, nên kết quả của FieldAddr phải được Load/Store hiểu là "tham chiếu bit". Trong `cl/compile.go` có nhiều nơi xử lý `*ssa.FieldAddr` cho mục đích riêng: `isRecoverSlotAddr` :1830, `compileInstrOrValue` :2126, `immutableArrayAddrUses` :2634, `assertNilDerefBase` :2739, `isBlankFieldStore` :3039, và `isKnownNonNilAddr` `cl/instr.go:2544`.
4. **Truy cập trên giá trị SSA**: `Field`/`getField` = `extractvalue(idx)` `ssa/datastruct.go:58-72`, gọi từ `cl/compile.go:2330`.
5. **Khởi tạo tĩnh**: `cl/static_init.go` gom store theo đường dẫn chỉ số field (`staticInitPathElem{index}` :36, `collectAllocStores` :373, `collectStaticInitLeaf` :516) rồi dựng hằng LLVM theo chỉ số. Phải dồn nhiều field vào một hằng số nguyên.
6. **Equality / hash / khóa map**: `StructBinOp` `ssa/expr.go:877-900` (`CanInlineStructEqual` :868, so từng field), `regularMemoryEqual/Hash` (memequal theo byte) `ssa/abitype.go:195-235`, `useScalarStructAlgorithm`/`scalarStructEqual/Hash` `ssa/abitype.go:239-300`, `abi.IsRegularMemory` (`ssa/abi`). Nếu struct có bit-field vẫn bị coi là "regular memory" thì bit thừa (do C ghi) làm `==` và map sai.
7. **Chuyển đổi struct chỉ khác tag**: `ChangeType`/`Convert` `ssa/expr.go:1097`, `:1215`. Hiện chuyển kiểu struct coi như cùng layout. Với bit-field, hai kiểu có layout khác nên phải dồn lại từng field.
8. **Metadata kiểu runtime + reflect**: `abi.StructField{Name_, Typ, Offset}` `runtime/abi/type.go:314-318` chỉ có offset tính bằng byte. `reflect.Value.Field` `runtime/internal/lib/reflect/value.go:726-752` trả về `ptr + Offset` với kind của field. `Uint()` :1911 và `SetUint` :1642 đọc/ghi trọn số byte của kiểu, nên phải có cờ/biểu diễn bit mới.
9. **C ABI** (gọi hàm C theo giá trị): `internal/cabi/arch.go:96-135` (`classifyAggregate`, `IsWrapType`), `registerParts` :209. Nếu storage là số nguyên thì phân loại INTEGER có thể đúng sẵn; dùng làm ngữ cảnh hồi quy (chưa kiểm).
10. **Generic / kiểu cục bộ / interface**: tag nằm trong định danh kiểu của go/types nên đi theo instantiation. Không cần quét directive trước type-check như int128/union (khác hẳn về cơ chế đăng ký).

Không có hook chung: mỗi tầng tự tính offset/kích thước hoặc tự truy cập theo chỉ số field.

### P2 – oracle
clang trong image (llgo-c-union đã dùng clang-22 trong image `olympus-base-go` + LLVM của llgo): cùng struct C, `sizeof/_Alignof/offsetof`, giá trị đọc lại sau khi ghi, hàm C nhận/trả struct. Test dùng `LLGoFiles` biên dịch `_wrap/ref.c` như task union. Chạy offline, tất định. Phần không có trong C (`==`, map) có một quy tắc nêu trong description (so theo giá trị field có tên, giống Go bỏ qua field `_`).

### P3 – vòng thử
Mọi chỗ sửa nằm trong compiler hoặc runtime: `go install ./cmd/llgo` (khoảng 1–2 phút), rồi `llgo build/run` chương trình thử (cache runtime nguội khoảng 40 s), rồi clang biên dịch file C. Theo số đo của llgo-c-union, một lượt `./test.sh new` mất khoảng 4,5 phút (`llgo-c-union/CHECK-LOG.md` entry R2 build v1). Mạnh như union/int128.

### P4 – bản cài đặt đầu tiên và ≥ 3 chỗ sai chỉ lộ khi chạy
Bản đầu hợp lý: đọc tag trong `Sizeof`, xếp bit-field "mỗi run một đơn vị mới", LLVM body dùng số nguyên cho từng run, `FieldAddr` trả về con trỏ đơn vị và `Load`/`Store` làm shift/mask. Các chỗ sai:
- (a) `Offsetsof([]*types.Var)` không thấy tag → `unsafe.Offsetof(p.ID)` in ra 20 trong khi storage dùng 8 (chỉ lộ khi in so với clang).
- (b) Quy tắc dùng chung đơn vị: `{c uint8; b uint32 bits:"20"}` clang cho size 4 (b ở bit 8..27), bản "đơn vị mới" cho 8. `{a uint64 bits:"40"; b uint32 bits:"30"}`: b không vừa đơn vị 32-bit tại bit 40 nên nhảy sang bit 64 (size 16). Field thường sau bit-field nằm ở byte kế tiếp chứ không ở đơn vị kế tiếp (`{a uint32 bits:"3"; c uint8}`: c ở offset 1, size 4). Bit-field không tên và `bits:"0"` không làm tăng căn lề struct trên x86-64 (cần kiểm từng ca bằng clang trước khi viết test).
- (c) Đọc có dấu bằng `lshr` thay vì `ashr` → `Delta` = 9 thay vì -7. Ghi không mask → tràn sang `Level`. `bool` 1 bit.
- (d) Đường khởi tạo tĩnh (`cl/static_init.go`) vẫn dựng hằng theo chỉ số field → biến cấp package và literal `[2048]Packet{...}` sai, trong khi literal cục bộ (đi qua Store) đúng.
- (e) `==`/hash dùng memequal theo byte vì struct trông "regular memory" → struct do C trả về với bit thừa khác nhau thì so sánh khác nhau, tra map trượt. Hoặc `CanInlineStructEqual` so từng phần tử LLVM theo chỉ số.
- (f) `T2(t1)` giữa hai kiểu chỉ khác tag (một có bit-field, một không) chép nguyên bit → giá trị sai, chỉ lộ khi chạy.
- (g) `reflect.Value.Field(i).Uint()` đọc trọn 4 byte của đơn vị (lẫn field lân cận), `SetUint` ghi đè lân cận, `reflect.DeepEqual` sai.
- (h) Phân tích escape/nil-check đi qua các nhánh FieldAddr riêng (`cl/compile.go:1830/2634/2739/3039`) → có ngữ cảnh (struct trên heap, qua con trỏ) vẫn dùng GEP thường.

### Các tầng phải sửa
1. Layout lúc type-check: `ssa/type.go` (`Alignof`, `Offsetsof`, `goSizeof`), cơ chế tìm tag từ `[]*types.Var` (có thể qua hook parse trong `internal/build/build.go:874` hoặc bảng vị trí).
2. LLVM storage: `ssa/type_layout.go` (`toLLVMStructBody`, `structLayout`), `ssa/host_layout.go` khi lồng nhau.
3. Truy cập: `ssa/datastruct.go` (`FieldAddr`, `Field`), `ssa/memory.go` (`Load`, `Store`), các nhánh FieldAddr trong `cl/compile.go`, `cl/instr.go`.
4. Hằng/khởi tạo tĩnh: `cl/static_init.go`, `ssa/globals.go`.
5. Equality/hash: `ssa/expr.go` (`StructBinOp`), `ssa/abitype.go`, `ssa/abi/type.go` (`IsRegularMemory`, equal).
6. Chuyển đổi: `ssa/expr.go` (`ChangeType`, `Convert`), có thể `reflect.Value.Convert`.
7. Reflect: `runtime/abi/type.go` (thông tin bit trong metadata), `runtime/internal/lib/reflect/value.go`, `type.go`.
8. (Hồi quy) cabi `internal/cabi/arch.go`.

### G1 / G2 / G9 / kiểm trùng
- G1: không có mẫu trong repo. `git grep -i "bitfield\|bit-field\|bits:\""` ở HEAD pin: không có kết quả (chỉ có các chuỗi "32-bit field" không liên quan trong `internal/pclnpost`). `structLayout` (HostLayout) là mẫu một phần cho "layout có offset riêng", nhưng không có field dùng chung phần tử.
- G2: quy tắc cấp phát bit-field là đặc tả SysV và code C++ trong clang (`ItaniumRecordLayoutBuilder::LayoutBitField`), không port từng dòng được sang pipeline go/types + LLVM-C của llgo; phần lớn khối lượng là tích hợp codegen/runtime.
- G9: LLVM không có kiểu bit-field, go/types không biết bit-field, `qiniu/x/bitfield` (llcppg dùng) chỉ là helper get/set, không làm phần compiler.
- Kiểm trùng (2026-12-11):
  - `gh search prs --repo xgo-dev/llgo` "bitfield", "bit-field", "bit field", "bitfields": không PR nào làm (chỉ dependabot, #2937 nháp padding/packing, ghi rõ "No virtual base, union, or bit-field layout is inferred" theo `llgo-c-union/checks/pr2937.diff`).
  - `gh search issues --repo xgo-dev/llgo` cùng từ khóa: #2982 (open, Proposal-Accepted, HostLayout) ghi HostLayout "does not independently provide: ... C unions, bitfields". Không issue nào xin hay từ chối bit-field ở compiler.
  - `gh search code --repo xgo-dev/llgo "bitfield"`: `[]`.
  - Nhánh fork: liệt kê toàn bộ nhánh của 7 fork mới push (cpunion, joeykchen, go-wyvern, Guo-astro, KenoAIStaging, ma6174, zhouguangyuan0718; 1004 nhánh, file `C:/Users/phuct/AppData/Local/Temp/claude/s/189479775174/scratchpad/llgo_fork_branches.txt`), grep `bit|layout|align|...`: chỉ có các nhánh layout HostLayout/SysV/closure đã biết, không có nhánh bit-field.
  - Hệ sinh thái: goplus/llcppg #770 "Proposal: support C/C++ Bit-fields" (xushiwei, CLOSED completed) + PR #942 merged: llcppg sinh mảng byte `_xgo_bits_N` + accessor `XGof_get/set_<f>` (virtual fields của XGo, goplus/xgo#2860) + `qiniu/x/bitfield`, offset lấy từ libclang, mở đầu bằng "Go has no bit-fields, so llcppg needs a convention". llcppg #1034 (open): bit-field trong union sinh accessor sai. Đây là **RISK giống union** (llcppg #764 cũng carrier + accessor, union vẫn PASS Scope Gate với lý do "no ... maintainer rejection"), không phải bị từ chối.
  - Trong project: không task nào làm bit-field. `xgo-virtual-fields` là repo goplus/xgo (virtual fields, cơ chế khác).

### Rủi ro derivative (so với C union)
Đi qua **cùng các tầng** với union (sizes, `toLLVMStructBody`, `FieldAddr/Field`, `static_init`, equality, reflect). Khác ở chỗ:
- không có directive nên không có phần quét trước type-check (`handleTypeDecl`, hook `ParseFile`) mà int128/union dùng chung;
- cốt lõi khác: thuật toán cấp phát bit (dùng chung/vắt qua ranh giới/`:0`/không tên), shift/mask/mở rộng dấu/read-modify-write, dồn bit trong hằng tĩnh, chuyển đổi struct khác tag, reflect cấp bit. Union là offset 0 + gộp class cabi + so byte + `HasPointers`.
- Phần GC và cabi (hai phần nặng của union) gần như không cần ở bit-field.

Ước lượng: số dòng trùng thấp (chỉ các câu `if isUnion(t)` ↔ `if hasBitFields(t)` ở cùng hàm). Scope Gate có thể ghi "analogous compiler-layout integration" như union vs int128 (LOW). Rủi ro **MEDIUM-LOW**. Rủi ro phụ: nếu union được nộp trước, reviewer có thể xem bit-field là "C layout feature thứ hai trên llgo". Nên nhấn trong description rằng đây là truy cập dưới mức byte.

### Ước lượng thật lòng
Khó ngang union, có thể hơn ở phần đường truy cập (FieldAddr phải trả về thứ không phải con trỏ, nên nhiều chỗ trong `cl/` vỡ) và khởi tạo tĩnh. Thiếu tầng GC (union có `HasPointers`). Run dự kiến **250K–450K** (union pilot 259K. Thêm các bẫy layout do clang quyết định và việc chuyển đổi khác tag có thể đẩy lên). Chưa chắc đạt 500K; cần pilot. Slot llgo trên platform đã dùng khoảng 3/50 (int128, trimpath, union), vẫn ≤ 5.

---

## Ý tưởng 2 (XẾP HẠNG 2, có điều kiện): `_Float16` (và tuỳ chọn `long double`) qua `//llgo:link T llgo.f16`

### Title
Support `//llgo:link` half-precision float types (`llgo.f16`) for C `_Float16`

### Hành vi
Đây là phần còn lại của proposal **đã được chấp nhận** #2954 ("Proposal: `//llgo:link` for Types, and `//llgo:align`", nhãn `llgo-only, proposal, Proposal-Accepted`). Bảng "Initial set of primitives" gồm `llgo.f16` (`half`, placeholder `float32`), `llgo.u128`, `llgo.i128`. Task int128 chỉ làm i128/u128. Ví dụ `//llgo:link Float16 llgo.f16` đặt trên `type Float16 float32`: `unsafe.Sizeof` = 2, phép toán làm tròn về half, truyền cho C trong XMM như clang. Có thể thêm `llgo.f80` (`long double` x86-64, 16/16, class X87) mà proposal ghi là "Further primitives can follow the same pattern".

### P1 (≥ 6)
Sizes lúc type-check (`ssa/type.go`); lowering phép toán/so sánh/chuyển đổi (`ssa/expr.go` BinOp/Convert, không có `half` ở đâu trong `ssa/`: `git grep HalfType` rỗng); hằng (`ssa/expr.go:331` Const, `cl/static_init.go`: go/types làm tròn hằng untyped về float32 của placeholder trước, rồi llgo mới làm tròn về half, nên có lỗi làm tròn kép); equality/hash/khóa map (NaN, ±0: `ssa/abitype.go`, `runtime/internal/runtime/map.go`); println/panic (`runtime/internal/runtime/z_print.go`, `z_error.go`); generic theo type set `~float32` (int128 phải thêm `int128_uses.go`); cabi (`internal/cabi/arch.go`: half và `{half,half,float}` là SSE); reflect (`Kind` của placeholder là Float32 nhưng Size 2 → `Value.Float()` đọc 4 byte); `reflect.Call`/libffi (**libffi không có kiểu half**: `runtime/internal/ffi/type.go`, phải tự đóng gói).

### P2 / P3 / P4
- P2: clang `_Float16` trên x86-64 (clang ≥ 15 có `_Float16` không cần AVX512-FP16; độ chính xác dư mặc định là "standard" nên description phải chốt "mỗi phép toán làm tròn về half như Go làm với float32"; oracle C dùng cast sau mỗi phép). P3 giống int128.
- P4: làm tròn kép khi chuyển hằng; `Value.Float()` đọc sai số byte; libffi truyền half như float 32-bit; hash của -0/NaN; `println` in theo placeholder; generic `~float32` tính bằng float32.

### Kiểm trùng
`gh search prs` "Float16", "f16", "long double": chỉ dependabot / PR không liên quan (#2822 cabi SysV, #2336 MSVC). Không nhánh fork nào tên half/f16 (grep file nhánh ở trên). `git grep -i "HalfType\|X86FP80"` ở pin: chỉ `ssa/wasm_abi_shape.go:54-58` (xử lý kiểu LLVM, không có kiểu Go).

### Rủi ro derivative: **CAO**
Cùng directive, cùng proposal, cùng bộ file với solution int128 (`cl/type_link.go`, hook `ParseFile` ở `internal/build/build.go`, early return `ssa/type.go`, `cabi`, reflect, print, map, `int128_uses.go`: xem `recovered/llgo-link-type/solution.patch`). Đúng dạng "thêm biến thể theo mẫu có sẵn" mà brief cấm, dù mẫu nằm ở bài cũ chứ không ở repo. Scope Gate gần như chắc sẽ thấy trùng. **Chỉ dùng nếu bit-field bị loại**, và khi đó nên tách khỏi int128 bằng phần chỉ float mới có (làm tròn, NaN, libffi), nhưng phần khung vẫn trùng.

Ước lượng run nếu qua được: 350K–550K (cùng độ rộng với int128 đã đạt 441K–576K).

---

## Ý tưởng 3 (XẾP HẠNG 3, yếu): `//llgo:align N` cho kiểu căn lề lớn (`_Alignas`, `aligned(N)`)

### Hành vi
Cũng thuộc #2954 (Proposal-Accepted). `//llgo:align 32` trên khai báo struct đặt căn lề tối thiểu. `Alignof`, offset, padding cuối và địa chỉ mọi nơi cấp phát (stack, global, heap, slice, map, chan, interface, closure, reflect.New) phải chia hết cho N. Oracle: clang `_Alignof/sizeof/offsetof`, chương trình tự kiểm `uintptr(p) % N`.

### Vì sao yếu
- **Mẫu đã có sẵn** (G1 fail một phần): runtime đã có cấp phát có căn lề cho kiểu căn lề lớn (SIMD, 16 byte): `runtime/internal/runtime/aligned_alloc.go:29-58` (`AllocUAligned`, `AllocZAligned`, ...), `ssa/memory.go:262` chọn helper `*Aligned` theo căn lề của kiểu, chan `z_chan.go:234` `NewChanAligned`, slice `z_slice.go:144/278` `GrowSliceAligned`/`MakeSliceAligned`, reflect `call_bridge_ffi.go:211,234`. Hầu hết ngữ cảnh tự đúng ngay khi `Alignof` trả về N.
- Còn lại ít: bucket map ném `"key align too big"` khi căn lề > 8 (`runtime/internal/runtime/map.go:1333`), cabi cho aggregate căn lề lớn, đăng ký directive trước type-check. P4 chỉ khoảng 2 chỗ.
- Derivative: trùng directive-collection với int128/union, và int128 đã làm "implicit struct alignment" 16 byte (proposal #2954 mục Implicit struct alignment). Rủi ro **CAO**.
- Kiểm trùng: `gh search prs "llgo:align"` rỗng. Fork joeykchen có nhánh `codex/runtime-aligned-storage-20261020`, `codex/archsimd-native-alignment-20261020` (hạ tầng căn lề cho SIMD, đã vào main).

Ước lượng run: 120K–220K. Không khuyến nghị.

---

## Ý tưởng 4 (XẾP HẠNG 4, không khuyến nghị): closure Go có biến bắt (capturing) làm callback C

### Hành vi
Cho phép chuyển một closure Go có bắt biến (hoặc method value) sang kiểu hàm `//llgo:cdecl`. Hiện tại sẽ lỗi runtime `"C callback must not capture variables"` (`ssa/native_abi.go:199-232`, `closureToNative`), và README:161 hướng dẫn "pass state through an explicit context pointer rather than a capturing closure". #2982 cũng ghi HostLayout không cung cấp "closure trampoline".

### Vì sao không khuyến nghị
- **P1 yếu**: mọi chuyển đổi đi qua một chỗ: `ChangeType` (`ssa/expr.go:1097-1110` → `closureToNative`), và `Store` cũng gọi `ChangeType` (`ssa/memory.go:588-594`). Sửa một hàm là phủ gần hết.
- **G1/G9**: đã có mẫu trampoline libffi: `runtime/internal/lib/runtime/syscall_windows_callback_llgo.go:176` (`syscall.NewCallback` trên Windows tạo `ffi.NewClosure`), `runtime/internal/lib/reflect/makefunc_ffi.go:22` (reflect.MakeFunc). libffi lo phần ABI.
- P2 yếu: vòng đời trampoline (khi nào giải phóng) là quyết định thiết kế, không có oracle ngoài.
- Fork cpunion có nhánh `codex/closure-env-ffi-call-go`, `fix/2887-native-runtime-callbacks-20261113`, nên có nguy cơ trùng hướng.

Ước lượng run: < 150K.

---

## Các hướng đã xét và loại (không viết chi tiết)

| Hướng | Lý do loại | Bằng chứng |
|---|---|---|
| Packed struct `__attribute__((packed))` / `#pragma pack` | PR nháp mở #2937 (cpunion) làm `//llgo:packed`, `//llgo:pack N`; issue #2788 padding directives bị **Proposal-Denied** 2026-11-10 | `llgo-c-union/checks/pr2937.diff`, `llgo-c-union/TASK.md` dup check 5 |
| `_Complex` qua C ABI | `complex64/128` đã là `{float,float}`/`{double,double}`, phân loại SysV giống `float/double _Complex`. `internal/cabi` không cần nhánh riêng (`git grep -i complex internal/cabi` rỗng); không thấy lỗ hổng (chưa kiểm khi chạy) | `doc/Type-Mapping-between-C-and-Go.md` dòng complex |
| C varargs với struct/float, hàm variadic C định nghĩa bằng Go (`va_arg`) | Một chỗ hạ cấp (`cl/compile.go:1746-1760`, `:3388-3415` `compileVArg`; `cl/variadic_forward.go`) → P1 yếu; `va_arg` SysV là code clang (G2) | |
| Flexible array member | Go `[0]T` đã biểu diễn được; phạm vi hẹp | |
| Thread-local C | Đã có `//llgo:threadlocal`, `//llgo:goroutinelocal` | `git grep '"//llgo:'` |
| `ms_abi`/`vectorcall`/`regcall` | Biến thể của mẫu `stdcall.`/`//llgo:stdcall` + `internal/cabi/arch_msvc.go` có sẵn → chép mẫu | README "Calling-convention directives" |
| `_BitInt(N)` | Biến thể của int128 (derivative cao) | |
| setjmp/longjmp qua frame Go, ngoại lệ C++ → panic Go | Ngữ nghĩa phải tự đặt (gc cũng không hỗ trợ) nên P2 yếu; giải pháp gọn là bọc mỗi lời gọi C++ bằng một wrapper `invoke`/landingpad (P1 yếu) | `ssa/eh.go` (panic dựa trên setjmp), `git grep personality` chỉ có test |
| Tính năng Go thiếu (iter.Pull, weak, AddCleanup, reflect.StructOf) | Đã có: `runtime/_patch/iter/iter.go`, `runtime/internal/lib/runtime/weak_llgo.go`, `mcleanup.go`. Các panic "not implemented" trong `reflect/type.go:2046-2112` giống upstream Go | |

## Xếp hạng và đề xuất

1. **C bit-field qua tag `bits:"N"`**: đủ P1 (≥ 8 ngữ cảnh ở `ssa/type.go`, `type_layout.go`, `datastruct.go`, `memory.go`, `cl/static_init.go`, `ssa/expr.go`, `ssa/abitype.go`, reflect runtime), P2 (clang), P3 (build lại compiler + llgo build + clang, khoảng 4,5 phút/lượt test), P4 (≥ 6 chỗ sai chỉ lộ khi chạy). Không trùng PR/issue/nhánh fork. Derivative so với union MEDIUM-LOW vì cơ chế khác (không directive, truy cập dưới mức byte). **Đáng pilot nhất.** Trước khi viết test, kiểm bằng clang trong image các ca layout ở mục P4(b).
2. **`_Float16` (`llgo.f16`)**: P1–P4 mạnh, đúng proposal đã chấp nhận, nhưng derivative với int128 **cao**. Chỉ dự phòng.
3. **`//llgo:align N`**: hạ tầng căn lề đã có sẵn, P4 yếu, derivative cao.
4. **Closure capturing làm callback C**: một điểm hook, có mẫu libffi, P2 yếu.

Kết luận: repo vẫn hợp khuôn cho **một** ý tưởng mới đủ P1–P4 và ít trùng (bit-field). Các ý tưởng còn lại hoặc trùng int128 hoặc đã có mẫu.
