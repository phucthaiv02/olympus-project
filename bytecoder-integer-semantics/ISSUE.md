# int/long arithmetic in compiled JavaScript and Wasm differs from the JVM

(Issue viết cục bộ, không đăng lên GitHub.)

## Tôi đang muốn làm gì

Tôi dịch một chương trình Java dùng `long` cho ID, timestamp và hash (FNV, `java.util.Random` có seed), và dùng `byte`/`short`/`char` khi đọc dữ liệu nhị phân, sang JavaScript (`bytecoder-cli compile js`) và sang Wasm (`compile wasm`), rồi chạy bằng node. Chương trình chạy, nhưng nhiều giá trị số nguyên khác với JVM, và ở Wasm có chỗ chương trình dừng hẳn (trap) thay vì ném exception Java mà tôi bắt bằng `try/catch`.

## Ví dụ nhỏ

```java
public class Main {
    static long v(long x) { return x; }
    static int vi(int x) { return x; }
    public static void main(String[] args) {
        System.out.println(v(1L) << vi(40));          // JVM 1099511627776
        System.out.println(v(9007199254740993L) + 1); // JVM 9007199254740994
        System.out.println((byte) vi(200));           // JVM -56
        System.out.println(v(-7L) / v(2L));           // JVM -3
        try {
            System.out.println(vi(5) / vi(0));
        } catch (ArithmeticException e) {
            System.out.println("caught " + e.getMessage()); // JVM caught / by zero
        }
    }
}
```

- JS: `256`, `9007199254740992`, `200`, `-4`, `Infinity`.
- Wasm: dòng 1, 2, 4 đúng; `(byte) 200` in `200`; chia cho 0 dừng chương trình với `RuntimeError: divide by zero`.
- Chi tiết từng ngữ cảnh: bảng "Hành vi hiện tại" trong `TASK.md`, probe ở `probes/`.

## Hành vi mong đợi

`int` là số nguyên có dấu 32-bit và `long` là số nguyên có dấu 64-bit đúng như JLS, ở cả hai backend: hằng, phép toán, so sánh, chuyển đổi kiểu (kể cả thu hẹp sang `byte/short/char` và số thực → nguyên bão hoà), field, mảng, tham số, boxing, lambda, nối chuỗi và các lớp thư viện (`Long`, `Math`, `Random`, `currentTimeMillis`) cho cùng kết quả như JVM; chia/dư cho 0 ném `ArithmeticException`. Ở ranh giới với JavaScript (method `native` import từ host), `long` là `BigInt`, như backend Wasm vốn có theo WebAssembly JS API.

## Vì sao hành vi mong đợi suy ra được từ repo

- Mục tiêu của Bytecoder là dịch bytecode JVM với ngữ nghĩa của JVM; test của repo (`core/src/test/.../LongMathTest.java`, `TypeConversionTest.java`, `SimpleMathTest.java`) chạy cùng method trên JVM, JS và Wasm và mong cùng kết quả.
- Manual (`manual/content/chapter-1/page-1-f.md`): "once JavaScript BigInt will be supported by all major browsers, Bytecoder will use BigInt as a substitute for the JVM long datatype." Issue #265 "Use BigInt in JS backend for JVM long datatype" (maintainer mở 2019, đóng 2023 với lời "The new Bytecoder release uses BigInt for JS and Wasm backends"), nhưng emitter JS hiện tại vẫn sinh số JS thường.
- `wasmruntime.js` đã dùng `BigInt` cho `long` ở ranh giới JS (`BigInt(Date.now())`), nên quy ước BigInt cho JS là nhất quán với backend Wasm.
