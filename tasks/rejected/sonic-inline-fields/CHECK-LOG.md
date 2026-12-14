# Check log — sonic-inline-fields

Task: bytedance/sonic @ c5d26496ba (Go), thư mục task: `sonic-inline-fields/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-11 | v1 (pilot, chưa có test/solution) | PASS | 0 | 2 | 0 | |
| R1 | local rollout (thử trước) | 2026-12-11 | v1 pilot | PASS pilot sát (270.671 ≥ 250K; < 500K), 17 phút | 0 | 2 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-11 02:10
- Result: PASS
- Mode: A (repo mới bytedance/sonic, 2/50, kiểm 2026-12-10). Ý tưởng I1 trong `ideation-report.md` (I2 trùng vùng PR #1016/#1012, I3 biến thể base64).
- Version: v1 pilot = `description.md`, `task.json`, `Dockerfile` (base olympus-base-go Go 1.26 + go mod download cho workspace + compile test).
- Findings:
  - [MEDIUM] G9/đường tắt — agent có thể né JIT bằng Go helper reflect — evidence: `ideation-report.md` P1 "đường tắt một phần" — fix: đo bằng pilot.
  - [MEDIUM] G14 — vòng thử trung bình (15–40 s) — evidence: `ideation-report.md` P3 — fix: đo bằng pilot; < 250K → bỏ repo.
- Test/solution phải sửa theo: chưa có (pilot).
- Next: rollout thử sau gopy-func-values.

### [R1] local rollout (thử trước) — v1 — 2026-12-11 05:11
- Result: PASS pilot sát (270.671 ≥ 250K) — chưa đạt 500K (54%)
- Run: `rollout.sh sonic-inline-fields sonic-inline-fields/sonic --model "sonnet[1m]" --timeout-min 100`, `ROLLOUT_MEMORY=6g`; thư mục `rollouts/20261211-044558/`; image `olympus-task-sonic-inline-fields:fa817b4e175d` (7e8d671af964).
- Số liệu: sequence length 270.671, 0 compact, 90 request, 17 phút, 3,78 USD; agent tự dừng (exit 0). Diff 1.668 dòng thêm / 23 file.
- Findings:
  - [MEDIUM] P3 yếu: oracle jsonv2 trong image, `go test` vài giây, agent so ~150 ca rồi dừng sau 17 phút — evidence: `analysis.md` (run 52, test 20; tín hiệu SHORT + STOPPED_EARLY), lời cuối "about 150 encode and decode cases" — fix: Mode A.
  - [MEDIUM] đường JIT làm tắt bằng quét object lần hai thay vì xử lý trong assembler — evidence: lời cuối "The JIT decoder decodes the known fields first, then does a second pass" — fix: nếu giữ ý tưởng, test phải đòi giữ thứ tự/ghi đè khi trùng key giữa field đã biết và inline (chưa chắc phát hiện được).
- Đánh giá: `rollouts/20261211-044558/evaluation.md`.
- Next: đề xuất quay về task-generator Mode A (bỏ ý tưởng inline; người dùng quyết).
