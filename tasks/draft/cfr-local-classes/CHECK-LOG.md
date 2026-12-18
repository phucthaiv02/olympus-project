# Check log — cfr-local-classes

Task: leibnitz27/cfr @ c4145259df (Java), thư mục task: `cfr-local-classes/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS | 0 | 4 | 1 | |
| R1 | local rollout (thử trước) | 2026-12-18 | v1 pilot | PASS pilot (440.558 ≥ 250K; < 500K) | 0 | 1 | 2 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 03:55
- Result: PASS
- Mode: A (task mới, theo `_scout/creator-brief-2026-12-18.md`; repo leibnitz27/cfr được giao).
- Inputs: repo leibnitz27/cfr @ c4145259dfcd8ad3e99004e4d9ecb0aed55dcc5a (HEAD `master`, commit cuối 2026-06-04; MIT; `repo_check.sh` OK); slot 5/50 toàn platform, 0/12 của mình, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need leibnitz27/cfr` không in). Clone đầy đủ `cfr/` (`core.autocrlf=false`).
- Run: probe round-trip 23 chương trình trong container `olympus-base-jvm` + JDK 8 (`--memory 1200m --cpus 2`): `javac` JDK 25 mặc định → chạy → CFR build từ HEAD → `javac` lại → chạy → diff (`probes/src`, `probes/run25.sh`, `probes/matrix25.txt`, `probes/out/`). 4 ứng viên (`ideation-report.md`): chọn local/anonymous class (11 ngữ cảnh hỏng, 1 chạy ra khác); loại try/finally (G7/G13), biến pattern `instanceof` (G13/G4, maintainer đang làm), nối chuỗi indy / suy luận generic (G13). Kiểm trùng 8 bước (`dup/`: `code_check.sh` 5 từ khoá, `dup_search.sh` 11 cụm, `pr_code_check.sh` 300 PR trên `op4rewriters`/`entities`/`parse/expression`, `issue_check.sh show` #275 #265 #240 #50, so `master...fork:branch` cho mọi nhánh của 14 fork push mới nhất, PR `cfr_tests`, grep project). Viết `ISSUE.md`, `description_vi.md`, `description.md` (gtx, sửa tay 1 cụm, bản thô `desc-vi/description.gtx-raw.md`), `TASK.md` (G1–G15), `task.json` (`java`, `bugfix`, `junit_xml`), `Dockerfile` (base `olympus-base-jvm`; Temurin JDK 8 pin sha256 cho Maven vì pom `javaVersion` 1.6; `java`/`javac` trên PATH là JDK 25 của base; Maven repo `/opt/m2`, `-T 1`, offline; `safe.directory '*'` cho git-commit-id plugin; smoke round-trip một local class; `chmod a+rwX /app /opt/m2 /home/model`). Image `olympus-task-cfr-local-classes:dbbb4847fce8` (id `sha256:8f22d481da16cbc8a13e527ed9b7ab14495ed4173145f3e052200b8c9de33bf1`, `image.json`), build ~14 phút. Kiểm trong image (uid 1000, `HOME=/home/model`, `--network none`): `mvn -o package -DskipTests` 88 s sau khi sửa 1 file, round-trip `M01Lambda` 11 s (OUTPUT-DIFF), `M02Extends` 5 s (7 lỗi) — `probes/measure-image.txt`; `mvn -o -T 1 test` của repo: 8 test pass, BUILD SUCCESS, 65 s (`probes/mvn-test-image.txt`). Không viết test/solution, không rollout, không push, không đụng GitHub, không commit.
- Findings:
  - [MEDIUM] G4/G3 — repo đang bị khai thác kiểu round-trip: PR mở #391–#393 (Nash21979, 2026-12-02, "regression fixture recompiles"), nbauma109 ~30 nhánh `fix/issue-*`, issue #386/#387/#389 (2026-06/09) "does not recompile"/"silent semantic change"; 5/50 slot ẩn — evidence: `gh pr list`, `gh api repos/leibnitz27/cfr/compare/master...<fork>:<branch>` (ideation-report.md), `dup/dup_search.txt` — fix: không; không nhánh/PR nào chạm local class; #392 (tên biến trong lambda lồng, `VariableNameTidier`) gần ngữ cảnh "local class trong lambda" nhưng khác cơ chế. Scope Gate quyết định.
  - [MEDIUM] G5/trùng một phần — issue mở #275 (local record khai báo sau chỗ dùng) và #265 (synthetic field trước `super`) là hai ngữ cảnh của task; không PR, không comment maintainer — evidence: `dup/issue_check.txt` — fix: giữ trong bất biến chung, không nêu riêng; nếu Scope Gate báo derivative thì bỏ hai ngữ cảnh này khỏi test trước.
  - [MEDIUM] P3/G14 — vòng thử ~1,5–2 phút qua Maven (88 s package + 5–11 s round-trip), nhưng agent có thể `javac` riêng vài file vào `target/classes` để rút còn vài giây — evidence: `probes/measure-image.txt` — fix: không; rollout thử đo.
  - [MEDIUM] Độ khó — 11 ngữ cảnh hỏng độc lập trong code op4 rewriters cũ; có thể quá khó để có run giải được — evidence: `probes/matrix25.txt` (15/23 không biên dịch lại, 2 chạy khác; 11 thuộc phạm vi task) — fix: khi viết test, chỉ giữ ngữ cảnh solution tham chiếu làm được; Mode B bỏ ngữ cảnh sâu nhất nếu cần.
  - [LOW] Môi trường — Maven phải chạy trên JDK 8 (`JAVA_HOME=/opt/jdk8`), còn `java`/`javac` trên PATH là JDK 25; agent đổi `JAVA_HOME` sẽ không build được (`-source 1.6`) — evidence: `Dockerfile`, pom `javaVersion` 1.6 — fix: không; nếu rollout cho thấy agent mất nhiều vòng vì việc này thì cân nhắc ghi rõ trong description.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 4, LOW 1
- Next: rollout thử (`local-rollout`, `--model "sonnet[1m]"`) trước khi viết test/solution; < 250K thì quay về task-generator Mode A.
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-18 05:03
- Result: PASS pilot (440.558 ≥ 250K; < 500K)
- Run: `QUEUE_KEY=… bash _scout/queued-rollout2.sh cfr-local-classes cfr-local-classes/cfr` (sonnet[1m], 180 phút, ROLLOUT_MEMORY=1800m, ROLLOUT_CPUS=4); thư mục `rollouts/20261218-040619/`; image `olympus-task-cfr-local-classes:dbbb4847fce8`.
- Số liệu: sequence length 440.558, cửa sổ [370.757, 69.801], 1 compact, 228 request, 51 phút, 7,62 USD; agent tự kết thúc.
- Findings:
  - [MEDIUM] sát ngưỡng 500K — evidence: tín hiệu SHORT (88%) + STOPPED_EARLY.
  - [LOW] thử-sai thật qua round-trip: 66 lần build, 111 lần chạy, 23 file ở ≥ 7 giai đoạn — evidence: `analysis.md`, `workspace.diff`.
  - [LOW] `egress.log` lẫn request của run song song — evidence: pypi.org/github.com không liên quan Java.
- Đánh giá: `rollouts/20261218-040619/evaluation.md`.
- Next: rollout lại v1 để đo độ ổn định (sát ngưỡng); sau đó Mode B nếu vẫn < 500K, hoặc viết test/solution nếu ≥ 500K.
