# Phân tích rollout

Nguồn: `C:/Users/phuct/Desktop/olympus-project/bytecoder-integer-semantics/rollouts/20261218-050313/stream.jsonl`

## Con số

- Sequence length: **358667** (ngưỡng 500000); cửa sổ: [358667]; compact 0
- 166 tool call, 166 request; context theo tiến độ: 10%: 54K, 25%: 134K, 50%: 230K, 75%: 289K, 100%: 0K
- Loại việc: run 95, edit 59, read 5, build 4, search 2, test 1
- Lần sửa đầu tiên: call 13 (8% tiến độ)
- Chạy test 1 lần, 0 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-20: run 13, build 4, edit 2; sửa /tmp/h/runjs.js, /tmp/h/runwasm.js
2. calls 21-41: run 20, test 1
3. calls 42-62: run 11, edit 10; sửa JSStructuredControlflowCodeGenerator.java, JSBackend.java, runtime.js, /tmp/t/VM.java
4. calls 63-83: edit 14, run 7; sửa TInteger.java, TLong.java, TByte.java, TShort.java
5. calls 84-103: run 9, edit 8, read 2; sửa /tmp/t/wasmruntime.js, /tmp/t/I64Eq.java, wasm/WasmStructuredControlflowCodeGenerator.java, js/JSStructuredControlflowCodeGenerator.java
6. calls 104-124: run 11, edit 7, read 3; sửa ir/ResolvedClass.java, backend/wasm/WasmStructuredControlflowCodeGenerator.java, backend/js/JSBackend.java, VM.java
7. calls 125-145: run 11, edit 10; sửa Quicksort.java, TArrays.java, /tmp/t/Quicksort.java, VM.java
8. calls 146-166: run 13, edit 8; sửa /tmp/t/TThrowable.java, /tmp/t/src/E1.java, /tmp/t/src/E2.java, /tmp/t/src/E3.java

## File agent sửa (29)

- JSStructuredControlflowCodeGenerator.java (5)
- WasmStructuredControlflowCodeGenerator.java (4)
- JSBackend.java (2)
- runtime.js (2)
- TMath.java (2)
- WasmBackend.java (2)
- VM.java (2)
- TInteger.java (1)
- TLong.java (1)
- TByte.java (1)
- TShort.java (1)
- classlib/java.base/src/main/java/de/mirkosertic/bytecoder/classlib/java/lang/TByte.java (1)
- TCharacter.java (1)
- TRandom.java (1)
- TSystem.java (1)
- TDouble.java (1)
- UnaryExpression.java (1)
- ConstExpressions.java (1)
- wasm/WasmStructuredControlflowCodeGenerator.java (1)
- js/JSStructuredControlflowCodeGenerator.java (1)
- wasmruntime.js (1)
- ir/ResolvedClass.java (1)
- backend/wasm/WasmStructuredControlflowCodeGenerator.java (1)
- backend/js/JSBackend.java (1)
- resources/runtime.js (1)
- ngoài repo: /tmp/h/runjs.js, /tmp/h/runwasm.js, /tmp/t/VM.java, /tmp/t/TInteger.java, /tmp/t/src/A1.java, /tmp/t/wasmruntime.js, /tmp/t/I64Eq.java, /tmp/t/src/A2.java, /tmp/t/WasmBackend.java, /tmp/t/src/B1.java, /tmp/t/Quicksort.java, /tmp/t/JSStructuredControlflowCodeGenerator.java, /tmp/t/src/TLong.java, /tmp/t/src/A3.java, /tmp/t/TArrays.java, /tmp/t/TThrowable.java, /tmp/t/src/E1.java, /tmp/t/src/E2.java, /tmp/t/src/E3.java, /tmp/t/src/C1.java

## Môi trường

- cd /app; ls ~/.m2 /root/.m2 2>&1 | head; ls */target 2>/dev/null | head -30; git: Permission denied

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
You've hit your 5-hour limit · resets 11pm (UTC)
```

## Tín hiệu

- SHORT: sequence length 358667 < 500000 (72% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào

