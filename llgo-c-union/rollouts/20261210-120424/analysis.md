# Phân tích rollout

Nguồn: `C:/Users/Tes/Desktop/ADK/olympus/llgo-c-union/rollouts/20261210-120424/stream.jsonl`

## Con số

- Sequence length: **259330** (ngưỡng 500000); cửa sổ: [259330]; compact 0
- 128 tool call, 133 request; context theo tiến độ: 10%: 69K, 25%: 130K, 50%: 182K, 75%: 227K, 100%: 259K
- Loại việc: run 78, build 21, test 10, read 7, edit 7, search 4, plan 1
- Lần sửa đầu tiên: call 46 (36% tiến độ)
- Chạy test 10 lần, 4 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-16: run 9, read 4, search 2
2. calls 17-32: run 12, build 4
3. calls 33-48: run 11, build 4, edit 1; sửa /tmp/u2/go.mod, /tmp/u2/wrap/wrap.c, /tmp/u2/main.go
4. calls 49-64: run 11, build 4, edit 1; sửa runtime/internal/lib/reflect/call_bridge_ffi.go
5. calls 65-80: run 10, build 4, edit 2; sửa ssa/type.go, /tmp/u4/main.go
6. calls 81-96: run 13, edit 1, build 1; sửa /tmp/u4/../u6/main.go, /tmp/u4/../u6/go.mod
7. calls 97-112: run 7, test 5, build 2; sửa /tmp/cold.sh; có test fail
8. calls 113-128: run 5, test 4, read 2; sửa /tmp/u9/main.go; có test fail

## File agent sửa (2)

- runtime/internal/lib/reflect/call_bridge_ffi.go (1)
- ssa/type.go (1)
- ngoài repo: /tmp/u2/go.mod, /tmp/u2/wrap/wrap.c, /tmp/u2/main.go, /tmp/u4/main.go, /tmp/u4/../u6/main.go, /tmp/u4/../u6/go.mod, /tmp/cold.sh, /tmp/u9/main.go

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
The `cl` package's tests still don't pass in this sandbox, and the cause is the same one. A second test, `TestSIMDMidwayCodegen`, also panics on the blocked WASI SDK download. That panic kills the whole `cl` run before the remaining tests finish, so I can't confirm the rest of `cl` passes with my change.

- **Failing `cl` tests:** `TestRunAndTestFromTestgo` (first run) and `TestSIMDMidwayCodegen` (second run). Both panic on `failed to download WASI SDK … Filtered`, a network block. Neither failure involves unions.
- **What did pass:**
  - The `ssa`, `ssa/abi` and `ssa/ssatest` suites.
  - `cl/cltest` and `cl/blocks`.
  - My new `ssa` and `cl` union tests.
  - Both `test/union` fixtures. The C-comparison fixture runs on linux/amd64.
- **`go vet`:** the only complaint in `cl`, `ssa` and `tes
```

## Tín hiệu

- SHORT: sequence length 259330 < 500000 (52% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào
- NARROW: chỉ sửa 2 file → thay đổi quá hẹp

