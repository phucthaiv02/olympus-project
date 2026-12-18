# Check log — hpy-weakrefs

Task: hpyproject/hpy @ 0a1d8791df (Python + C), thư mục task: `hpy-weakrefs/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS | 0 | 3 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-18 | v1 pilot | FAIL (217.991 < 250K; 14/47 test đỏ) | 1 | 2 | 1 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 03:22
- Result: PASS
- Mode: A (task mới; repo hpyproject/hpy 0/50, mine 0/12, kiểm 2026-12-17; `repo_check.sh` OK, commit cuối 2026-09-05). 4 ý tưởng trong `ideation-report.md`; chọn ý tưởng 1 (weak reference cho kiểu HPy + `HPyWeakref_NewRef`/`HPyWeakref_GetRef`). Loại: module state (PR mở #328, issue #286 — G3), slot `tp_iter`/`tp_iternext` (mẫu slot sẵn, hook autogen — G1/G13), exception state API (G13/G10).
- Version: v1 pilot = `description.md` (283 từ, gtx từ `description_vi.md` + sửa tay, chi tiết trong `TASK.md`), `task.json`, `Dockerfile` (base `olympus-base-python`, Python 3.12.16, gcc; editable install + `make` in-place; autogen deps; smoke test 1 test × 3 ABI + autogen tái tạo đúng file đã commit; `chmod a+rwX /app` và site-packages).
- Image: `olympus-task-hpy-weakrefs:5fc0e9e79c99`, image id `sha256:74c8b212c6a1b605c1645d8af5610669f64409b488c172a0e5e019f8637e92c7`.
- Đo trong image (`--memory 1200m --cpus 2 --network none`, user 1000): autogen 0,7 s; `make` sau khi sửa `ctx_type.c` 28,1 s (15,5 s ở lần đo trước, máy bớt tải); một test nhỏ × 3 ABI 2,5 s; `test/test_hpytype.py` 105 test 55 s; `test/trace/test_trace.py` 1,4 s.
- Findings:
  - [MEDIUM] P3 trung bình — một vòng sửa runtime → thấy kết quả ≈ 30–90 s, không phải build compiler; oracle CPython có sẵn trong image (rủi ro giống brython 248K) — evidence: số đo trên; `TASK.md` G14 — fix: không sửa được bằng description; rollout thử quyết định.
  - [MEDIUM] G1 một phần — field ẩn của vectorcall (`hpy/devel/src/runtime/ctx_type.c:690–733`, `create_member_defs` `__vectorcalloffset__`) là mẫu cho phần layout — evidence: `docs/porting-guide.rst` mục "Calling Protocol → Limitations" — fix: không cần; probe cho thấy chép mẫu đó ra use-after-free (finding dưới), nên mẫu dẫn tới bản đầu sai chứ không phải lời giải.
  - [MEDIUM] repo không còn được bảo trì tích cực — evidence: README commit 8a0a89e1 (2026-09-04) "HPy is no longer actively maintained… Contributions are welcome" — fix: không chặn prechecks (commit trong 12 tháng); ghi rủi ro "maintainer sẽ chấp nhận".
  - [LOW] P4(a) đã kiểm (bằng chứng ủng hộ ý tưởng) — mẹo khai báo member `__weaklistoffset__` theo mẫu vectorcall: sau `del`, ref vẫn trả đối tượng đã giải phóng (`after gc <mytest.W object at 0x…>`) rồi segfault ở universal/cpython/debug; kiểu không cờ → `TypeError` ở cả 3 ABI — evidence: `probe_test_weak_member_hack.py`, `pytest -s test/test_probe_weak.py -k "step3 and universal"` trong image — fix: không cần.
  - [LOW] PR mở #494 (fix #493, Python 3.13 managed dict) sửa `hpytype_clear` trong cùng `ctx_type.c` — evidence: `gh pr diff 494 --repo hpyproject/hpy` — fix: khác cơ chế; image Python 3.12; theo dõi khi Scope Gate.
- Kiểm trùng: 8 bước trong `TASK.md`, không thấy PR/issue/nhánh/commit/code công khai nào về weakref (`git log --all -S weakref` rỗng trên 48 nhánh; `gh search code HPyWeakref` rỗng).
- Test/solution phải sửa theo: chưa có (pilot).
- Next: rollout thử (local-rollout, `sonnet[1m]`; Python + gcc, 3 GB mặc định có lẽ đủ); < 250K → Mode A; ≥ 250K → viết test/solution.

### [R1] local rollout (thử trước) — v1 — 2026-12-18 04:06
- Result: FAIL (217.991 < 250K)
- Run: `QUEUE_KEY=… bash _scout/queued-rollout2.sh hpy-weakrefs hpy-weakrefs/hpy` (sonnet[1m], 180 phút, ROLLOUT_MEMORY=1800m, ROLLOUT_CPUS=4); thư mục `rollouts/20261218-033737/`; image `olympus-task-hpy-weakrefs:5fc0e9e79c99`.
- Số liệu: sequence length 217.991, cửa sổ [217.991], 0 compact, 95 request, 27 phút, 3,28 USD; agent tự kết thúc.
- Findings:
  - [HIGH] dưới 250K, agent tự dừng — evidence: tín hiệu SHORT + STOPPED_EARLY.
  - [MEDIUM] phần "mọi ABI/mode" đi qua autogen (một hook) — evidence: `workspace.diff` các file `autogen_*` mỗi file 2–26 dòng; thử-sai chỉ ở `ctx_type.c` (+244).
  - [MEDIUM] test `test/hpy_devel` cần mạng (pip build isolation) — evidence: `egress.log` 55 request bị chặn (pypi.org, github.com); lời cuối "The test/hpy_devel distutils tests errored out ... never found out why".
  - [LOW] tín hiệu tốt: 14/47 lần test đỏ — evidence: `analysis.md` "Chạy test 47 lần, 14 lần có lỗi".
- Đánh giá: `rollouts/20261218-033737/evaluation.md`.
- Next: Mode A theo bảng (< 250K). Nếu người dùng muốn cứu: Mode B đào sâu layout/dealloc (xem evaluation), sửa Dockerfile cho `test/hpy_devel` offline, rồi rollout lại.
