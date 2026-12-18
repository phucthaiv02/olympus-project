# Check log — pyjnius-boxed-conversions

Task: kivy/pyjnius @ 052a4f98ca (Python/Cython), thư mục task: `pyjnius-boxed-conversions/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS | 0 | 3 | 1 | |
| R1 | local rollout (thử trước) | 2026-12-18 | v1 pilot | FAIL (102.334 < 250K) → Mode A | 1 | 2 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 02:40
- Result: PASS
- Mode: A (repo mới kivy/pyjnius, MIT, 1.483 sao, slot 0/50, mine 0/12, kiểm 2026-12-17; `repo_check.sh` OK, commit cuối 2026-11-30). Ý tưởng 1/4 trong `ideation-report.md`; exception xuyên callback, khứ hồi `PythonJavaClass`/`equals`-`hashCode`, overload theo JLS bị loại ở G13 (hook chung hoặc một điểm quyết định).
- Version: v1 pilot = `description.md` (dịch tay từ `description_vi.md` vì gtx 429, xem `TASK.md` mục Dịch), `task.json`, `Dockerfile` (olympus-base-python + openjdk-17-jdk-headless + ant; `ant all` + `python3 setup.py build_ext --inplace`; `PYTHONPATH=/app`, `CLASSPATH=build/test-classes:build/classes`; smoke `test_simple.py`; `chmod -R a+rwX /app`).
- Image: `olympus-task-pyjnius-boxed-conversions:bd5671c6c354` (image id `5b99460e5e34`), build 3 phút, log `image-build.log`.
- Kiểm trong image (`--memory 1200m --cpus 2 --network none`, container `pyjnius-pilot-probe`, đã xoá):
  - bộ test hiện có: `288 passed in 21.89s`;
  - hành vi hiện tại: `probe/probe.py` + `probe/Probe.java` (javac lúc chạy) — 23/28 ca trong phạm vi lỗi hoặc sai kiểu (2 ca gán field mảng ngoài phạm vi), ở ít nhất 8 đường code khác nhau (nguyên văn ở `TASK.md`);
  - G14: sửa một `.pxi` → `python3 setup.py build_ext --inplace` = 92 s (user 1000, rebuild được), `ant all` = 5 s, pytest 2 file = 2 s → một vòng ≈ 1,5–2 phút.
- Findings:
  - [MEDIUM] G5 — chỗ thiếu hiển nhiên, có issue mở — evidence: #602 "Boolean conversions between Java and Python" (open, bug, 8 comment, không PR), #509 "varargs and autoboxing causes segfault" (open, không PR) — fix: giữ; không maintainer từ chối, không PR; để Scope Gate quyết.
  - [MEDIUM] P2 trung bình — quy tắc ánh xạ kiểu nằm trong description, agent có thể tự kiểm bằng chính các quy tắc đó — evidence: `description_vi.md` đoạn 2; JVM chỉ quyết định phần ArrayStore/ClassCast/NPE/`equals` — fix: đo bằng rollout thử; nếu < 250K thì Mode A.
  - [MEDIUM] nhiều tầng nhưng mỗi chỗ sửa ngắn (rủi ro kiểu codechecker 87K) — evidence: `TASK.md` bảng tầng (8 tầng, mỗi tầng vài–vài chục dòng); `isinstance(py_arg, int)` grep ra phần lớn chỗ — fix: rollout thử quyết định; nếu agent xanh ngay lần đầu thì bỏ ý tưởng.
  - [LOW] dịch gtx bị HTTP 429 18 lần (02:10–02:36), `description.md` v1 là bản dịch tay — evidence: `make_description.py` traceback `HTTPError: HTTP Error 429: Too Many Requests`; gate `--no-translate`: 300 từ, ~14 câu, không flag — fix: chạy lại gtx (ghi `desc-vi/description.gtx-raw.md`) khi endpoint mở; có bản gtx thì thay trước rollout (rollout đo trên description, đổi description sau rollout là phải chạy lại).
- Phạm vi loại khỏi v1 (không phải đoạn loại trừ trong description): gán field kiểu mảng (`P.longArr = [...]` → "Invalid field definition '['" cho mọi kiểu) là tính năng khác; description không hứa.
- Test/solution phải sửa theo: chưa có (pilot).
- Next: rollout thử (`local-rollout`, `--model "sonnet[1m]"`); < 250K → Mode A; 250K–500K → Mode B; ≥ 500K → viết test/solution.

### [R1] local rollout (thử trước) — v1 — 2026-12-18 03:06
- Result: FAIL (102.334 < 250K)
- Run: `bash _scout/queued-rollout.sh pyjnius-boxed-conversions pyjnius-boxed-conversions/pyjnius` (= `run-rollout.sh ... --model "sonnet[1m]" --timeout-min 180`, ROLLOUT_MEMORY=1800m, ROLLOUT_CPUS=4); thư mục `rollouts/20261218-025521/`; description là bản dịch tay của agent (gtx 429).
- Số liệu: sequence length 102.334, cửa sổ [102.334], 0 compact, 32 request, 10 phút, 1,00 USD; agent tự kết thúc.
- Findings:
  - [HIGH] bản đầu xanh ngay, task quá ngắn — evidence: `analysis.md` "Chạy test 12 lần, 0 lần có lỗi"; SHORT + STOPPED_EARLY.
  - [MEDIUM] P1 chỉ trên giấy: 5 file Cython, mỗi chỗ vài dòng — evidence: `workspace.diff` (8 file kể cả test).
  - [MEDIUM] P2 yếu: luật ánh xạ kiểu nằm trong description — evidence: lời cuối agent liệt kê đúng các câu của description làm tiêu chí xong.
- Đánh giá: `rollouts/20261218-025521/evaluation.md`.
- Next: Mode A (bỏ ý tưởng; không viết test/solution).
