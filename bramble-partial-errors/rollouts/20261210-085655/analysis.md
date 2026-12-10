# Phân tích rollout

Nguồn: `C:/Users/Tes/Desktop/ADK/olympus/bramble-partial-errors/rollouts/20261210-085655/stream.jsonl`

## Con số

- Sequence length: **52271** (ngưỡng 500000); cửa sổ: [52271]; compact 0
- 13 tool call, 13 request; context theo tiến độ: 10%: 19K, 25%: 32K, 50%: 46K, 75%: 50K, 100%: 52K
- Loại việc: run 7, test 6
- Lần sửa đầu tiên: call không có
- Chạy test 6 lần, 2 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-1: run 1
2. calls 2-3: run 2
3. calls 4-4: run 1
4. calls 5-6: test 1, run 1
5. calls 7-8: run 1, test 1; có test fail
6. calls 9-9: test 1; có test fail
7. calls 10-11: run 1, test 1
8. calls 12-13: test 2

## File agent sửa (0)


## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
The gateway now keeps the data from a service response that also contains `errors`. The client gets every other field, and the errors are reported at the right paths. `go test ./...` and `go vet` pass. `gofmt` flags `server_test.go`, but I didn't touch that file.

I added `TestPartialDataWithErrors` in `partial_errors_test.go`, which reproduces your example with two mock services. It checks that:
- Movie 3's `title` and `rating` come through intact.
- The four expected errors are reported: `rating` on `["movies",1,…]` and `["movies",3,…]`, and `name` on `["movies",1,"reviews",0,"author",…]` and `["movies",3,"reviews",0,"author",…]`.

The changes are all in `execution.go`:
- **Root and boundary steps:** when a service returns GraphQL errors alongside data, the gateway keeps the data and sti
```

## Tín hiệu

- SHORT: sequence length 52271 < 500000 (10% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào
- NO_EDIT: agent không sửa file nào

