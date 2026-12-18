# Phân tích rollout

Nguồn: `C:/Users/phuct/Desktop/olympus-project/cfr-local-classes/rollouts/20261218-040619/stream.jsonl`

## Con số

- Sequence length: **440558** (ngưỡng 500000); cửa sổ: [370757,69801]; compact 1
- 228 tool call, 228 request; context theo tiến độ: 10%: 82K, 25%: 161K, 50%: 265K, 75%: 347K, 100%: 70K
- Loại việc: run 111, build 66, edit 20, read 19, search 6, test 5, git 1
- Lần sửa đầu tiên: call 4 (2% tiến độ)
- Chạy test 5 lần, 0 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-28: read 14, run 6, search 4; sửa /tmp/t/run.sh
2. calls 29-57: run 19, build 6, edit 1; sửa entities/Method.java, entities/ClassFile.java
3. calls 58-85: run 13, build 13, read 1; sửa bytecode/analysis/opgraph/op4rewriters/ScopeHidingVariableRewriter.java
4. calls 86-114: run 17, build 10, edit 2; sửa bytecode/CodeAnalyserWholeClass.java, entities/classfilehelpers/ClassFileDumperInterface.java, entities/classfilehelpers/ClassFileDumperEnum.java, entities/ClassFile.java
5. calls 115-142: run 11, build 11, edit 6; sửa bytecode/analysis/opgraph/Op02WithProcessedDataAndRefs.java, bytecode/analysis/types/MethodPrototype.java, bytecode/analysis/opgraph/op4rewriters/LocalClassCaptureRewriter.java, /tmp/t5/src/P2.java
6. calls 143-171: run 13, build 10, test 3; sửa /tmp/t8/src/P3.java
7. calls 172-199: run 12, build 8, edit 5; sửa /tmp/t11/src/P4.java, bytecode/analysis/parse/expression/MemberFunctionInvokation.java, /tmp/t12/src/P5.java, /tmp/t13/src/P6.java
8. calls 200-228: run 20, build 6, edit 2; sửa /tmp/t13/src/P6.java, /tmp/t14/src/Q.java

## File agent sửa (11)

- entities/ClassFile.java (2)
- entities/Method.java (1)
- bytecode/analysis/opgraph/op4rewriters/ScopeHidingVariableRewriter.java (1)
- bytecode/CodeAnalyserWholeClass.java (1)
- entities/classfilehelpers/ClassFileDumperInterface.java (1)
- entities/classfilehelpers/ClassFileDumperEnum.java (1)
- bytecode/analysis/types/InnerClassInfoUtils.java (1)
- bytecode/analysis/opgraph/Op02WithProcessedDataAndRefs.java (1)
- bytecode/analysis/types/MethodPrototype.java (1)
- bytecode/analysis/opgraph/op4rewriters/LocalClassCaptureRewriter.java (1)
- bytecode/analysis/parse/expression/MemberFunctionInvokation.java (1)
- ngoài repo: /tmp/t/run.sh, /tmp/t5/src/P2.java, /tmp/t8/src/P3.java, /tmp/t11/src/P4.java, /tmp/t12/src/P5.java, /tmp/t13/src/P6.java, /tmp/t14/src/Q.java

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
The `ecj_8` corpus run finished. Its diff against the original-code baseline only removes `javac` errors and adds none. The removed errors are in the `InnerClassTest23_Strobel`, `InnerClassTest23_c` and `InnerClassTest44` outputs. There are no new errors on `java_8`, `java_16` or `ecj_8`.

I didn't re-run the other corpora (`ojava_8`, `java_6`, `java_10`, `java_12`, `java_13`, `java_14`).

Nothing is committed.
```

## Tín hiệu

- SHORT: sequence length 440558 < 500000 (88% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào

