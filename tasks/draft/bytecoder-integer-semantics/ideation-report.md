# Ideation report — mirkosertic/Bytecoder @ 67bb359669316b3c2a7b1c7a1fd460870179d974

Ngày 2026-12-18. Repo: https://github.com/mirkosertic/Bytecoder (Apache-2.0, Java, 965 sao, commit cuối 2026-08-08 trên master; code thật cuối 2025-05; `repo_check.sh`: OK). Slot: 2/50 toàn platform, 0/12 của mình, kiểm 2026-12-17 (`slots.sh usable`). Clone đầy đủ: `bytecoder-integer-semantics/Bytecoder` (`core.autocrlf=false`).

## Kiến trúc đã đọc

- `core/.../parser/GraphParser.java`: bytecode (ASM) → IR sea-of-nodes (`core/.../ir/`: `Add`, `Sub`, `Mul`, `Div`, `Rem`, `SHL`, `SHR`, `USHR`, `And`, `Or`, `XOr`, `Neg`, `NumericalTest`, `Cmp`, `TypeConversion`, `PrimitiveLong`, `NewArray`, `ArrayLoad/Store`, `Copy` ...), optimizer (`core/.../optimizer/`), sequencer (Relooper-like, `backend/sequencer`).
- Backend JS: `backend/js/JSStructuredControlflowCodeGenerator.java` (2264 dòng, emit từng node), `JSBackend.java` (khung class, field, vtable, glue import/export với host, `bytecoder.exports`), runtime `core/src/main/resources/runtime.js` (798 dòng: natives của `java.lang.*` như `Math.min/max(J)`, `Long.toString(J,I)`, `Long.parseLong`, `System.currentTimeMillis`, `bytecoder.newarray`, `primitives`).
- Backend Wasm (Wasm GC + EH): `backend/wasm/WasmStructuredControlflowCodeGenerator.java` (2966 dòng), `WasmBackend.java`, AST `backend/wasm/ast/` (182 file), runtime `wasmruntime.js`. Dùng `i64` thật cho `long`, `BigInt` ở ranh giới JS.
- Classlib: `classlib/java.base` là mã OpenJDK (bytecode của `Long`, `Random`, `HashMap`... được dịch như code người dùng), cộng các lớp thay thế `de.mirkosertic.bytecoder.classlib.*` và natives trong runtime.js.
- Test của repo (`UnitTestRunner`) chạy backend qua Selenium + Testcontainers (`selenium/standalone-chrome`), không chạy được offline; vòng thử của task: build lại `core`+`cli` bằng Maven, `java -jar cli/target/bytecoder-cli-0-SNAPSHOT-executable.jar compile js|wasm`, chạy bằng node 24 (có trong base image), so với `java`.

## Ứng viên

| # | Ý tưởng | P1 | P2 | P3 | P4 | G13–G15 | Kết luận |
|---|---|---|---|---|---|---|---|
| A | **`long` 64-bit thật trong backend JS** (BigInt hoặc emulation), đúng ở mọi nơi giá trị `long` đi qua | ≥ 12 ngữ cảnh, mỗi cái một đường code riêng (xem dưới) | JVM (`java`) trong image | build lại core+cli (Maven offline) + dịch + node: đo trong image | BigInt trộn với Number ném `TypeError` chỉ lúc chạy, ở từng ngữ cảnh riêng; d2l bão hoà/NaN; `>>>` trên số âm; hằng > 2^53; natives runtime.js | qua cả ba (G14 đo: ~70–110 s/vòng) | **CHỌN, mở rộng thành A+ (dưới)** |
| B | Ngữ nghĩa `int`/`byte`/`short`/`char` trong backend JS (`Math.imul`, chia làm tròn về 0, thu hẹp i2b/i2s/i2c, mảng byte) | 5–6 ngữ cảnh nhưng gần như tất cả nằm trong vài `writeExpression` cạnh nhau + `Copy` (`| 0`) | JVM | như A | thấp: sửa đọc code là thấy (một lượt `Math.imul` + `Math.trunc` + narrowing) | G13 DROP nếu đứng riêng (các hàm emit cạnh nhau trong một file) | gộp vào A+ (cùng quy tắc số nguyên Java; đứng riêng thì quá hẹp) |
| C | `float` 32-bit trong backend JS (`Math.fround` sau mỗi phép, `Float.toString`) | 4–5 ngữ cảnh (phép toán, chuyển kiểu, field/mảng, natives `toString$F`) | JVM | như A | trung bình | G13 RISK (< 6 ngữ cảnh), `Float.toString` là một native | loại |
| D | Định dạng `Double.toString`/`Float.toString` giống JVM ở cả hai backend (natives `runtime.js`/`wasmruntime.js` dùng `Number.toString` + ".0") | 1 hàm mỗi backend | JVM | như A | thấp | G13 DROP (một điểm), G9 RISK (thuật toán chuẩn Ryu/`FloatingDecimal` có sẵn trong OpenJDK classlib để chép) | loại |

**A+ (chọn, sau probe):** probe trong image (`probes/`, bảng trong `TASK.md`) cho thấy backend Wasm *không* đúng hết như dự đoán ban đầu: `long` cơ bản đúng (`LongArithNoTrap` giống JVM), nhưng thu hẹp `i2b/i2s/i2c/l2b...` không làm (`(byte) 200` in `200`), chia/dư cho 0 và `MIN_VALUE / -1` là trap của máy Wasm (`RuntimeError: divide by zero` / `divide result unrepresentable`, chương trình dừng, không có `ArithmeticException`), số thực → nguyên quá lớn/NaN trap (`float unrepresentable in integer range`; AST không có `trunc_sat`), natives `long` crash (`Math.max(J)`: `TypeError: Cannot convert a BigInt value to a number`), `l2f` sai; classlib `TLong` (`hashCode`, `toHexString`, `numberOfLeadingZeros`) sai ở cả hai backend; JS còn sai `int` (tràn, nhân, chia âm, chia cho 0). Nên ý tưởng được mở rộng thành **một quy tắc: `int`/`long` theo đúng JLS ở cả hai backend** — mỗi backend là một đường code riêng (Number/BigInt vs lệnh `i32/i64`), đúng gợi ý "cả hai backend" của brief. Thư mục đổi từ `bytecoder-js-long` thành `bytecoder-integer-semantics`.

## Ý tưởng A — chi tiết P1 (ngữ cảnh → đường code riêng, file thật)

1. Hằng `long` (> 2^53, `Long.MIN_VALUE`): `writeExpression(PrimitiveLong)` in `node.value` (`JSStructuredControlflowCodeGenerator.java:1203`).
2. Phép toán `Add/Sub/Mul/Neg`: các `writeExpression` riêng (`:1063`, `:2018-2032`, Neg) emit toán tử JS trên Number.
3. Chia/dư `Div/Rem`: `Math.floor(a / b)` (`:2034-2048`), `%`; chia cho 0 phải ném `ArithmeticException`.
4. Dịch bit `SHL/SHR/USHR`: toán tử 32-bit của JS (`:1033-1047`, `:1223`), số lần dịch phải lấy 6 bit thấp.
5. Bit `And/Or/XOr`: toán tử 32-bit của JS.
6. So sánh: `NumericalTest` (`:1247`) và `lcmp` (`Cmp`).
7. Chuyển kiểu `TypeConversion` (`:1017`): mọi đích `INT`/`LONG` đều `| 0` (cắt về 32 bit); i2l, l2i, l2d, l2f, d2l/f2l (bão hoà, NaN → 0), l2b/l2s/l2c qua int.
8. Gán biến/phi `Copy` (`:1788-1810`): chỉ `INT` có `| 0`; trộn BigInt/Number ở phi.
9. Mảng `long[]`: `bytecoder.newarray(len, 0)` (`:936-949`, `runtime.js:656`) giá trị mặc định; `ArrayLoad/Store`.
10. Field và static field mặc định, khởi tạo class (`JSBackend.java`).
11. Boxing/lambda/method reference: bảng `typeConverterFunction` (`:666-700`) gọi `Long.valueOf$L` (tên không khớp mangling `J`), tham số lambda.
12. Glue với host: tham số/kết quả `long` của method `native` import và `OpaqueReferenceType`/callback (`JSBackend.java:530-560`, `:600-630`); phải là `BigInt` như Wasm.
13. Natives trong `runtime.js` nhận/trả `long`: `Math.min/max(J,J)` (`:53`, `:68`), `Long.toString(J,I)` (`:567`), `Long.parseLong` (`:570`, `parseInt` mất chính xác), `System.currentTimeMillis` (`:4`), `getRandomSeedForDumping` (`:142`), `FileInputStream.skip0` (`:186`).
14. Thư viện OpenJDK dịch lại dùng `long` nội bộ: `Long.toString/hashCode/numberOfLeadingZeros`, `Random` (seed 48-bit), `HashMap<Long,…>`, `String.format("%d")`, `Double.doubleToLongBits` — chỉ đúng khi 1–13 đúng, lỗi lộ ra khi chạy.

Không có hook chung: biểu diễn của `long` phải đổi đồng bộ ở emitter của từng loại node, ở glue host, ở runtime.js và ở chỗ giá trị mặc định; chỗ nào sót thì (với BigInt) ném `TypeError: Cannot mix BigInt and other types` hoặc (với emulation) cho số sai, chỉ khi chương trình đi qua đúng đường đó.

## Ý tưởng A — G10/P4: bản đầu hợp lý sẽ sai ở đâu

(a) Đổi hằng sang `123n` và các toán tử cho node kiểu `LONG` sang BigInt với `BigInt.asIntN(64, …)` → chương trình đơn giản đúng, nhưng: `TypeConversion` l2i/i2l/l2d thiếu `Number()`/`BigInt()` ném `TypeError`; số lần dịch là `int` (Number) trộn với BigInt ném `TypeError`; `newarray(len, 0)` cho `long[]` trả Number → `arr[2] + 1n` ném lỗi; field `long` mặc định `0` (Number).
(b) Natives runtime.js: `Math.min(1n, 2n)` ném `TypeError`; `parseLong` trả Number; `currentTimeMillis` trả Number vào biến BigInt.
(c) d2l/f2l: `BigInt(1e19)` không bão hoà, `BigInt(NaN)` ném `RangeError`, `BigInt(-2.5)` ném `RangeError` (phải `Math.trunc` trước).
(d) Chia: `BigInt` chia cho `0n` ném `RangeError` chứ không phải `ArithmeticException` Java; `Long.MIN_VALUE / -1` phải bằng `Long.MIN_VALUE` (cần `asIntN`).
(e) Boxing/lambda: bảng chuyển đổi với `Long.valueOf$L`; `Long.hashCode`, `equals` của `Long` box; nối chuỗi `"" + x` qua `StringConcatFactory`/`StringBuilder.append(J)` của OpenJDK chạy đúng chỉ khi chia/dư `long` đúng.
(f) Phi/biến: biến `long` khởi tạo `0` trong preamble hàm hay ở `Copy` trộn kiểu.
Mỗi chỗ chỉ lộ khi chạy chương trình đi qua ngữ cảnh đó và so với JVM.

## Kiểm trùng

Xem `TASK.md` (bảng 8 bước) và `dup/`.

## A+ — ngữ cảnh thêm ở backend Wasm và classlib (đường code riêng)

15. Wasm thu hẹp `i2b/i2s/i2c` và `l2b/l2s/l2c`: `convertToType` trong `WasmStructuredControlflowCodeGenerator.java`; mảng `byte/short/char` là `i32_array` (`:1766-1773`) nên giá trị chưa thu hẹp được lưu nguyên.
16. Wasm chia/dư cho 0: `toWasmValue(Div)` `:1882-1898` và `Rem` dùng `div_s/rem_s`; phải tạo `ArithmeticException` (lớp phải được link trong `CompileUnit`) và ném bằng EH từ code sinh ra — hiện không có chỗ nào trong emitter Wasm làm việc này.
17. Wasm `MIN_VALUE / -1` (`int`, `long`): trap của `div_s`.
18. Wasm số thực → nguyên: `I32TruncSF64`, `I64TruncSF64`... (`wasm/ast/`) trap; cần `trunc_sat` (prefix `0xFC`, chưa có trong AST/`BinaryWriter`) hoặc tự sinh kiểm tra.
19. Wasm natives nhận `BigInt`: `wasmruntime.js` `Math.max/min(J)`, `parseLong` radix (`BigInt(parseInt(...))` mất chính xác).
20. Classlib `TLong` (dùng chung hai backend): `hashCode` = `(int) value`, `toHexString` có dấu, `numberOfLeadingZeros` đảo nhánh.
21. JS `int`: `Add/Mul` (chỉ `Copy` vào biến `int` mới `| 0`; nhân lớn mất bit thấp), `Div` `Math.floor` cho số âm, chia cho 0 ra `Infinity/NaN`.

G10 thêm cho Wasm: (g) ném exception từ code sinh ra cần resolve lớp + constructor lúc link, sót thì lỗi lúc dịch hoặc `null` ref lúc chạy; (h) kiểm `y == 0` cho `rem` nhưng quên `MIN % -1` (Wasm `rem_s` không trap, đúng) hay quên `MIN / -1`; (i) thay trunc bằng chuỗi so sánh nhưng sai biên (`2^63` không biểu diễn đúng bằng f64, `-0.0`, `±Infinity` từ `float`); (j) sửa thu hẹp ở `TypeConversion` nhưng quên giá trị đọc từ mảng `byte` qua `i32_array` hoặc compound assignment `b += 1` (`i2b` sau `iadd`).
