# Phân tích rollout

Nguồn: `C:/Users/Tes/Desktop/ADK/olympus/networknt-draft3/rollouts/20261209-134618/stream.jsonl`

## Con số

- Sequence length: **125852** (ngưỡng 500000); cửa sổ: [125852]; compact 0
- 34 tool call, 34 request; context theo tiến độ: 10%: 30K, 25%: 69K, 50%: 94K, 75%: 112K, 100%: 126K
- Loại việc: run 16, edit 7, read 5, test 5, search 1
- Lần sửa đầu tiên: call 14 (41% tiến độ)
- Chạy test 5 lần, 0 lần có lỗi; lần cuối sạch

## Diễn tiến

1. calls 1-4: run 2, search 1, read 1
2. calls 5-8: read 4
3. calls 9-12: run 4
4. calls 13-17: run 3, edit 2
5. calls 18-21: edit 2, run 2; sửa src/main/resources/jsv-messages.properties
6. calls 22-25: edit 2, run 1, test 1
7. calls 26-29: test 3, run 1
8. calls 30-34: run 3, test 1, edit 1; sửa CHANGELOG.md

## File agent sửa (2)

- src/main/resources/jsv-messages.properties (2)
- CHANGELOG.md (1)

## Kết thúc

- Trạng thái: success
- Lời cuối của agent:

```
Draft 3 now loads as a standard dialect, and the full test suite passes (about 11,900 tests, including the vendored Draft 3 test suite).

- **Dialect wiring:** `SpecificationVersion.DRAFT_3` has order 3, before Draft 4. `fromDialectId`, `Specification.getDialect`, `Dialects.getDraft3()` and `withDefaultDialect(DRAFT_3)` all recognise it. A schema declaring `$schema: http://json-schema.org/draft-03/schema#` loads in the default registry. I also made non-normalised `draft-03` IRIs normalise to it.
- **Meta-schema:** it is bundled at `src/main/resources/draft-03/schema`, so a `$ref` to the IRI works offline. I added it to the native-image resource config too. I wrote the meta-schema from memory of the published one, so compare it to the original if you need it byte-exact.
- **Draft 3 behaviou
```

## Tín hiệu

- SHORT: sequence length 125852 < 500000 (25% ngưỡng)
- STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào
- NARROW: chỉ sửa 2 file → thay đổi quá hẹp

