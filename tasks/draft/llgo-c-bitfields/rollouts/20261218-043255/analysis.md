# Phân tích rollout

Nguồn: `C:/Users/phuct/Desktop/olympus-project/llgo-c-bitfields/rollouts/20261218-043255/stream.jsonl`

## Con số

- Sequence length: **403830** (ngưỡng 500000); cửa sổ: [367533,36297]; compact 1
- 168 tool call, 167 request; context theo tiến độ: 10%: 76K, 25%: 154K, 50%: 240K, 75%: 311K, 100%: 0K
- Loại việc: run 89, build 43, test 21, edit 12, read 2, search 1
- Lần sửa đầu tiên: call 49 (29% tiến độ)
- Chạy test 21 lần, 8 lần có lỗi; lần cuối còn lỗi

## Diễn tiến

1. calls 1-21: run 18, build 1, read 1
2. calls 22-42: run 12, build 6, test 3; có test fail
3. calls 43-63: build 14, run 6, edit 1; sửa bitfield.go, package.go
4. calls 64-84: run 17, build 3, edit 1; sửa alg.go
5. calls 85-105: build 8, run 6, edit 5; sửa bitfield_target.go, type.go, /tmp/c1/go.mod, /tmp/c1/main.go
6. calls 106-126: run 13, build 5, edit 3; sửa /tmp/fz/gen.py, value.go, type.go
7. calls 127-147: run 10, test 7, edit 2; sửa /tmp/b3/out.txt, ssa/bitfield.go
8. calls 148-168: test 9, run 7, build 4; có test fail

## File agent sửa (7)

- type.go (2)
- bitfield.go (1)
- package.go (1)
- alg.go (1)
- bitfield_target.go (1)
- value.go (1)
- ssa/bitfield.go (1)
- ngoài repo: /tmp/c1/go.mod, /tmp/c1/main.go, /tmp/r1/go.mod, /tmp/r1/main.go, /tmp/e1/go.mod, /tmp/e1/main.go, /tmp/fz/gen.py, /tmp/b3/out.txt

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
You've hit your 5-hour limit · resets 11pm (UTC)
```

## Tín hiệu

- SHORT: sequence length 403830 < 500000 (81% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào

