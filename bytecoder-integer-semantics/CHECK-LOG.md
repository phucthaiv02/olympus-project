# Check log — bytecoder-integer-semantics

Task: mirkosertic/Bytecoder @ 67bb359669 (Java), thư mục task: `bytecoder-integer-semantics/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-18 | v1 (pilot, chưa có test/solution) | PASS | 0 | 5 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-18 | v1 pilot | PARTIAL — không hợp lệ (giới hạn 5 giờ), 358667 | 1 | 0 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-18 04:22
- Result: PASS
- Mode: A (task mới, theo `_scout/creator-brief-2026-12-18.md`; repo mirkosertic/Bytecoder được giao).
- Inputs: repo mirkosertic/Bytecoder @ 67bb359669316b3c2a7b1c7a1fd460870179d974 (HEAD `master`, 2026-08-08; Apache-2.0; `repo_check.sh` OK); slot 2/50 toàn platform, 0/12 của mình, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need` không in). Clone đầy đủ `Bytecoder/` (`core.autocrlf=false`).
- Run: đọc emitter JS/Wasm, `JSBackend`, `runtime.js`/`wasmruntime.js`, classlib `TLong`/`TMath`, CLI, manual. 4 ứng viên (`ideation-report.md`): A `long` 64-bit ở JS (chọn), B `int` ở JS (gộp vào A+), C `float` ở JS (loại, G13), D `Double/Float.toString` (loại, một điểm + G9). Probe 8 chương trình trong image (`probes/run.sh`: `javac` → `java` vs `compile js` + node vs `compile wasm` + node, diff; output `probes/out/`, log `probes/run-log-*.txt`): JS sai ở hầu hết ngữ cảnh `long` và `int`; Wasm đúng `long` cơ bản nhưng sai thu hẹp kiểu, trap khi chia cho 0 / `MIN/-1` / số thực → nguyên, crash ở natives `long`; classlib `TLong` sai ở cả hai → mở rộng thành A+ "số nguyên Java ở cả hai backend", đổi thư mục `bytecoder-js-long` → `bytecoder-integer-semantics`. Kiểm trùng 8 bước (`dup/`: `code_check.sh` 5 từ khoá, `dup_search.sh` 8 cụm, `pr_code_check.sh` 300 PR trên `backend/js` + `runtime.js`, `issue_check.sh show` #265 #499 #626, 15 fork + 4 nhánh, project). Viết `ISSUE.md`, `description_vi.md`, `description.md` (gtx rồi sửa tay chỗ gtx làm rơi cụm, xem `TASK.md`), `TASK.md` (G1–G15), `task.json` (`java`, `bugfix`, `junit_xml`), `Dockerfile` (base `olympus-base-jvm`: JDK 17, Maven 3.9.9, node 24; `MAVEN_ARGS=-Dmaven.repo.local=/opt/m2`; `mvn -T 1 install -DskipTests -pl cli -am` + `dependency:go-offline` + surefire-junit4; `chown -R 1000:1000` + `chmod a+rwX` cho `/app /opt/m2`). Image cuối `olympus-task-bytecoder-integer-semantics:da02f01aca26` (id `sha256:f66f557aa736…`, `image.json`; Dockerfile có `chown -R 1000:1000 /app /opt/m2`). Probe chạy trên image trước đó `1740ff5ac939` (cùng commit, Dockerfile chỉ khác dòng `chown`). Kiểm trong image với `--network none -u 1000:1000 --memory 1200m --cpus 2`: `mvn -o -q -T 1 install -DskipTests -pl core,cli` sau khi sửa một file core: 55 s (image cũ, trên bản sao do uid 1000 sở hữu) và 26 s (image cuối, ngay trên `/app`, `HOME=/home/model` không tồn tại), PASS; `compile js`/`compile wasm` + node chạy được (G14 ≈ 40–110 s/vòng). Không viết test/solution, không rollout, không push, không đụng GitHub.
- Findings:
  - [MEDIUM] G7 — phạm vi rộng: một quy tắc nhưng phủ hai backend + classlib (7 tầng, ~12 mệnh đề); có thể bị "too many requirements" hoặc 0 lần giải — evidence: `TASK.md` mục "Mệnh đề yêu cầu", "Các tầng phải sửa" — fix: không ở v1; rollout thử quyết định; nếu quá khó thì Mode B bỏ ranh giới BigInt hoặc phần `TLong`.
  - [MEDIUM] G4/G5 — "long trong JS" là giới hạn manual nêu (`manual/content/chapter-1/page-1-f.md:88-95`) và issue #265 của maintainer; 2/50 bài ẩn có thể đã nhắm vào — evidence: `dup/issue_check.txt`, `slots.sh usable` — fix: không; phần Wasm (trap, thu hẹp, `trunc_sat`) và classlib không được nêu ở đâu, giảm phần chồng.
  - [MEDIUM] P3/G14 — vòng thử ~70–110 s (Maven core+cli 55 s + dịch 5–16 s + node < 2 s), dài hơn gopherjs (~35 s) nhưng ngắn hơn llgo (phút) — evidence: đo trong image, `TASK.md` G14 — fix: không; ghi nhận cho đánh giá rollout.
  - [MEDIUM] Viết description — gtx làm rơi ba cụm (câu đầu, câu bất biến, danh sách ngữ cảnh) và chèn U+200B; bản cuối sửa tay sát tiếng Việt — evidence: `desc-vi/description.gtx-raw.md` vs `description.md`; gate `--no-translate`: 266 từ, ~9 câu, 0 flag — fix: không; nếu TPQ bắt `ai_generated` thì dịch lại theo câu ngắn hơn.
  - [MEDIUM] Dockerfile — với Dockerfile đầu (chỉ `chmod -R a+rwX`), uid 1000 chạy `mvn -o install -pl core,cli` (không `clean`) lỗi `maven-resources-plugin ... copying .../wasmruntime.js ... FileSystemException: Operation not permitted` (file `target/` của root); một lần build lại cùng Dockerfile (03:45–03:56, 2 rollout khác đang chạy) FAIL ở bước `mvn`, `-q` không cho thấy lý do — evidence: `docker run -u 1000:1000 ... mvn -o install` (log lệnh ở `TASK.md` mục Rủi ro), `image-build-retry-failed.log` — fix: đã thêm `chown -R 1000:1000 /app /opt/m2` trong cùng `RUN`; build lại PASS (`da02f01aca26`), kiểm lại uid 1000 incremental `mvn install` 26 s PASS; theo dõi build image trên platform (stage 5).
  - [LOW] Fairness — các thứ khác JVM vì lý do ngoài task: in `float/double` (`FloatSem`), `boolean` trong nối chuỗi in `0/1` (cả hai backend), `String.format` thiếu ở JS, `Long.toBinaryString`/`Long.reverse` thiếu trong classlib — evidence: `probes/out/FloatSem.*`, `probes/out/LongArith.wasm.diff` (dòng `cmp`), `probes/run-log-1.txt` — fix: test tránh các API/định dạng này; description chỉ hứa cho "chương trình chỉ tính toán với số nguyên".
  - [LOW] Môi trường — test của repo (`UnitTestRunner`) cần Selenium/Testcontainers (`selenium/standalone-chrome`), không chạy offline; test của task phải chạy CLI + node như `probes/run.sh` — evidence: `core/src/main/java/de/mirkosertic/bytecoder/core/test/UnitTestRunner.java:182-210` — fix: khi viết test.sh.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 5, LOW 2
- Next: rollout thử (`local-rollout`, `--model "sonnet[1m]"`) trước khi viết test/solution; < 250K thì quay về task-generator Mode A. Repo Maven/JVM: theo dõi RAM (`mvn` dùng `-Xmx1g`).
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-18 05:38
- Result: PARTIAL — không hợp lệ (bị cắt vì tài khoản rollout chạm giới hạn 5 giờ)
- Run: `bytecoder-integer-semantics/rollouts/20261218-050313/` (sonnet[1m], 1800m/4 CPU), 29 phút; sequence length tới lúc cắt: 358667.
- Findings:
  - [HIGH] run bị cắt — evidence: exit=1 cùng giây với llgo v3; thông báo "5-hour limit".
- Next: chạy lại sau 06:00.
