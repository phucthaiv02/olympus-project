# Task: Make int and long arithmetic in the JavaScript and Wasm backends match the JVM (mirkosertic/Bytecoder)

- Repo: https://github.com/mirkosertic/Bytecoder (Apache-2.0, Java, 965 stars)
- Commit: 67bb359669316b3c2a7b1c7a1fd460870179d974 (2026-08-08, "Update Dependabot configuration for dependencies"; HEAD của `master`, nhánh mặc định, clone 2026-12-18). Code của compiler đổi lần cuối 2025-05 ("Maven central migration"); `repo_check.sh`: OK (commit trong 12 tháng).
- Clone: `bytecoder-integer-semantics/Bytecoder` (đầy đủ, `core.autocrlf=false`, origin = GitHub).
- Issue URL: (trống; issue viết cục bộ ở `ISSUE.md`, không đăng)
- Slot lúc chọn: all_used 2/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`: `mirkosertic/Bytecoder,2026-12-17,yes,Apache-2.0,2,50,0,12,`; `slots.sh need mirkosertic/Bytecoder` không in gì, tức còn hạn)
- Title: Make int and long arithmetic in the JavaScript and Wasm backends match the JVM
- Language: java — Category: bugfix
- Status: PILOT (stage 1). Không có test.patch / solution.patch. Next: rollout thử (`local-rollout`); chỉ viết test/solution nếu ≥ 250K.
- Ý tưởng chọn trong 4 ứng viên: `ideation-report.md`. Ban đầu nhắm "long 64-bit trong backend JS" (thư mục cũ `bytecoder-js-long`, đã đổi tên); probe cho thấy backend Wasm cũng sai ở các ngữ cảnh số nguyên khác (thu hẹp kiểu, chia cho 0, `MIN_VALUE / -1`, chuyển số thực → nguyên, natives) nên mở rộng thành một quy tắc chung cho cả hai backend.

## Description (English, `description.md`)

Nguồn tiếng Việt `description_vi.md` (= `desc-vi/description.vi.md`). Dịch bằng gtx (`make_description.py`), bản thô `desc-vi/description.gtx-raw.md`. **Sửa tay** vì gtx làm rơi nguyên cụm: câu đầu mất "`long` in the compiled program give the same results ... (`compile wasm`)." (nối thẳng vào "My program uses"), câu bất biến mất "`int` a true 32-bit ... the values are used.", danh sách ngữ cảnh mất "`char`, and from floating-point values ... return values, boxing, lambdas ... string concatenation."; còn lại sửa: ký tự zero-width (U+200B) trong "values ​​were", "print to" → "print", "which I caught" → "that I catch", "should also be true" → "must also hold", "an `long`/an `native`" → "a". Bản tay dịch sát từng câu tiếng Việt, không thêm ý. Gate `make_description.py description.md --no-translate`: 266 từ, ~9 câu, không flag. Khuôn int128: câu yêu cầu + một ví dụ (không có output đầy đủ cho mọi ngữ cảnh), bất biến rộng + danh sách ngữ cảnh ở mức nhóm, oracle ngoài (`java`), không đoạn loại trừ ("Không loại trừ sớm").

> Modify Bytecoder so that calculations on `int` and `long` in the compiled program give the same results as when running on the JVM, with both the JavaScript backend (`compile js`) and the Wasm backend (`compile wasm`). My program uses `long` for IDs, timestamps and hashes, and uses `byte`, `short` and `char` when reading binary data. After compiling, many of the printed values are different from the JVM, and there are places where the program stops completely instead of throwing an exception that I catch. For example, `System.out.println(1L << 40)` must print `1099511627776`, and `x / y` with `y` equal to 0 must throw `ArithmeticException` as on the JVM.
>
> For users, `int` and `long` are normal Java primitive types, so `long` must be a true 64-bit signed integer and `int` a true 32-bit signed integer, following the Java rules everywhere the values are used. These are constants, arithmetic and bitwise operations, comparisons, conversions between numeric types (including to `byte`, `short` and `char`, and from floating-point values that are too large or NaN), fields, array elements, parameters and return values, boxing, lambdas and method references, and string concatenation. This must also hold in the standard library classes that work with integers, for example `Long`, `Math`, `System.currentTimeMillis` and `java.util.Random`.
>
> When a `long` value crosses the boundary with JavaScript, for example as a parameter or return value of a `native` method imported from the host, the JavaScript side receives and returns a `BigInt` on both backends.
>
> A program that only computes with integers must print exactly what it prints when run with `java`, even if the calculation throws an exception.

## Hành vi hiện tại đã chạy

Image `1740ff5ac939` (cùng commit; Dockerfile chỉ thiếu dòng `chown` so với image cuối `da02f01aca26` trong `image.json`), container `--memory 1200m --cpus 2 --network none -u 1000:1000`. `probes/run.sh`: mỗi `probes/src/<Name>.java` được `javac`, chạy bằng `java`, dịch bằng `bytecoder-cli ... compile js` và `compile wasm`, chạy bằng node 24, diff với JVM; output `probes/out/<Name>.{jvm,js,wasm}` + `.diff`, log `probes/run-log-*.txt`. Mọi giá trị đi qua method `v(...)` để javac không gấp hằng.

| Ngữ cảnh | Probe (dòng) | JVM | JS @ 67bb359 | Wasm @ 67bb359 | Code liên quan (đã mở đọc) |
|---|---|---|---|---|---|
| hằng `long` > 2^53, `MIN_VALUE` | `LongArith` `const` | `9007199254740993 -9223372036854775808` | `9007199254740992 -9223372036854776000` | đúng | `JSStructuredControlflowCodeGenerator.java:1203` in `node.value` |
| cộng/nhân tràn `long` | `LongArith` `add`,`mul`,`loop`,`fnv` | `-9223372036854775808`, `1`, `-445083024694424541`, `-6615550055289275125` | `9223372036854776000`, `8.5e+37`, `2.76e+101`, `2.29e+21` | đúng | `writeExpression(Add/Mul)` `:1063,:2026` |
| chia/dư `long` âm, `MIN/-1` | `LongArith` `div`,`rem` | `-3 ... -9223372036854775808`, `-1 3` | `-4 ... 9223372036854776000`, `-1 2` | `MIN/-1`: trap `RuntimeError: divide result unrepresentable` | `Div` `Math.floor` `:2034`; Wasm `i64.div_s` `WasmStructuredControlflowCodeGenerator.java:1882-1898` |
| dịch bit `long` (count ≥ 32, 6 bit thấp) | `LongArith` `shl`,`shr`,`ushr` | `1099511627776 -9223372036854775808 1 2`, `... 1073741823`, `... 15` | `256 -2147483648 1 2`, `... 0`, `2147483647 15` | đúng | `SHL/SHR/USHR` `:1033-1047,:1223` |
| bit `and/or/xor` `long` | `LongArith` `and` | `281470681808895 ... 1125902906842624 ... -9223372036854775808` | `0 ... -1294705152 ... -1` | đúng | `And/Or/XOr` |
| so sánh `long` gần nhau | `LongArith` `cmp` | `ne -1` | `eq 0` | đúng | `NumericalTest` `:1247`, `Cmp` |
| field `long` (static, instance) | `LongArith` `fields` | `81985529216486895 -9141386507638288912` | mất chính xác | đúng | `JSBackend` khung class |
| chia cho 0 (`int`/`long`, `/` và `%`) | `Traps` `idiv0..lrem0` | `ArithmeticException: / by zero` ×4 | `Infinity`, `NaN` | trap `RuntimeError: divide by zero` (chương trình dừng) | JS `Div/Rem`; Wasm `i32/i64.div_s/rem_s`, không có chỗ nào ném exception Java từ code sinh ra |
| `int` tràn/nhân/chia âm | `IntArithNoTrap` `add`,`mul`,`div` | `-2147483648`, `1 -1269753379`, `-3 -3` | `2147483648`, `0 -122326233310755`, `-4 -4` | đúng | JS `Add/Mul/Div` (chỉ `Copy` vào biến `int` mới `| 0`, `:1788-1810`) |
| thu hẹp `int`→`byte/short/char`, mảng `byte` | `IntArithNoTrap` `narrow`,`bytes` | `-56 4464 65535`, `-1 0` | `200 70000 -1`, `255 256` | `200 70000 -1`, `255 256` | JS `TypeConversion` `:1017` (chỉ `INT/LONG`); Wasm `convertToType`, mảng `byte/short/char` là `i32_array` (`:1766-1773`) |
| `long`→`byte/short/char`, `l2f` | `LongConvNoTrap` `l2b`, `l2d` | `121 57209 -8327`, `l2f 1.23456788E14` | `-2045911175` ×3 | `-2045911175` ×3; `l2f` in `123456788103168` | như trên |
| số thực → `int`/`long` (quá lớn, NaN, ±Infinity) | `Traps` `d2i`,`d2l`; `LongConv` `d2l`,`f2l` | bão hoà: `2147483647 -2147483648 0 2147483647`, `9223372036854775807 ...` | `1410065408 -1410065408 0 0`, `-1981284352 1981284352 0 0` (`| 0`) | trap `RuntimeError: float unrepresentable in integer range` | JS `TypeConversion`; Wasm `i32/i64.trunc_f64_s` (`wasm/ast/I32TruncSF64.java` ...), AST không có lệnh `trunc_sat` |
| `i2l` rồi `>>>` | `LongConvNoTrap` `i2l` | `-5 9223372036854775805` | `-5 2147483645` | đúng | JS `USHR` |
| boxing `Long`, `hashCode`, `equals` | `LongConvNoTrap` `box` | `... -1484362781 -256 true` | `... -1506742112 0 1` | `... -1506742104 0 1` | classlib `TLong.hashCode` = `(int) value` (`classlib/java.base/.../java/lang/TLong.java`) — sai ở cả hai |
| `Long.toHexString(-1)`, `parseLong` radix 16 / `MIN_VALUE` | `LongConvNoTrap` `str`,`parse` | `ffffffffffffffff`, `-9223372036854775808 9223372036854775807 123456789012345678` | `-1`, `-9223372036854776000 9223372036854776000 123456789012345680` | `-1`, `... -9223372036854775808 123456789012345680` | `TLong.toHexString` gọi `toString(v,16)` có dấu; natives `runtime.js:566-572` (`parseInt`), `wasmruntime.js:619` (`BigInt(parseInt(...))`) |
| `Long.bitCount/numberOfLeadingZeros/numberOfTrailingZeros` | `LongConvNoTrap` `bits` | `64 23 40` | `40 64 64` | `64 55 40` | `TLong.numberOfLeadingZeros` (nhánh `x == 0` đảo) + emitter JS |
| `Double.doubleToLongBits/longBitsToDouble` | `LongConvNoTrap` `dbits` | `4609434218613702656 3.14159...` | `0 0` | đúng | natives/intrinsic JS |
| `Math.abs/max/min(long)`, `floorDiv/floorMod` | `LongConvNoTrap` `math` | `9223372036854775807 1099511627776 -1152921504606846976 -4 2` | `9223372036854776000 ... -5 5` | crash `TypeError: Cannot convert a BigInt value to a number` (native `Math.max` nhận BigInt) | `runtime.js:53,68`, `wasmruntime.js` (`J$max$J$J`), `TMath` |
| `StringBuilder.append(long)`, lambda `LongUnaryOperator`, `Supplier<Long>` | `LongConvNoTrap` `sb`,`lambda`,`supplier` | `4611686018427387904`, `-1709010505470836729`, `36028797018963968` | `4611686018427388000`, `35184477641948266000`, `36028797018963970` | chưa tới (crash ở `math`) | `typeConverterFunction` `:666-700` |
| `java.util.Random(42)` | `LongConvNoTrap` `random` | `-1170105035 1008396158678580193 84 0.30871945533265976` | `1762297571 -99608576 0 0.2318...` | chưa tới | OpenJDK `Random` (seed 48-bit `long`) |
| `long` trong `HashMap`, `currentTimeMillis` | `LongConvNoTrap` `map`,`time` | `ab 2`, `ok ok` | `ab 2`, `ok ok` (đúng nhờ khoá chỉ 2^40, so khoảng) | chưa tới (crash ở `math`) | |
| đã giống JVM ở cả hai (giữ) | `LongArith` `sub`, `neg`; `IntArithNoTrap` `rem`,`shl`,`hash`; `LongConvNoTrap` `l2i`,`arr` | | | | |

Ngoài phạm vi, ghi lại để test tránh: in `float`/`double` (`Float/Double.toString`) khác JVM ở cả hai backend (`FloatSem`: JS `0.30000000000000004`, Wasm `0.30000001192092896`); `boolean` trong nối chuỗi in `0/1` ở cả hai (`"cmp " + (a > b)`); `String.format` không có trong backend JS (`TypeError ... format ... is not a function`); `Long.toBinaryString`, `Long.reverse` không có trong classlib (`No such method` lúc dịch).

## Kiểm trùng (2026-12-18)

| # | Kiểm tra | Từ khoá / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code trong repo | `code_check.sh` `BigInt`, `PrimitiveLong`, `Math.imul`, `Math.trunc`, `BigInt64Array` (`dup/code_check.txt`); đọc emitter JS/Wasm | chưa làm. `BigInt` chỉ ở `wasmruntime.js` (ranh giới JS của Wasm). Backend JS in hằng `long` thành số thường, chuyển kiểu sang `int/long` sinh `| 0`; Wasm không ném exception Java nào từ code sinh ra, không có `trunc_sat`. Manual nêu giới hạn `long` ở JS và hứa dùng BigInt | `JSStructuredControlflowCodeGenerator.java:1017-1025,1203-1205`; `manual/content/chapter-1/page-1-f.md:88-95` |
| 2 | bị gỡ có chủ đích | như trên (commit thêm/gỡ) | không. `BigInt64Array` chỉ trong natives `doubleToLongBits` của backend JS cũ, gỡ cùng backend cũ (ef7fb711e 2023-01-31 "Removed old JS backend", 76c5c832c "Deletion of old code"); `Math.imul` chỉ ở relooper/Wasm cũ (2017–2019) | `git show ef7fb711e`, `git show 76c5c832c` |
| 3 | PR theo từ khoá | `dup_search.sh` 8 cụm: long, BigInt, 64-bit, 53-bit, precision, Long.MAX_VALUE, shift, javascript long (`dup/dup_search.txt`) | không có PR nào (PR mở chỉ là dependabot) | `dup/dup_search.txt` |
| 4 | code của PR khác | `pr_code_check.sh --limit 300 --grep BigInt --grep Math.imul --grep PrimitiveLong` trên `backend/js`, `runtime.js` (`dup/pr_code_check.txt`) | 9 PR merged chạm các file (2023); dòng thêm có `BigInt` duy nhất ở `wasmruntime.js` (#858), `PrimitiveLong` chỉ là import (#895). Không PR nào đổi biểu diễn số nguyên | `dup/pr_code_check.txt` |
| 5 | issue tương tự | `issue_check.sh show` #265, #499, #626 (`dup/issue_check.txt`) | #265 "Use BigInt in JS backend for JVM long datatype" (maintainer mở 2019) đóng `not_planned` 2023-03-29: "The new Bytecoder release uses BigInt for JS and Wasm backends" — probe cho thấy backend JS hiện tại không dùng BigInt cho `long`. #499 (Long.toString radix, backend cũ, "no further feedback"), #626 ("divide Long.MAX_VALUE by any number produces zero (WASM)", backend cũ, "no further feedback"). Không PR | `dup/issue_check.txt` |
| 6 | quyết định thiết kế | manual, README | không bác; manual hứa "once JavaScript BigInt will be supported by all major browsers, Bytecoder will use BigInt as a substitute for the JVM long datatype" | `manual/content/chapter-1/page-1-f.md:88-95` |
| 7 | hệ sinh thái / fork | 15 fork push sau 2023-06: fairhopeweb, monflabs-forks (0 ahead), goudarpraveengoudar (1 commit workflow), bertung, simei2k (behind); nhánh của repo `#869`, `#904`, `#913`, `WasmStringConcatFix` (1 commit mỗi nhánh, không liên quan) | không có bản cài đặt nào. Ngoài hệ sinh thái: TeaVM/GWT/J2CL có emulation `long` nhưng IR/emitter/runtime khác hẳn | `gh api repos/.../compare/...`, `gh api .../forks` |
| 8 | project này | `grep -ril bytecoder */TASK.md` | không có task Bytecoder nào khác | (trống) |

## Các tầng phải sửa (file đã mở đọc)

1. Emitter JS: `core/src/main/java/de/mirkosertic/bytecoder/core/backend/js/JSStructuredControlflowCodeGenerator.java` — hằng `PrimitiveLong`, `Add/Sub/Mul/Div/Rem/Neg`, `SHL/SHR/USHR`, `And/Or/XOr`, `NumericalTest`/`Cmp`, `TypeConversion` (mọi cặp kiểu, kể cả thu hẹp và số thực → nguyên), `Copy`/phi, `NewArray` (mặc định `long[]`), `typeConverterFunction` cho lambda/indy (`Long.valueOf$L`), ném `ArithmeticException`.
2. Khung class/glue JS: `core/.../backend/js/JSBackend.java` — field `long` mặc định, import/export với host (`native`, `OpaqueReferenceType`, callback) cho `long` là `BigInt`.
3. Runtime JS: `core/src/main/resources/runtime.js` — natives `long` (`Math.min/max(J)`, `Long.toString(J,I)`, `parseLong`, `currentTimeMillis`, ...), `bytecoder.newarray`.
4. Emitter Wasm: `core/.../backend/wasm/WasmStructuredControlflowCodeGenerator.java` (+ `WasmBackend.java`) — thu hẹp `i2b/i2s/i2c/l2*`, chia/dư cho 0 → `ArithmeticException` (tạo và ném exception Java từ code sinh ra; lớp phải được link), `MIN / -1`, số thực → nguyên bão hoà.
5. AST/encoder Wasm: `core/.../backend/wasm/ast/` — không có lệnh `i32/i64.trunc_sat_f32/f64_s` (prefix `0xFC`); thêm node + text/binary writer, hoặc tự sinh chuỗi so sánh.
6. Runtime Wasm: `core/src/main/resources/wasmruntime.js` — natives nhận `BigInt` (`Math.max/min(J)` crash, `parseLong` radix qua `parseInt`).
7. Classlib dùng chung: `classlib/java.base/src/main/java/de/mirkosertic/bytecoder/classlib/java/lang/TLong.java` (`hashCode`, `toHexString`, `numberOfLeadingZeros`), `TMath.java` (natives `long`).

Mẫu có sẵn để chép: không có emulation `long` nào trong repo; `wasmruntime.js` có vài native trả `BigInt(...)` (ranh giới). Hai backend là hai đường code riêng (Number/BigInt trong JS, lệnh `i32/i64` trong Wasm), sửa ở backend này không chép được sang backend kia. G1 RISK thấp.

## Hành vi test cần phủ (mỗi dòng một chương trình, chạy JS và Wasm, so stdout với `java`)

- hằng `long` lớn, cộng/trừ/nhân tràn, vòng lặp hash (FNV, `31*h`), `int` tràn và nhân lớn
- chia/dư âm, `MIN_VALUE / -1`, chia/dư cho 0 → `ArithmeticException` bắt được (`int`, `long`)
- dịch bit với count ≥ 32 / ≥ 64 / âm, `>>>` trên số âm; `and/or/xor`
- so sánh và `Long.compare` gần nhau trên 2^53
- chuyển kiểu: `i2l`, `l2i`, `l2b/l2s/l2c`, `i2b/i2s/i2c`, `d2i/d2l/f2i/f2l` (lớn, NaN, ±Infinity), `l2d/l2f` (in qua so sánh/bit, không in số thực)
- field static/instance, mảng `long[]`/`byte[]` (mặc định, ghi/đọc), tham số/trả về, phi trong vòng lặp
- boxing `Long` (`hashCode`, `equals`, `HashMap<Long,…>`), lambda `LongUnaryOperator`, `Supplier<Long>`, method reference
- nối chuỗi và `StringBuilder.append(long)`
- thư viện: `Long.toString/toHexString/parseLong/bitCount/numberOfLeading/TrailingZeros/hashCode`, `Math.abs/max/min/floorDiv/floorMod(long)`, `Double.doubleToLongBits`, `Random(seed)`, `System.currentTimeMillis` (khoảng hợp lý)
- ranh giới JS: method `native` import nhận/trả `long` là `BigInt` (JS và Wasm)

## Mệnh đề yêu cầu (~12)

1 phép tính `int`/`long` cho cùng kết quả như JVM; 2 ở backend JS; 3 ở backend Wasm; 4 `long` 64-bit có dấu, `int` 32-bit có dấu; 5 hằng, phép toán số học và bit, so sánh; 6 chuyển đổi giữa kiểu số, kể cả `byte/short/char`; 7 từ số thực quá lớn hay NaN; 8 field, mảng, tham số/trả về; 9 boxing, lambda, method reference, nối chuỗi; 10 thư viện chuẩn (`Long`, `Math`, `currentTimeMillis`, `Random`); 11 ranh giới JS là `BigInt` ở cả hai backend; 12 in giống `java`, kể cả khi ném exception (chia cho 0 → `ArithmeticException`).

## Cổng G1–G15

| # | Kết luận | Bằng chứng |
|---|---|---|
| G1 mẫu trong repo | RISK (thấp) | vài native `BigInt(...)` trong `wasmruntime.js`; không có emulation `long` hay `trunc_sat`/ném exception từ code sinh ra để chép |
| G2 port từ tham chiếu | RISK (thấp) | BigInt là built-in của JS; quy tắc JLS 15.17/5.1.3 là đặc tả, không phải cài đặt; phải gắn vào IR riêng ở hàng chục chỗ |
| G3 PR/nhánh làm cùng | PASS | không PR, nhánh hay fork nào (kiểm trùng 3, 4, 7) |
| G4 all_used > 0 | RISK | 2/50 bài ẩn; "long trong JS" là giới hạn manual nêu, có thể đã có bài nhắm vào. Phần Wasm (trap, thu hẹp) không được nêu ở đâu |
| G5 obvious gap / test suite chính thức | RISK | giới hạn JS nêu trong manual/#265; test của repo (`LongMathTest`, `TypeConversionTest`...) chạy qua Selenium nên không chạy được offline, và không phủ các ngữ cảnh probe sai |
| G6 ≥ 3 tầng | PASS | 7 tầng: emitter JS, glue JS, runtime JS, emitter Wasm, AST Wasm, runtime Wasm, classlib `TLong/TMath` |
| G7 phạm vi hành vi | PASS (RISK vừa) | một quy tắc (số nguyên Java ở cả hai backend) + nhóm ngữ cảnh + ranh giới BigInt; 266 từ, ~12 mệnh đề. Rủi ro "too many requirements" vì phủ hai backend |
| G8 repo nổi tiếng | PASS | 965 sao, 2/50 |
| G9 thư viện nền làm sẵn | PASS | không có thư viện nền; classlib OpenJDK (`Random`, `StringBuilder`) chỉ đúng khi codegen đúng — là ngữ cảnh kiểm, không làm hộ |
| G10 lần thử đầu sai | PASS (dự đoán, chưa đo bằng rollout) | `ideation-report.md` mục G10/P4: JS — TypeError trộn BigInt/Number ở chuyển kiểu, số lần dịch, `long[]`/field mặc định, natives, phi; `BigInt(NaN)`/`BigInt(-2.5)` ném `RangeError`; `0n` chia ném `RangeError`. Wasm — ném `ArithmeticException` cần link lớp + gọi constructor từ code sinh ra; `trunc_sat` không có trong AST; natives nhận BigInt. Classlib — `TLong` sai ở cả hai, chỉ lộ khi so với JVM |
| G11 một chiều hay phối hợp | PASS | đổi biểu diễn `long` ở JS buộc emitter, runtime, glue thống nhất; ném exception từ Wasm cần linker + codegen + EH phối hợp |
| G12 prechecks | n/a | chưa push (pilot) |
| G13 ≥ 6 ngữ cảnh, không hook chung | PASS | 20 dòng probe sai (bảng trên), qua ≥ 12 đường code riêng ở 7 tầng; không có hàm chung cho "giá trị số nguyên" ở bất kỳ backend nào |
| G14 vòng thử đắt | PASS (vừa) | đo trong image (`--memory 1200m --cpus 2`, máy đang có 2 rollout khác): sửa một file `core` → `mvn -o -q -T 1 install -DskipTests -pl core,cli` 26–55 s (26 s trên image cuối, uid 1000); `compile js` một probe 5,4–16,3 s (lần đầu trong container chậm hơn), node 0,15–1,7 s; `compile wasm` tương tự; `java` ~1 s → một vòng ≈ 40–90 s (cả hai backend ≈ 55–110 s). Nhanh hơn llgo (phút), chậm hơn gopherjs (~35 s) |
| G15 oracle ngoài | PASS | JVM (`java`, OpenJDK 17 trong image). Description chỉ đưa hai ví dụ (`1L << 40`, chia cho 0); kết quả các ngữ cảnh khác chỉ biết bằng chạy `java` |

## Rủi ro

- Độ dài run chưa đo (dự đoán sai 12/12). Nguy cơ ngắn: agent chọn BigInt và đi lần lượt từng `writeExpression` trong một file (emitter JS ~2.3K dòng) — nhưng các chỗ trộn kiểu, natives, glue, Wasm trap/`trunc_sat` và `TLong` chỉ lộ khi chạy.
- Nguy cơ quá khó / 0 lần giải: phạm vi hai backend + classlib rộng; nếu rollout cho thấy agent không xong được thì Mode B thu hẹp (ví dụ bỏ ranh giới BigInt, hoặc bỏ phần `TLong` thư viện).
- Scope Gate: 2/50 bài ẩn; #265 là issue của maintainer về đúng ý (BigInt cho `long` ở JS).
- Fairness: test phải tránh in `float/double`, `boolean` trong nối chuỗi, `String.format` (khác JVM vì lý do ngoài task, xem trên); `currentTimeMillis` chỉ so khoảng.
- Dockerfile: bản đầu (chỉ `chmod -R a+rwX`) build được (image `1740ff5ac939`), nhưng với uid 1000 trên `/app` của root, `mvn -o install -pl core,cli` (không `clean`) lỗi `maven-resources-plugin ... wasmruntime.js: Operation not permitted` (đặt timestamp cho file của người khác); `mvn clean install` thì chạy (56 s). Harness `local-rollout` tự `chown -R model /app` nên không bị, nhưng platform chưa chắc → thêm `chown -R 1000:1000 /app /opt/m2` vào cùng lệnh `RUN`. Một lần build lại (cùng Dockerfile cũ, 03:45–03:56, máy đang chạy 2 rollout) FAIL ở bước `mvn` mà `-q` của `task_image.sh` không cho thấy lý do (`image-build-retry-failed.log`); cần để ý ở stage build image của platform.
- Môi trường: test của repo cần Selenium/Testcontainers (không chạy offline) — test của task phải tự chạy CLI + node như `probes/run.sh`. Node 24 trong base image chạy được Wasm GC + EH (đã chạy `compile wasm` thành công).
