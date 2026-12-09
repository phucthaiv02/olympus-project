# Phân tích rollout

Nguồn: `C:/Users/phuct/Desktop/olympus-project/gotreesitter-injection-ranges/rollouts/20261210-055146/stream.jsonl`

## Con số

- Sequence length: **98188** (ngưỡng 500000); cửa sổ: [98188]; compact 0
- 27 tool call, 26 request; context theo tiến độ: 10%: 27K, 25%: 55K, 50%: 76K, 75%: 87K, 100%: 98K
- Loại việc: run 11, test 9, read 4, build 2, search 1
- Lần sửa đầu tiên: call không có
- Chạy test 9 lần, 2 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-3: read 2, search 1
2. calls 4-6: read 2, run 1
3. calls 7-10: run 4
4. calls 11-13: run 2, test 1
5. calls 14-16: build 2, test 1
6. calls 17-20: test 3, run 1; có test fail
7. calls 21-23: run 2, test 1
8. calls 24-27: test 3, run 1; có test fail

## File agent sửa (0)


## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
`InjectionParser` and `Highlighter` now work out an injected region by the rules of tree-sitter injection queries. The new and existing tests I ran pass. I did not run the Docker parity or core-preset gates that AGENTS.md asks for. The change is in `internal/engine`, not `internal/ccore`.

**What changed**
- **Shared region rules:** both users of injection queries now share one detection function, in the new `internal/engine/injection_regions.go`. It is mainly:
  - The injected region is the content range minus its named children, with one `Range` per remaining piece and correct bytes and points. A content node that is entirely covered by named children injects nothing.
  - `#offset!` on `@injection.content` shifts the range first, and children are subtracted from the shifted range.
  - `(
```

## Tín hiệu

- SHORT: sequence length 98188 < 500000 (20% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào
- NO_EDIT: agent không sửa file nào

