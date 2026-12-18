# Check log — llgo-c-bitfields

Task: xgo-dev/llgo @ 03fc93dd4e (Go), thư mục task: `llgo-c-bitfields/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-11 | v1 (pilot, chưa có test/solution) | PASS | 0 | 2 | 1 | |
| R1 | local rollout (thử trước) | 2026-12-11 | v1 pilot | PASS pilot (362.430 ≥ 250K; < 500K) | 0 | 1 | 1 | |
| R2 | task-generator (Mode B, pilot) | 2026-12-11 | v2 (pilot, chưa có test/solution) | PASS | 0 | 1 | 0 | |
| R2 | local rollout (thử trước) | 2026-12-18 | v2 pilot | PARTIAL — không hợp lệ (bị cắt ở phút 30, docker client rớt), 184.235 | 1 | 0 | 1 | |
| R2 | local rollout (thử trước, lần 2) | 2026-12-18 | v2 pilot | PASS pilot (413.436 ≥ 250K; < 500K) → Mode B | 0 | 1 | 3 | |
| R3 | task-generator (Mode B, pilot) | 2026-12-18 | v3 (pilot, chưa có test/solution) | PASS | 0 | 1 | 1 | |
| R3 | local rollout (thử trước) | 2026-12-18 | v3 pilot | PARTIAL — không hợp lệ (giới hạn 5 giờ), 403.830 | 1 | 0 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-11 01:20
- Result: PASS
- Mode: A (task mới; repo xgo-dev/llgo 1/50, mine 1/12, kiểm 2026-12-10). Ý tưởng chọn từ báo cáo subagent `ideation-report.md` (xếp hạng 1/4; `_Float16`, `//llgo:align`, closure callback bị xếp thấp vì derivative với int128 hoặc có mẫu sẵn).
- Version: v1 pilot = `description.md` (312 từ, gtx + sửa tay, xem `TASK.md`), `task.json`, `Dockerfile` (giống hệt `llgo-c-union/Dockerfile`, cùng commit).
- Findings:
  - [MEDIUM] derivative — cùng repo, cùng các tầng layout với llgo-c-union của chính mình — evidence: `ideation-report.md` mục "Rủi ro derivative" — fix: giữ cốt lõi khác (truy cập dưới mức byte, không directive); để Scope Gate quyết.
  - [MEDIUM] hệ sinh thái — llcppg #770/#942 đã xử lý bit-field ở tầng generator — evidence: goplus/llcppg #770 (closed completed), PR #942 merged — fix: không cần; cùng loại rủi ro với llcppg #764 của union (union PASS Scope Gate).
  - [LOW] layout chưa kiểm — các ca `:0`, bit-field không tên, vắt ranh giới chưa đối chiếu clang — evidence: `ideation-report.md` P4(b) "cần kiểm" — fix: kiểm bằng clang trong image trước khi viết test.
- Test/solution phải sửa theo: chưa có (pilot).
- Next: rollout thử (local-rollout, sonnet[1m], ROLLOUT_MEMORY=6g); < 250K → Mode A; ≥ 250K → viết test/solution.

### [R1] local rollout (thử trước) — v1 — 2026-12-11 01:42
- Result: PASS pilot (362.430 ≥ 250K) — chưa đạt ngưỡng 4b (500K)
- Run: `rollout.sh llgo-c-bitfields llgo-c-bitfields/llgo --model "sonnet[1m]" --timeout-min 180`, `ROLLOUT_MEMORY=6g`; thư mục `rollouts/20261211-003322/`; image `olympus-task-llgo-c-bitfields:8d1b64710f37` (3c6e4e008b9b).
- Số liệu: model sonnet[1m], sequence length 362.430, 0 compact, 177 request, 64 phút, 7,50 USD; agent tự dừng (exit 0, tự báo xong). Diff 2.534 dòng thêm / 29 file.
- Findings:
  - [MEDIUM] < 500K, agent tự cho là xong — evidence: `analysis.md` tín hiệu SHORT + STOPPED_EARLY; lời cuối liệt kê "Limits": `reflect.StructOf` bỏ qua `bits`, tag sai → panic — fix: Mode B, biến các giới hạn đó thành yêu cầu.
  - [LOW] môi trường: 69 request bị chặn (WASI SDK, proxy.golang.org) — evidence: `egress.log` — fix: không ảnh hưởng kết luận; khi viết test.sh tránh test cần WASI SDK.
- Đánh giá: `rollouts/20261211-003322/evaluation.md`.
- Next: task-generator Mode B (v2).

### [R2] task-generator (Mode B, pilot) — v2 — 2026-12-11 01:45
- Result: PASS
- Mode: B (repo/commit/ý tưởng giữ nguyên; đào sâu theo finding của rollout R1).
- Version: v2 = `description.md` thêm đoạn 4 (tag sai → lỗi biên dịch có vị trí, không panic; lấy địa chỉ bit-field → lỗi biên dịch; `reflect.StructOf` với tag `bits`). 438 từ. Dockerfile, task.json không đổi.
- Findings:
  - [MEDIUM] rủi ro quá khó cho Orion sau khi thêm — evidence: Sonnet v1 đã 362K — fix: đo bằng rollout thử v2.
- File đổi: `description.md`, `description_vi.md`, `desc-vi/*` (v1 lưu `desc-vi/description.v1.md`), `TASK.md`.
- Next: rollout thử v2 khi tới lượt (sau gopy, sonic, tinygrad).

### [R2] local rollout (thử trước) — v2 — 2026-12-18 02:31
- Result: PARTIAL — không hợp lệ (run bị cắt ở phút 30 do kết nối docker CLI ↔ engine rớt, agent còn đang chạy)
- Run: `ROLLOUT_MEMORY=1800m ROLLOUT_CPUS=4 bash _scout/run-rollout.sh llgo-c-bitfields llgo-c-bitfields/llgo --model "sonnet[1m]" --timeout-min 180` (song song với jpype, mỗi run nửa máy); thư mục `rollouts/20261218-015933/`; image `olympus-task-llgo-c-bitfields:8d1b64710f37` (3c6e4e008b9b).
- Số liệu tới lúc bị cắt: sequence length 184.235, 0 compact, 68 request, 30 phút; 21 lần build, 42 lần chạy; agent mới đang dựng fuzz so với clang (`/tmp/lay/fuzz/main.go`), chưa sửa file nào trong repo.
- Findings:
  - [HIGH] môi trường — run bị cắt, không phải agent tự dừng — evidence: lời cuối "Need to import sync in package.go, then wire up the sizes, body, FieldAddr, Load/Store..." (đang giữa chừng); `docker events`: claude exec bị `kill` (137) khi script dọn container; jpype bị cắt cùng giây 02:31:18.
  - [LOW] RAM 1,8 GB thay cho 6 GB như R1 (chạy song song theo yêu cầu người dùng) — evidence: lệnh chạy ở trên; chưa thấy OOM tới phút 30.
- Sửa: `rollout.sh` chạy agent bằng `docker exec -d`.
- Next: chạy lại rollout (đã chạy lại 02:34).

### [R2] local rollout (thử trước, lần 2) — v2 — 2026-12-18 04:17
- Result: PASS pilot (413.436 ≥ 250K; < 500K)
- Run: `ROLLOUT_MEMORY=1800m ROLLOUT_CPUS=4 bash _scout/run-rollout.sh llgo-c-bitfields llgo-c-bitfields/llgo --model "sonnet[1m]" --timeout-min 180` (rollout.sh bản `docker exec -d`); thư mục `rollouts/20261218-023416/`; image `olympus-task-llgo-c-bitfields:8d1b64710f37` (3c6e4e008b9b).
- Số liệu: sequence length 413.436, cửa sổ [367.642, 45.794], 1 compact, 215 request, 100 phút, 8,46 USD; agent tự kết thúc.
- Findings:
  - [MEDIUM] chưa tới 500K — evidence: tín hiệu SHORT (83%) + STOPPED_EARLY.
  - [LOW] thử-sai thật: 12/27 lần test đỏ, 47 lần build — evidence: `analysis.md` "Chạy test 27 lần, 12 lần có lỗi".
  - [LOW] môi trường nửa máy làm vài lệnh bị kill/timeout — evidence: `analysis.md` mục Môi trường "killed"; lời cuối "/tmp/bf9 check ... never completed (timeout under load)".
  - [LOW] `egress.log` lẫn request của run song song (pypi.org, github.com) — evidence: proxy `olympus-egress` dùng chung, log lấy theo thời gian.
- Đánh giá: `rollouts/20261218-023416/evaluation.md`.
- Next: Mode B (v3) đào sâu theo evaluation, rồi rollout thử lại.

### [R3] task-generator (Mode B, pilot) — v3 — 2026-12-18 04:25
- Result: PASS
- Mode: B (repo/commit/ý tưởng giữ nguyên; đào sâu theo `rollouts/20261218-023416/evaluation.md` mục 3, rollout v2 = 413.436).
- Version: v3 = `description.md` đổi câu đầu đoạn 3 thành 2 câu: struct bit-field truyền/trả theo giá trị hay qua con trỏ giữa Go và C theo cả hai chiều (thêm C gọi lại hàm Go làm callback), và qua `reflect.Value.Call` / hàm tạo bằng `reflect.MakeFunc`. 484 từ (v2 438). Dockerfile, task.json, image không đổi (`olympus-task-llgo-c-bitfields:8d1b64710f37`, 3c6e4e008b9b).
- Findings:
  - [MEDIUM] ngữ cảnh mới chưa được chứng minh làm bản v2 của agent sai khi chạy (chưa build bản v2 để thử) — evidence: `workspace.diff` không có test callback C→Go (`cl/_testbitfield/cabi/main.go` chỉ `//go:linkname C.*`) và không gọi `Call`/`MakeFunc`; evaluation v2: "`reflect.Call`/`MakeFunc` với struct bit-field chưa chạy xong vì timeout"; đường code riêng không bị agent sửa: `ssa/native_abi.go:227`/`:239`, `internal/cabi/arch.go:96`; reflect qua `call_bridge_ffi.go:97`, `makefunc_ffi.go:22` — fix: đo bằng rollout thử v3; khi viết test thì đối chiếu clang (callback) và gc (reflect).
  - [LOW] gtx lặp lỗi cũ (mất nửa câu ví dụ, "struct Go", "must usually match") — evidence: `desc-vi/description.gtx-raw.md` — fix: giữ bản v2 tiếng Anh đã sửa tay, chỉ ghép câu mới (sửa tay 3 chỗ, ghi trong `TASK.md` mục v3).
- Không lấy: struct lồng/nhúng/mảng (agent v2 đã có test `Nest`/`Wrap`/`Node`), `DeepEqual` bỏ `_` (trái gc), `unsafe.Offsetof` bit-field (không có oracle), wasm/Windows/big-endian (không kiểm offline).
- File đổi: `description.md`, `description_vi.md`, `desc-vi/description.gtx-raw.md`, `TASK.md`; v2 lưu ở `desc-vi/description.v2.md`, `desc-vi/description_vi.v2.md`, `desc-vi/description.gtx-raw.v2.md`.
- Next: rollout thử v3 (local-rollout, sonnet[1m], nên 6 GB như R1); < 250K → Mode A; 250K–500K → cân nhắc Mode B tiếp hoặc Mode A; ≥ 500K → viết test/solution.

### [R3] local rollout (thử trước) — v3 — 2026-12-18 05:38
- Result: PARTIAL — không hợp lệ (bị cắt vì tài khoản rollout chạm giới hạn 5 giờ)
- Run: `rollouts/20261218-043255/` (sonnet[1m], 1800m/4 CPU). Tới lúc cắt: 403.830, cửa sổ [367.533, 36.297], 1 compact, 64 phút, 21 lần test, 8 lần đỏ.
- Findings:
  - [HIGH] run bị cắt — evidence: kết quả cuối `stream.jsonl` "You've hit your 5-hour limit · resets 11pm (UTC)".
- Next: chạy lại v3 sau 06:00 (giờ máy). Tín hiệu: tới phút 31 đã 294K (v2 cùng lúc thấp hơn).
