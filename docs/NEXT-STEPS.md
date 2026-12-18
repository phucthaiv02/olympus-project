# Việc cần làm tiếp (cập nhật 2026-12-18)

## Trạng thái các task

| Task | Challenge | Trạng thái | Việc tiếp theo |
|---|---|---|---|
| bramble-defer | `kh74j10v2fjt9ek3s8ndj2wh8x8krj54` | Scope Gate PASS (high) | rollout local; sửa mode `test.sh` |
| icalendar-vtimezone-resolution | `kh72jdv7wv3bafq3j4ntfwcqq98krsbh` | Scope Gate PASS (med); prechecks dự đoán Orion ~199K | rollout local |
| globstar-module-resolution | `kh7c15yfemams6bv99b9yb3a6d8ks3se` | Scope Gate PASS (med); prechecks dự đoán Orion ~195K | rollout local |
| networknt-draft3 | `kh70p73ewxzgghs9qzkwssa9r58krjwb` | rollout local FAIL (126K) | bỏ (Mode A); prechecks/Scope Gate trên platform đang stale |
| thymeleaf-text-fragments | `kh7f44exp5vrjy3jpn2kw8g8f98kskmp` | rollout local FAIL (81K) | bỏ (Mode A) |
| pkl-codegen-self-types | `kh7fydzthy47h505xbw58tp9r58ksy92` | rollout local FAIL (109K) | bỏ (Mode A) |
| prolog-coroutining | `kh7b3cj7gekp269ey5kq7xjq4s8krca9` | prechecks FAIL: repo "No commits in the past year" (ichiban/prolog, `main` cuối 2024-10-15) | bỏ (Mode A); test, solution, Dockerfile đã xong và verify local (22 test mới, 3314 test cũ) nhưng gắn với repo này |
| fastjsonschema-unevaluated | `kh75qkem4vm5fgpq9mhr73m04x8ks6d7` | Scope Gate DROP (fork PR công khai) | bỏ |

Chi tiết từng stage nằm trong `<task>/CHECK-LOG.md`.

## Đợt pilot đêm 2026-12-11 (chỉ local, không push, không chạy gì trên platform)

Chỉ Python và Go. Slot kiểm 2026-12-10/11 (`REPO-SLOTS.csv`). Mỗi task có `TASK.md`, `ISSUE.md`, `ideation-report.md`, `CHECK-LOG.md`; chưa có test/solution.

| Task | Repo (slot) | Rollout thử | Việc tiếp theo |
|---|---|---|---|
| llgo-c-bitfields | xgo-dev/llgo (1/50) | v1: 362.430, tự dừng (64 phút, 7,50 USD) | đã viết v2 (Mode B: tag sai → lỗi biên dịch, lấy địa chỉ bit-field, `reflect.StructOf`); rollout thử v2 |
| gopy-func-values | go-python/gopy (2/50) | v1: 293.622, **hết giờ 180 phút**, chưa xong (vòng test 5 backend rất chậm) | rollout lại với `--timeout-min 300` trước khi quyết |
| sonic-inline-fields | bytedance/sonic (2/50) | v1: 270.671, tự dừng sau 17 phút (3,78 USD); oracle jsonv2 rẻ | đề xuất Mode A (bỏ ý tưởng) |
| tinygrad-complex-dtypes | tinygrad/tinygrad (2/50) | v1: 278.845, tự dừng sau 32 phút (4,17 USD); agent tự tạo hook chung (op IMAG/COMPLEX + mixin/complex.py) | đề xuất Mode A (bỏ ý tưởng) |
| jpype-generic-conversions | jpype-project/jpype (0/50) | v1: 144.506 sau 13 phút, **không hợp lệ** (agent non-root không ghi được `_jpype.so` trong site-packages); đã sửa Dockerfile (v1b) | rollout lại v1b đủ dài; dấu hiệu sớm: dễ hơn dự đoán (0 lần test đỏ); rủi ro maintainer đã đóng PR generic #835/#1437 |

Bài học đêm 2026-12-11 (chưa đưa vào skill task-generator, chờ người dùng quyết):
- Oracle nằm sẵn trong image + vòng test vài giây ⇒ agent tự dựng bảng so sánh rồi dừng ở ~270K (sonic 17 phút, tinygrad 32 phút), giống brython 248K. P3 phải là build thật (llgo 362K: 33 lần build lại compiler).
- "Không có hook chung" phải tính cả hook agent tự tạo (tinygrad: thêm op IMAG/COMPLEX rồi lower toàn bộ toán phức trong một file).
- Vòng thử quá đắt về thời gian cũng hại: gopy (5 backend, C++) chỉ ~100K token/giờ, hết 180 phút ở 294K khi chưa xong.
- Dockerfile Python có extension build editable: site-packages phải ghi được cho user non-root (jpype).

Wrapper rollout (lấy `CLAUDE_CODE_OAUTH_TOKEN` từ biến môi trường User của Windows): `ROLLOUT_MEMORY=6g bash misc/scripts/run-rollout.sh tasks/<trạng-thái>/<task> tasks/<trạng-thái>/<task>/<clone> --model "sonnet[1m]"`. Ý tưởng dự phòng và các repo đã loại nằm trong `docs/scout/*-ideas.md`.

## Đợt pilot đêm 2026-12-18 (chỉ local, không push, không chạy gì trên platform)

Agent tìm repo, kiểm slot, dựng task mới (Mode A, tới bước build image), rồi rollout thử với `sonnet[1m]`. Hai rollout chạy song song, mỗi cái `ROLLOUT_MEMORY=1800m ROLLOUT_CPUS=4`; task tạo xong thì xếp hàng. Mỗi task có `TASK.md`, `ISSUE.md`, `ideation-report.md`, `CHECK-LOG.md`, `Dockerfile`, `task.json`; chưa có test/solution. Run nào có kết luận thì có `rollouts/<run>/evaluation.md`.

| Task | Repo (slot) | Rollout thử | Việc tiếp theo |
|---|---|---|---|
| [cfr-local-classes](../tasks/draft/cfr-local-classes/) | leibnitz27/cfr (5/50) | **440.558**, tự dừng, 51 phút, 1 compact, 66 lần build | đạt pilot; chạy lại 1 lần đo độ ổn định (lượt 05:38 rỗng vì hết quota, bỏ qua), nếu vẫn < 500K thì Mode B |
| [llgo-c-bitfields](../tasks/draft/llgo-c-bitfields/) | xgo-dev/llgo (1/50) | v2: **413.436**, 100 phút, 12/27 lần test đỏ; v3: 403.830 **bị cắt** (hết quota 5 giờ) khi lần test cuối còn đỏ | rollout lại v3 (v3 = v2 + callback C→Go, `reflect.Value.Call`/`MakeFunc`; description 484 từ, ~17 mệnh đề, quá 15) |
| [bytecoder-integer-semantics](../tasks/draft/bytecoder-integer-semantics/) | mirkosertic/Bytecoder (2/50) | 358.667 **bị cắt** ở phút 29 (hết quota), tăng nhanh nhất đêm | rollout lại |
| [cforgo-long-double](../tasks/draft/cforgo-long-double/) | xlab/c-for-go (0/50) | chưa chạy (image đã build) | rollout |
| [hpy-weakrefs](../tasks/rejected/hpy-weakrefs/) | hpyproject/hpy (0/50) | 217.991, 27 phút, 14/47 lần test đỏ; autogen phủ các ABI | dưới 250K → Mode A theo bảng; có thể thử Mode B |
| [warp-kernel-closures](../tasks/rejected/warp-kernel-closures/) | NVIDIA/warp (1/50) | 185.338, 14 phút, sửa gọn trong `codegen.py`, 0 lần đỏ | Mode A |
| [jpype-generic-conversions](../tasks/rejected/jpype-generic-conversions/) | jpype-project/jpype (0/50) | v1b: 169.430, 19 phút, 0 lần đỏ (run 01:59 bị cắt do Docker lỗi, PARTIAL) | Mode A |
| [gopherjs-recover-semantics](../tasks/rejected/gopherjs-recover-semantics/) | gopherjs/gopherjs (4/50) | 168.524, 29 phút, một hook chung trong `goroutines.js` | Mode A |
| [pyjnius-boxed-conversions](../tasks/rejected/pyjnius-boxed-conversions/) | kivy/pyjnius (0/50) | 102.334, 10 phút | Mode A |

Slot kiểm 2026-12-18 (44 repo, đã lưu `REPO-SLOTS.csv`). Còn trống, chưa dùng: bytecodealliance/wasmtime-py 0, wjakob/nanobind 0, chipsalliance/riscv-dv 0, zhkl0228/unidbg 1, google/j2cl 0. Bị khoá ("reserved to prevent data contamination"): yaegi, numba, wazero. Agent llgo dừng, không tạo thêm task: mọi ý tưởng llgo còn lại đều derivative với int128/union/bitfields.

Bài học đêm 2026-12-18:
- Binding/FFI (jpype, pyjnius, warp, gopherjs) cho run ngắn (100–190K): sửa gọn ở một chỗ, test chạy nhanh, gần như không lần nào đỏ.
- Compiler/decompiler có oracle round-trip và vòng build thật cho run dài: cfr 440K (66 lần build), llgo-bitfields 413K, bytecoder 359K sau 29 phút.
- Chạy song song: `egress.log` của mỗi run lẫn request bị chặn của run khác (proxy dùng chung, log theo thời gian), nên số request bị chặn không tin được.
- Nhiều agent build image cùng lúc làm Docker engine trả 500 và rớt `docker exec -i` (2 run đầu bị cắt ở phút 30). Đã sửa `local-rollout/scripts/rollout.sh`: agent chạy tách (`docker exec -d`), host poll 30 giây/lần, chịu được lỗi inspect; thêm `ROLLOUT_CPUS`. Agent build image nên dùng `-j 1` / Maven `-T 1`.
- Quota tài khoản rollout (5 giờ) hết lúc 05:37 sau ~8 rollout song song: rollout cắt ngang trả `exit=1`, dòng cuối `stream.jsonl` là "You've hit your 5-hour limit"; phải kiểm dòng này trước khi đọc sequence length.
- Endpoint gtx trả 429 kéo dài: description của pyjnius, gopherjs, warp, cforgo là bản agent tự dịch, cần dịch lại qua gtx trước khi push.
- Hàng chờ rollout: `misc/scripts/queued-rollout.sh <task-dir> <clone>` (tối đa 2 song song, vé trong `misc/.rollout-queue/`, `QUEUE_KEY` để chen hàng). Brief chung cho agent tạo task và danh sách repo ứng viên: `docs/scout/*-2026-12-18.md`.

## Việc cần làm

1. **Rollout local cho 3 task đã qua Scope Gate** (skill `local-rollout`, `--model "sonnet[1m]"`, ngưỡng 500K). Chạy lần lượt từng cái, vì máy 16 GB không đủ RAM chạy song song. Thứ tự đề xuất:
   - bramble-defer: prechecks không cảnh báo độ dài, khả năng đạt cao nhất;
   - icalendar-vtimezone-resolution;
   - globstar-module-resolution.

   Sau mỗi run, viết `evaluation.md` và ghi entry stage 4b vào CHECK-LOG.
2. **bramble-defer:** `test.patch` đang tạo `test.sh` với mode 100644 (precheck WARNING). Bản sửa nằm ở `bramble-defer/work/test.patch.mode-fixed`. Push bản sửa sẽ làm prechecks và Scope Gate thành stale, nên chỉ push cùng lần sửa tiếp theo (sau rollout, nếu phải Mode B), rồi chạy lại prechecks và Scope Gate.
3. **Task nào rollout đạt ≥ 500K:** chạy bước tự kiểm của task-generator đầy đủ (trước là quality-check check 4–7, khi đó stage 2 mới PARTIAL), rồi build image và quality checks trên platform.
4. **Task nào rollout dưới ngưỡng:** làm theo bảng quyết định của `local-rollout`, tức là Mode B nếu còn chỗ đào sâu, ngược lại Mode A.
5. **Sửa skill** (người dùng chưa quyết):
   - `platform-push/scripts/local_prechecks.sh` vẫn kiểm `language`/`category` theo tên hiển thị. Mã đúng của platform là `go`, `python`, `java`, `feature_request`, `bugfix` (không phải `bug_fix`).
   - `task-generator/scripts/verify.sh` (trước là quality-check) hỏng trên Git Bash/Windows. Bản dùng được: `<task>/work/verify-win.sh` (dùng `cygpath -w`, clone với `core.autocrlf=false`).
   - Bước kiểm trùng #7 của `task-generator`: fork PR tính là đã có lời giải công khai.

## Lưu ý khi chạy trên máy khác

- Repo upstream của từng task không được commit (xem `.gitignore`). Clone lại vào thư mục task, ở commit ghi trong `task.json`, với `git clone -c core.autocrlf=false`.
- Token cho rollout lấy từ `claude setup-token` rồi ghi vào `~/.olympus-rollout.env` (`save-rollout-token.ps1` đọc token từ clipboard). Không commit file này.
- Sau khi `create` hoặc chạy check, không mở challenge trong web editor: editor tự lưu, làm mọi check thành stale và bỏ hết `\r` trong patch.
- Đừng sửa script của skill khi đang có rollout hoặc verify chạy, vì bash đọc script theo từng đoạn. Nếu cần, chạy từ một bản copy.
- Windows chặn binary của `go test`, nên chạy Go trong Docker.
- Các bài cũ `isOlder` trong Plagiarism Review chưa chắc làm Scope Gate drop, vì Scope Gate đo trùng theo số dòng code. Cả 3 task trên đều có danh sách này mà vẫn PASS.
