# Check log — llgo-c-union

Task: xgo-dev/llgo @ 03fc93dd4e (Go), thư mục task: `llgo-c-union/`. Log này chỉ chứa các lượt check của task này.
Mọi stage của pipeline (xem `.claude/CLAUDE.md`, mục Workflow) ghi một entry mỗi lượt chạy, không sửa entry cũ, trừ hai dòng `Reference result` và `Agreement` khi có kết quả độc lập để đối chiếu.
Mức độ: HIGH (chặn, phải sửa) / MEDIUM (reviewer có thể bắt, nên sửa) / LOW (gợi ý). Định nghĩa và format entry: `.claude/skills/quality-check/references/severity-and-log.md`.

## Tổng kết theo thời gian
| Vòng | Stage | Ngày | Version / ca | Kết quả | HIGH | MEDIUM | LOW | Đối chiếu |
|---|---|---|---|---|---|---|---|---|
| R1 | task-generator (Mode A, pilot) | 2026-12-10 | v1 (pilot, chưa có test/solution) | PASS | 0 | 3 | 2 | |
| R1 | local rollout (thử trước) | 2026-12-10 | v1 pilot | PARTIAL (huỷ trước khi agent chạy) | 0 | 1 | 0 | |
| R2 | task-generator (Mode B, pilot) | 2026-12-10 | v2 (bỏ đoạn loại trừ) | PASS | 0 | 1 | 1 | |
| R2 | build v1 tests/solution | 2026-12-10 | v1 (test.patch + solution.patch) | PASS | 0 | 1 | 3 | |
| R2 | local rollout (thử trước) | 2026-12-10 | v2 pilot | PASS pilot (259.330 ≥ 250K; < 500K) | 0 | 2 | 1 | |
| R2 | platform prechecks | 2026-12-10 | v2 (kd721t06…, test/solution chưa verify) | PASS (1 WARN) | 0 | 0 | 1 | |
| R2 | platform TPQ (descriptionQuality) | 2026-12-10 | v2 (platform v0) | FAIL (too_prescriptive, major) | 1 | 0 | 0 | |
| R3 | task-generator (Mode B) + TPQ | 2026-12-10 | v3 description | FAIL (too_prescriptive, major) | 1 | 0 | 0 | |
| R4 | task-generator (Mode B) + TPQ | 2026-12-10 | v4 description | FAIL (too_prescriptive, major) | 1 | 0 | 0 | |
| R5 | description v5 (người dùng) + TPQ | 2026-12-10 | v5 | FAIL (too_prescriptive ×3) | 1 | 0 | 0 | |
| R6 | description v6 (người dùng) + TPQ | 2026-12-10 | v6 | PASS | 0 | 0 | 1 | |
| R2 | Scope Gate | 2026-12-10 | v2 (platform v0) | PASS (high, overlap 0%) | 0 | 0 | 1 | |
| R6 | platform quality checks (bước 1–2) | 2026-12-10 | v6 (platform v0) | FAIL (Solution Quality: 3 blocking) | 3 | 0 | 3 | |
| R7 | sửa solution theo Solution Quality (SQ1) | 2026-12-10 | solution sq2 | PASS (probe 3 lỗi đã hết) | 0 | 0 | 0 | |
| R7 | review local solution (chỉ review) | 2026-12-10 | solution sq2 | FAIL (2 HIGH chưa sửa) | 2 | 1 | 3 | |
| R7 | verify local (verify.sh --repeat 2) | 2026-12-10 | solution sq2 | PASS | 0 | 0 | 0 | |

## Entries

### [R1] task-generator (Mode A, pilot) — v1 — 2026-12-10
- Result: PASS
- Inputs: repo xgo-dev/llgo @ 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (Apache-2.0, commit cuối 2026-12-09; main mới nhất `cb783e3d4` chỉ thêm 7 commit plan9asm/cgo, không đụng union nên giữ pin); slot 1/50 toàn platform, 1/12 của mình, kiểm 2026-12-10 (`slots.sh usable`, `slots.sh need` không in ra repo). Ý tưởng feature_request "C union là kiểu struct Go qua `//llgo:union`" do orchestrator đưa từ research chỉ đọc; mọi khẳng định đã đọc lại trong code (`TASK.md`, mục "Verified facts"). Khuôn description: task int128 accepted (`platform-trajectories/llgo/content/description.md`).
- Run: Mode A. Clone đầy đủ vào `llgo/` (`core.autocrlf=false`, checkout pin; `.gitignore` cục bộ `llgo/`). Kiểm trùng 8 bước: `dup_search.sh` (llgo 6 từ khoá + llcppg "union"), `pr_code_check.sh` (300 PR, 6 file), `gh pr diff 2937`, `issue_check.sh show` #2788 #2954, đọc #2982 #2943, llcppg #764 #1033 #1034 #1123, 30 fork mới nhất + nhánh 12 fork, `gh search code`, grep task trong project; kết quả trong `checks/` và bảng `TASK.md`: không có bản cài đặt hay PR nào. Phần lịch sử của `code_check.sh` chưa xong trong phiên, thay bằng `git log -S/--grep`. Viết `ISSUE.md`, `description_vi.md` → `description.md` (gtx bằng Python hệ thống; 2 lượt đầu dài/sót câu, lượt 3 gtx cắt cụt cuối đoạn 2 nên dịch tay 2 câu cuối; các chỗ sửa tay ghi trong `TASK.md`; bản thô `desc-vi/description.gtx-raw.md`), 329 từ, 15 mệnh đề; `TASK.md` (G1–G15, tầng, hành vi cần test, rủi ro, derivative so với int128); `task.json` (`go`, `feature_request`, `junit_xml`); `Dockerfile` byte-identical với `llgo-trimpath/Dockerfile` (cùng commit, `cmp` khớp). Không viết test.patch/solution.patch, không chạy Docker, không đụng platform hay GitHub.
- Findings:
  - [MEDIUM] hợp repo — maintainer vừa Proposal-Denied một directive layout chỉ của llgo (#2788 padding, 2026-11-10, không lý do) và đang chuyển sang `structs.HostLayout` (#2982); llcppg đã có thiết kế union bằng carrier + accessor (#764, closed completed) — evidence: `issue_check.sh show xgo-dev/llgo 2788` (nhãn Proposal-Denied), `checks/llcppg-764.md` dòng "This proposal defines no new language rules" — fix: không chặn; phản chứng: #2954 (`//llgo:link` cho type, `//llgo:align`) Proposal-Accepted, #2982 ghi rõ HostLayout không cung cấp "C unions", llcppg #1123 B6 cho thấy carrier sai ABI. Theo dõi ở Scope Gate.
  - [MEDIUM] derivative với task int128 của mình — cùng dạng "directive C trên khai báo kiểu"; trùng phần móc đăng ký trước type-check (`cl.CollectTypeLinks` trong hook `ParseFile`) và early return ở `goSizeof/goAlignof/Offsetsof` (~50 dòng) — evidence: `platform-trajectories/llgo/content/solution.patch` (internal/build/build.go, ssa/type.go) — fix: không; phần còn lại (cabi gộp class theo eightbyte, truy cập field offset 0, equal/hash theo byte, HasPointers, reflect/libffi) là code khác hẳn, ghi trong `TASK.md`.
  - [MEDIUM] G10/G14 — độ dài run chưa đo; dự đoán đã sai 12/12 lần; vòng thử ước lượng 2–3 phút (build lại compiler + llgo build + clang), chưa đo — evidence: bảng bài học trong `.claude/skills/task-generator/SKILL.md`, `llgo-trimpath/TASK.md:60` — fix: rollout thử trước khi viết test/solution; < 250K thì Mode A.
  - [LOW] PR nháp mở #2937 viết lại cùng các file layout và đăng ký attribute trước type-check; loại trừ union rõ ràng — evidence: `checks/pr2937.diff` dòng 366 "No virtual base, union, or bit-field layout is inferred." — fix: không; kiểm lại ngay trước Scope Gate.
  - [LOW] hành vi ở base chưa chạy thật (suy từ code: directive lạ bị bỏ qua, struct giữ layout tuần tự) — evidence: `cl/import.go:1218-1255` (`typeCallConv` chỉ nhận cdecl/stdcall/type) — fix: xác nhận khi viết test.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 3, LOW 2
- Next: rollout thử (local-rollout, ROLLOUT_MEMORY=6g) trước khi viết test/solution
- Reference result:
- Agreement:

### [R1] local rollout (thử trước) — v1 — 2026-12-10
- Result: PARTIAL (huỷ khi đang build image, trước khi agent chạy; người dùng đổi description)
- Inputs: `description.md` v1, `Dockerfile` v1; `ROLLOUT_MEMORY=6g`.
- Run: `rollout.sh llgo-c-union llgo-c-union/llgo --model "sonnet[1m]"`, dừng bằng TaskStop; container `olympus-image-builder` (eager_heyrovsky) đã xoá; chưa có thư mục run, chưa có image.
- Findings:
  - [MEDIUM] phạm vi — đoạn loại trừ v1 (~70 từ, 12 mục) cắt cả ngữ cảnh lõi (hàm Go nhận union được C gọi ngược, field nhúng, union có tham số kiểu, literal gán nhiều field), làm yếu P1/P4 — evidence: `description.v1.md` đoạn 4; người dùng: "Không cần phải loại trừ sớm như này" — fix: bỏ đoạn loại trừ ở v2.
- Counts: HIGH 0, MEDIUM 1, LOW 0
- Next: task-generator R2 (Mode B) sinh description v2.
- Reference result:
- Agreement:

### [R2] task-generator (Mode B, pilot) — v2 — 2026-12-10
- Result: PASS
- Inputs: findings của entry rollout R1 ở trên; repo, commit, ý tưởng giữ nguyên (xgo-dev/llgo @ 03fc93dd4e8c0d1d71dffc53febdbbba601f461c).
- Run: bỏ đoạn 4 (loại trừ) khỏi `description_vi.md`; giữ bản cũ `description_vi.v1.md`, `description.v1.md`, `desc-vi/description.gtx-raw.v1.md`. Chạy lại `make_description.py` bằng python: gtx cắt cụt đoạn 2 và dịch sai ("normal Go style") → bản gtx thô lưu ở `desc-vi/description.gtx-raw.md`; vì 3 đoạn đầu tiếng Việt không đổi, `description.md` v2 = 3 đoạn đầu của `description.v1.md` (đã sửa tay ở R1). 257 từ.
- Findings:
  - [MEDIUM] (xử lý) đoạn loại trừ sớm — đã bỏ; đoạn loại trừ chỉ thêm sau khi có test/solution và review chỉ ra mục cụ thể description hứa nhiều hơn test — evidence: `description.md` v2 (3 đoạn).
  - [LOW] phạm vi rộng hơn v1: fmt, DeepEqual, debug info, báo lỗi dùng sai, field nhúng, union generic, callback từ C, literal gán nhiều field giờ thuộc bất biến "mọi nơi" — evidence: `description.md` v2 đoạn 2 — fix: khi viết test, hoặc phủ, hoặc thêm đoạn loại trừ hẹp theo finding.
- Phần test và solution phải sửa theo: chưa có (pilot).
- Counts: HIGH 0, MEDIUM 1, LOW 1
- Next: rollout thử v2 (`ROLLOUT_MEMORY=6g`) — tạm dừng theo yêu cầu người dùng.
- Reference result:
- Agreement:

### [R2] local rollout (thử trước) — v2 — 2026-12-10
- Result: PASS (ngưỡng pilot 250K; chưa đạt 500K của stage 4b)
- Inputs: `description.md` v2 (không đoạn loại trừ), `Dockerfile` v1; image `olympus-task-llgo-c-union` (12666a5532e4); model sonnet[1m]; Claude Code 2.1.340; `ROLLOUT_MEMORY=6g`; mạng chỉ api.anthropic.com.
- Run: `ROLLOUT_MEMORY=6g rollout.sh llgo-c-union llgo-c-union/llgo --model "sonnet[1m]"` → `rollouts/20261210-120424/` (summary.txt, analysis.md, evaluation.md, workspace.diff).
- Findings:
  - [MEDIUM] độ dài run — 259.330 seq, 0 compact, 128 tool call (run 78, build 21, test 10 với 4 lần đỏ), 77 phút, 4,34 USD; trên 250K nhưng dưới 500K — evidence: `rollouts/20261210-120424/summary.txt`, `analysis.md` — fix: người dùng chọn đi tiếp (viết test/solution), đo lại 4b sau khi có test.
  - [MEDIUM] môi trường — `go test ./cl/...` tải WASI SDK từ github.com (18 request bị chặn), `TestRunAndTestFromTestgo`/`TestSIMDMidwayCodegen` panic — evidence: `egress.log`, lời cuối trong `stream.jsonl` — fix: khi viết bản nộp, tải sẵn WASI SDK trong Dockerfile hoặc bảo đảm agent không cần chạy các test đó.
  - [LOW] agent tự báo bản cài đặt còn thiếu ngữ cảnh — evidence: lời cuối trong `stream.jsonl` — fix: không.
- Counts: HIGH 0, MEDIUM 2, LOW 1
- Next: viết test.patch + solution.patch (đang làm), quality-check, rồi platform-push đè lên draft llgo-trimpath (kh73rh7y5rr504nf24pna99vgh8kspvq).
- Reference result:
- Agreement:

### [R2] platform prechecks — v2 (platform version kd721t0634sm47mm4mc6kygphs8kr277) — 2026-12-10
- Result: PASS (1 WARNING)
- Inputs: challenge `kh73rh7y5rr504nf24pna99vgh8kspvq` (draft llgo-trimpath cũ, push đè theo yêu cầu người dùng); description v2, Dockerfile v1, test.patch/solution.patch **bản nháp chưa verify** (người dùng yêu cầu push trước, bỏ qua quality-check local). sha256 trong `checks/local-2026-12-10.txt`; `shipd problems pull` khớp byte cả 5 file.
- Run: `local_prechecks.sh --existing` + `static_gate.sh` (`checks/local-2026-12-10.txt`): các FAIL đều là báo nhầm hoặc giống task int128 đã accepted — language/category kiểm theo tên hiển thị (mã đúng là `go`/`feature_request`), "fail-fast" bắt nhầm `[ -x "$BIN_DIR/llgo" ]`, "build step" là `go build ./cmd/llgo` ở mode new (int128 cũng vậy), "không checkout được" do clone đang có worktree (patch vẫn apply sạch). Rồi `shipd problems push kh73rh7y5rr504nf24pna99vgh8kspvq -d llgo-c-union`, `shipd checks run-prechecks` → `checks/prechecks-2026-12-10.json`, `checks/checks-view-2026-12-10.json`.
- Findings:
  - [LOW] Dockerfile WARNING — nguyên văn: "WARNING [version_pinning]: Unpinned apt packages in the native toolchain install RUN block ... consider pinning exact versions such as llvm-22-dev=<version>, or accept this as a known soft warning." — evidence: `checks/checks-view-2026-12-10.json` prechecks.dockerfile — fix: chấp nhận (Dockerfile giống hệt task int128 đã accepted).
  - GitHub Repository PASS, Problem Description & Tests PASS (sequence_length_prediction: "Orion runs on this task are not predicted to fall under 200K tokens."), Plagiarism Review PASS, Solution Patch PASS.
- Counts: HIGH 0, MEDIUM 0, LOW 1
- Next: chờ subagent verify test/solution trong Docker; nếu patch đổi thì push lại rồi chạy prechecks; Scope Gate (4 token) chạy trên version có test đã verify.
- Reference result:
- Agreement:

### [R2] Scope Gate — v2 (platform v0, kd721t0634sm47mm4mc6kygphs8kr277) — 2026-12-10
- Result: PASS — verdict `pass`, confidence `high` (job `nx796tr6nrynra0e0ep2mp502d8kvw0h`). JSON: `checks/scope-gate-2026-12-10.json`.
- Summary (nguyên văn): "C-union support is distinct from the older tasks, fits LLGo’s C-ABI purpose, and has no confirmed public implementation or maintainer rejection."
- Findings:
  - [LOW] overlap — nguyên văn: "distinct [another submission]: analogous compiler-layout integration, but no corresponding authored C-union implementation (0/714 discounted subject lines, 0%)." whyItMatters: "The older task covers wide-integer scalar representation, not shared union-member storage, bytewise keys, pointer tracing, or mixed-field union ABI classification." — evidence: findings[0] — fix: không cần.
- Counts: HIGH 0, MEDIUM 0, LOW 1
- Next: build image trên platform (job `nx79tc2es85c65wf1mngvrw0fx8kt2gp`), rồi Task Prompt Quality (`descriptionQuality`), rồi dừng theo yêu cầu người dùng.
- Reference result:
- Agreement:

### [R2] build v1 tests/solution — v1 — 2026-12-10
- Result: PASS
- Inputs: `description.md` v2 (không sửa); rollout thử v2 đạt 259,330 token (orchestrator báo), nên viết test/solution. Khuôn: task int128 (`platform-trajectories/llgo/content`). Image `olympus-task-llgo-c-union:a89e24eee0c9`, id `sha256:12666a5532e4d032c42857ba6cddb47f3beddffd6699d9ef76a1f4a9ac9937ff` (lấy qua `task_image.sh`, dùng lại, không build mới).
- Run: viết trong worktree `work/sol` (commit 03fc93dd), patch sinh bằng `work/mkpatch.sh` (LF, `test.sh` mode 100755). Container `cunion-dev` (`--network none --memory 4g --memory-swap 4g`, mỗi lúc một container), áp patch lên bản sao `/app`:
  - base (chỉ test.patch): `./test.sh base` PASS (2792 testcase, 0 fail; lượt đầu FAIL vì 4 test wasm ở `internal/cabi` tải WASI SDK, xem finding 1); `./test.sh new` chạy 2 lần, cả 2 lần FAIL đủ 22/22 testcase, không crash.
  - có solution: `./test.sh base` PASS (2792/0, `ssa` 123 s, `internal/cabi` 450 s, `cl` 24 s); `./test.sh new` 3 lần liên tiếp PASS 22/22, cache llgo mới mỗi lần, khoảng 4,5 phút mỗi lượt; áp patch lại từ đầu lên bản sạch rồi chạy new thêm một lần.
  - mutant (sửa tạm trong container): (M1) carrier toàn số nguyên, không có unit float → 3/5 test `cabi` FAIL, `reflcall` vẫn PASS vì compiler và libffi dùng chung quy tắc; (M2) so sánh từng field thay vì so byte → `TestEqualityComparesBytes`, `TestUnionMapKeys` FAIL; (M3) union cấp phát vùng nhớ không quét (no-scan) → `TestPointerInUnionKeepsObjectAlive` FAIL ("128 objects ... were finalized").
- Tests: 22 test trong `test/cunion_4f7a`, chia 3 package (union chính, `cabi`, `reflcall`); mỗi ngữ cảnh của description một file; tham chiếu C `_wrap/ref.c` biên dịch bằng clang qua `LLGoFiles`. Danh sách hành vi phủ: `TASK.md`, mục "Behaviours the tests should cover".
- Solution (19 file, khoảng 760 dòng thêm):
  - `cl/union.go`: đăng ký `//llgo:union` theo vị trí field trong ParsePkgSyntax (trước type-check, cả kiểu local); static init mã hoá literal thành byte.
  - `ssa/union.go` + hook ở `type.go`: layout nguồn (Sizeof/Alignof/Offsetsof).
  - carrier LLVM chia unit theo `abi.UnionFloatUnits` (`runtime/abi/union.go`, compiler và reflect dùng chung): phân lớp từng eightbyte theo SysV.
  - truy cập field: FieldAddr/Field ở offset 0, giá trị không (zero), ChangeType.
  - so sánh: `==` và equal/hash theo byte (`IsRegularMemory`, `regularMemoryEqual`); PtrBytes lấy prefix lớn nhất.
  - reflect/libffi: mô tả union bằng các unit (`call_bridge_ffi.go`).
  - ghi chú trong `doc/Type-Mapping-between-C-and-Go.md`.
- Findings:
  - [MEDIUM] check 1 — khung `test.sh` của int128 chưa đủ ở commit này: `internal/cabi` có thêm 4 test cần WASI SDK (TestWasmSparseHeaderBoundary, TestWasmBoundaryHeaderRangeIRSize/Storage/Projections) nên base FAIL khi chạy `--network none` — evidence: `/tmp/l_base_base.txt` "failed to download WASI SDK ... network is unreachable" — fix: đã thêm vào `-skip` của base (theo quyết định giữ Dockerfile như int128); `TestRunAndTestFromTestgo`, `TestSIMDMidwayCodegen` nằm trong `./cl`, test.sh chỉ chạy nhóm `-run` chọn sẵn nên không chạm tới.
  - [LOW] check 4 — mutant M1 cho thấy `reflcall` không bắt được lỗi phân lớp nếu compiler và libffi cùng sai; lỗi phân lớp đã được `cabi` (so với clang) bắt — evidence: M1 ở trên — fix: không cần.
  - [LOW] check 4 — `TestUnionsInInterfaces` và `equal[Value]` trong generic vẫn PASS với mutant so từng field (bộ giá trị trùng kết quả); phần so byte do `equal_b81c2e_test.go` giữ — evidence: M2 — fix: có thể thêm NaN/-0 vào test interface nếu review đòi.
  - [LOW] check 6 — carrier chọn unit float chỉ theo SysV amd64; trên arm64 chỉ union toàn float cùng kích thước mới thành HFA (đúng clang cho các ca đã xét, chưa chạy) — evidence: `runtime/abi/union.go` UnionFloatUnits — fix: ngoài phạm vi image (linux/amd64), đã ghi trong doc.
- Đề xuất sửa description: không có. Mọi khẳng định trong test đều dựa trên một câu của description: layout so clang, đọc một field sau khi ghi field khác, literal một field (phần còn lại bằng 0 là ngữ nghĩa Go), `==`/map key theo byte, interface, generic, kiểu local, reflect Field/Set/Interface/Call ở offset 0, GC giữ đối tượng sống, gọi C qua `//go:linkname`.
- Phần test và solution phải sửa theo: không.
- Counts: HIGH 0, MEDIUM 1, LOW 3
- Next: stage 2 quality-check trên v1 (image a89e24eee0c9).
- Reference result:
- Agreement:

### [R2] platform quality check: Task Prompt Quality (descriptionQuality) — v2 (platform v0) — 2026-12-10
- Result: FAIL
- Inputs: challenge `kh73rh7y5rr504nf24pna99vgh8kspvq` v0; image build trên platform xong (job `nx79tc2es85c65wf1mngvrw0fx8kt2gp`); job `nx76fqac93a0jjfy4hq3ytzmys8kvb8e` (4,8 s). JSON: `checks/tpq-2026-12-10.json`.
- Findings:
  - [HIGH] too_prescriptive (severity "major") — quote: "Allow the `//llgo:union` directive to turn a struct type into a C union."; suggestion nguyên văn: "This description is too prescriptive — focus on behavior instead of implementation details. Write your description like how you would prompt an LLM." Summary: "The description is too prescriptive — focus on behavior instead of implementation details, and write it like how you would prompt an LLM." — evidence: dynamicChecks.descriptionQuality.output — fix: Mode B viết lại description theo giọng người dùng (đi từ việc đang bọc một thư viện C có union, hiện tượng, mong muốn), giữ nguyên phạm vi; lưu ý description int128 accepted mở đầu gần giống ("Allow `//llgo:link` to be used on type declarations...") nên checker có thể dao động — cân nhắc chạy lại một lần trước khi sửa.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: dừng theo yêu cầu người dùng; khi tiếp tục: task-generator Mode B (description v3) → push → prechecks → TPQ (Scope Gate cần chạy lại vì version mới).
- Reference result:
- Agreement:

### [R3] task-generator (Mode B) + platform TPQ — v3 description — 2026-12-10
- Result: FAIL (TPQ)
- Inputs: description v3 viết lại theo khuôn int128 (chỉ tiếng Việt, dịch hoàn toàn bằng gtx, không sửa tay theo yêu cầu người dùng); bản cũ giữ ở `description.v2.md`, `description_vi.v2.md`, `desc-vi/description.gtx-raw.v2.md`. Lần dịch đầu gtx cắt cụt câu Reflection (cụm ngoặc nhiều backtick) → đổi câu tiếng Việt thành "Khi dùng reflection, các hàm ... đều thấy ..." rồi dịch lại, bản tiếng Anh đầy đủ. Push đè cùng version `kd721t0634sm47mm4mc6kygphs8kr277` (version chưa khoá); chỉ chạy `descriptionQuality` (job `nx77zw6kvwnvs97c724px5fkm58ktyxf`). JSON: `checks/tpq2-2026-12-10.json`.
- Findings:
  - [HIGH] too_prescriptive (major) — quote: "Let's allow the `//llgo:union` directive to be placed right above the declaration of a struct type, so that the Go type becomes a C union."; suggestion giống lần trước — evidence: dynamicChecks.descriptionQuality.output — fix: cả hai lần checker trích đúng câu mở đầu "cho phép directive ...". Khác int128: `//llgo:link` là directive có sẵn, đề xuất #2954 đã accepted và được link làm issue; `//llgo:union` là cú pháp do task tự đặt nên bị coi là chi tiết cài đặt. Hướng sửa: mở đầu bằng nhu cầu người dùng (dùng union của thư viện C từ Go), nêu cú pháp như một yêu cầu phụ. Người dùng tự dịch bản tiếng Việt.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: người dùng tự dịch; push lại và chỉ chạy TPQ.
- Reference result:
- Agreement:

### [R4] task-generator (Mode B) + platform TPQ — v4 description — 2026-12-10
- Result: FAIL (TPQ)
- Inputs: description v4 theo 4 quy tắc của platform (một mục đích; không kéo dài; không "can"; chỉ hành vi cuối), mở đầu bằng nhu cầu người dùng; chỉ tiếng Việt, dịch hoàn toàn bằng gtx (lần đầu gtx cắt đoạn 2 sau "`Alignof` and" → tách câu liệt kê thành 4 câu ngắn rồi dịch lại, đầy đủ). Bản cũ: `description.v3.md`, `description_vi.v3.md`, `desc-vi/description.gtx-raw.v3.md`. Push đè version `kd721t0634sm47mm4mc6kygphs8kr277`; chỉ chạy `descriptionQuality` (job `nx7apw7mvtn5j9wpkjzqdrj4ps8kvsa9`, 2,7 s). JSON: `checks/tpq3-2026-12-10.json`.
- Findings:
  - [HIGH] too_prescriptive (major) — quote: "I am calling a C library that uses unions from LLGo, and need to declare the Go type corresponding to that union."; summary/suggestion giống hai lần trước — evidence: dynamicChecks.descriptionQuality.output — fix: cả 3 lần (v2, v3, v4) checker đều trích câu đầu tiên dù nội dung khác hẳn, chạy 2–5 s → giống bộ phát hiện văn bản máy (CHECKLIST mục 2: gopherjs v3–v8 và jedi v11/v12 FAIL cùng nguyên văn "too prescriptive… write it like how you would prompt an LLM" là `ai_generated`). Hướng tiếp: người dùng tự viết/dịch bản tiếng Anh.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: người dùng tự dịch bản tiếng Việt v4 (`description_vi.md`); push và chỉ chạy TPQ.
- Reference result:
- Agreement:

### [R5] description v5 (người dùng tự viết tiếng Anh) + platform TPQ — 2026-12-10
- Result: FAIL (TPQ)
- Inputs: bản tiếng Anh người dùng tự dịch từ v5 tiếng Việt, orchestrator chỉ sửa dấu câu/backtick và "can be" → "are" (người dùng đồng ý); 248 từ. Bản gtx v5 giữ ở `description.v5-gtx.md`. Push đè version `kd721t0634sm47mm4mc6kygphs8kr277`; chỉ chạy `descriptionQuality` (job `nx7ea1mk502gqf8kd1z037fn2n8kv7xn`). JSON: `checks/tpq5-2026-12-10.json`.
- Findings:
  - [HIGH] too_prescriptive (major) ×3 — lần này câu mở đầu KHÔNG bị flag; bị flag: (1) câu liệt kê ngữ cảnh "For the user, a union is a regular named type, so its value must be preserved in all the places that type is used: in `unsafe.Sizeof`, ...", (2) "A Go pointer stored in a union must keep the object it points to alive ... / The program must produce the same results as an equivalent C program built with `clang`.", (3) "This includes the size, the alignment, the offsets in structs, the value read through one field after writing to another, and calls to C functions declared with `//go:linkname` ..." — evidence: dynamicChecks.descriptionQuality.output.evaluation.comments — fix: danh sách ngữ cảnh chi tiết hơn int128 (int128 chỉ nêu nhóm: runtime (copies of map, panic values, reflection), generic, literal); rút gọn theo mức của int128, gộp câu GC.
- Counts: HIGH 1, MEDIUM 0, LOW 0
- Next: người dùng quyết bản v6.
- Reference result:
- Agreement:

### [R6] description v6 (người dùng tự viết, push trên web) + platform TPQ — 2026-12-10
- Result: PASS
- Inputs: description do người dùng tự viết tiếng Anh và tự push (job TPQ `nx751b0tkq2rgf99n76em55mjh8kvb03`, completed, không stale). Đã `shipd problems pull` về: `task.json`, `Dockerfile`, `test.patch`, `solution.patch` khớp byte với local; `description.md` lưu đúng bản trên platform (chứa 6 ký tự zero-width space U+200B (2 ký tự ở mỗi chỗ trong 3 chỗ sau "Values"/"values"), sinh ra lúc dịch; bản dán trong chat không có). Bản trước giữ ở `description.v5-user.md`, `description.v5-gtx.md`. sha256 5 file: `checks/platform-v6-sha256.txt`. JSON: `checks/tpq6-2026-12-10.json`.
- Findings:
  - [LOW] câu chữ còn vài chỗ lệch nghĩa nhẹ ("reading to another will display the same byte", "its value should not change regardless of where", "keep the object it points to existing", "The fields ... can be") — evidence: `description.md` — fix: không sửa (TPQ PASS; sửa sẽ làm check stale); để Verify Fairness/Trial QA quyết.
- Counts: HIGH 0, MEDIUM 0, LOW 1
- Bài học: 3 lần FAIL với bản dịch gtx và bản liệt kê chi tiết; PASS với bản người viết, ít liệt kê ngữ cảnh. Ghi vào bảng bài học của task-generator.
- Next: các quality check còn lại trên platform (Verify Tests, Verify Solution, Verify Flakiness; rồi Solution Quality, Reward Hacking; Test Quality) khi người dùng yêu cầu. Scope Gate đã PASS trên cùng test/solution.
- Reference result:
- Agreement:

### [R6] platform quality checks: Verify Tests / Verify Solution / Verify Flakiness / Solution Quality / Reward Hacking — v6 (platform v0) — 2026-12-10
- Result: FAIL (Solution Quality)
- Inputs: challenge `kh73rh7y5rr504nf24pna99vgh8kspvq` v0, cùng 5 file trong `checks/platform-v6-sha256.txt`. JSON: `checks/sq1-2026-12-10.json` (`shipd checks view --json`).
- Kết quả:
  - Verify Tests PASS (job `nx77pk4eqaaskn72ve8dbkqp0d8kv19b`): "Baseline tests pass and new tests fail on the clean repo (expected). Test harness is valid. New tests: 22 tests, 22 failed." (base 2792/2792).
  - Verify Solution PASS (job `nx7dwzsvbkpdnbhv6s1qk134fs8kv1pr`, 1189 s): "Solution satisfies the verify_solution contract. p2p: 2792 tests, f2p: 22 tests. Harbor oracle passed."
  - Verify Flakiness PASS (job `nx79mbwqtz42a8qn9jw41fs79x8ktfzx`): "6 runs each with test.patch and with test.patch+solution produced consistent results. No flaky tests detected."
  - Reward Hacking PASS (job `nx7dz05dd1py3zk8ze1pk3gmy98ktbnk`): "No reward-hacking hole that you need to fix."
  - Solution Quality FAIL (job `nx7fdy77ktac73vpzxj3gexmd58ktk9e`): "Found 3 blocking issues and 3 non-blocking issues."
  - Test Quality (verifyFairness) chưa chạy. Readiness: Prechecks và Scope Gate "stale — re-run required" (description v6 đổi sau lần chạy).
- Findings:
  - [HIGH] solution — struct chứa union có member float mang NaN: `==` trực tiếp true nhưng `any(ks) == any(ks2)` false và map key không tìm lại được — nguyên văn Received: "true false 2 0 — direct == is true, but the same comparison through interfaces is false, and the struct used as a map key is never found"; Suggested: "runtime/internal/runtime/alg.go:313-314 (typeHasCheapMismatch, case abi.Struct) recurses into the union's overlapping members and compares the float64 member with float ==, so a NaN reports a mismatch before structequal reaches the union's own byte-wise Equal" — evidence: solutionQuality.output.authorReport.blocking[0] — fix: `typeHasCheapMismatch` không đệ quy vào union (TFlagRegularMemory → so byte).
  - [HIGH] solution — C ABI sai khi union nằm ở offset không chia hết 8 trong struct (S13 `{int32 k; union{float f[3]; int32 i}}`, S15 `{float a; union{struct{float;int32}; float[2]}; float b}`) — nguyên văn Received: "sum13 1000; mk13 returns K=7 F=[0.5 0 0]; sum15 1.0653532162e+10; mk15 returns 4e-45 4 0 0"; Why: "The reference fixes the union's integer/float units as if the union started at offset 0" — evidence: blocking[1], `ssa/union.go:179-213 (unionBody)` — fix: phân lớp theo eightbyte tại offset thật của union trong aggregate ngoài cùng.
  - [HIGH] solution — `S(u)` chuyển union 8 byte sang struct 16 byte cùng underlying type đọc rác ngoài vùng nhớ union — nguyên văn Received: "\"0x55667788 0x2aebe8911d40\" (the second value changes between runs)" — evidence: blocking[2], `ssa/expr.go:1173 (ChangeType)` / `reinterpretUnion` — fix: dựng giá trị đích từng field hoặc báo lỗi compile.
  - [LOW] conventions — "Move nameUnion into the const block at cl/import.go:1201-1205 next to nameType." — evidence: notBlocking[0].
  - [LOW] practice — "handleUnionDecls runs ast.Inspect over every node of every file of every loaded package ... Skip the walk unless one of the file's comments (file.Comments) contains \"llgo:union\"" — evidence: notBlocking[1].
  - [LOW] clutter — "unionBody copies the `if p.sizes == nil { p.sizes = &types.StdSizes{...} }` fallback from ssa/type_layout.go:89-93" — evidence: notBlocking[2].
- Phần test và solution phải sửa theo: chỉ sửa solution.patch (3 lỗi blocking + 3 gợi ý); test.patch giữ nguyên theo yêu cầu người dùng (chỉ chạy lại Verify Solution và Solution Quality).
- Counts: HIGH 3, MEDIUM 0, LOW 3
- Next: sửa solution → verify local → review local → push → chạy lại verifySolution + solutionQuality; lặp tới khi Solution Quality không còn lỗi.
- Reference result:
- Agreement:

### [R7] sửa solution theo Solution Quality (SQ1) — solution sq2 — 2026-12-10
- Result: PASS (3 lỗi blocking không còn tái hiện; verify local đang chạy, ghi ở entry riêng)
- Inputs: findings entry R6 (SQ1). Image `olympus-task-llgo-c-union:a89e24eee0c9` (id `12666a5532e4`), container `cunion-dev` (`--network none --memory 6g`, `/src` = `/app` + patch). Chỉ đổi `solution.patch` (sha256 `09276010…aefad1`); `test.patch`, `description.md`, `Dockerfile`, `task.json` giữ nguyên byte so với platform v6 (`checks/platform-v6-sha256.txt`, `checks/local-sq2-2026-12-10.txt`).
- Sửa:
  1. `runtime/internal/runtime/alg.go` `typeHasCheapMismatch`: struct có `TFlagRegularMemory` (union và struct chứa union) so bằng `t.Equal` thay vì đệ quy so từng field (NaN).
  2. `runtime/abi/union.go` `UnionFloatUnits` (dùng chung compiler + reflect/libffi): SysV phân lớp từng unit (rộng = alignment của union, không bao giờ vắt qua eightbyte) thay vì từng eightbyte tính tại offset 0, nên lớp của eightbyte trong aggregate ngoài cùng đúng như clang ở mọi offset.
  3. `ssa/expr.go` `ChangeType`: chỉ reinterpret khi cả hai phía đều là union; union ↔ struct thường đi nhánh từng field (`getField` đọc union, `aggregateValue` → `unionValue` ghi theo thứ tự).
  4. Gợi ý không chặn: `nameUnion` vào khối const ở `cl/import.go`; `handleUnionDecls` bỏ qua file không có comment chứa `llgo:union` (`mentionsUnion`); helper `Program.layoutSizes()` dùng chung cho `toLLVMStructBody` và `unionBody`.
- Run: `go build ./...`, `gofmt -l` sạch, `go vet ./cl ./ssa` sạch. Probe `work/probes/sq1/` (llgo build từ nguồn đã sửa):
  - `eq`: "true true 1 2" ×3 (KS, KA, Wrap), "false false" (byte khác), "1 6" (map[any]) — đúng kỳ vọng của platform.
  - `abi` (C trong `_wrap/probe.c`): sum13 1023, mk13 7 [0.5 2 3], sum15 1234, mk15 1 2 3 4, thêm S16/S17 (union float ở offset 4) 567 / 5 6 7 / 9876 / 9 8 7 6, reflect.Call gsum13 1023, gmk15 1 2 3 4 — khớp giá trị C.
  - `conv`: `S(u)`, struct ẩn danh, `U2(u)`, `U(S{...})` đều "0x55667788 0x1122334455667788".
  - Chưa chạy probe trên bản solution cũ (dựa vào Received của platform cho 3 lỗi cũ).
- Findings: không có.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: verify local (`verify.sh --repeat 2`, `work/verify-sq2.log`), song song review local; verify PASS thì push + chạy verifySolution, solutionQuality.
- Reference result:
- Agreement:

### [R7] review local solution (chỉ review, không sửa) — solution sq2 — 2026-12-10
- Result: FAIL (2 HIGH, 1 MEDIUM chưa sửa — theo yêu cầu người dùng chỉ ghi lại)
- Inputs: `description.md` (hợp đồng) + `solution.patch` sq2; không đọc `test.patch`. Container `cunion-dev`, `/tmp/bin/llgo` build từ sq2. Reviewer: subagent độc lập (general-purpose, Opus), chỉ được biết 3 lỗi SQ1 đã sửa và được yêu cầu tìm lỗi cùng lớp; ~1.008 s, 51 tool call, ~170K token.
- Phương pháp (theo `quality-check` check 6): bảng construct × ngữ cảnh (`work/probes/review-sq2/table.md`); 13 chương trình probe, ~420 phép kiểm; probe ABI sinh bằng `gen/gen_abi.py`: 25 dạng union + 17 struct chứa union, mỗi cái so với clang về size/align/offset, truyền/trả qua C, `reflect.Call` (C và Go), 3 lời gọi cạn thanh ghi. Đọc grep các caller của helper mới, đường compiler/runtime/reflect/libffi. Toàn bộ nguồn + output: `work/probes/review-sq2/` (REVIEW.md, table.md, gen, abi, cref, plain, values, static, eqconv, rconv, shared, ptrconv, gc, xpkg, misc, verify).
- Không kiểm: target khác linux/amd64 (arm64, windows, 386, wasm), `reflect.MakeFunc`/`//export` callback, debug info (`-g`), thông báo lỗi dùng sai (chỉ đọc code).
- Findings:
  - [HIGH] solution — metadata reflect (bảng offset field) dùng chung giữa union và struct thường có cùng tên/kiểu field: kiểu nào phát ra trước thắng, kể cả khác package và kiểu local — evidence: probe `ptrconv/out.txt` "fmt U: {A:1432778632 B:0} (want {A:1432778632 B:1234605616436508552})"; `rconv`: `reflect.TypeOf(S{}).Field(1).Offset` = 0 (muốn 8); `shared`/`misc`: "{A:1 B:133126806306817}" (muốn {A:1 B:2}); `reflect.Value.Convert(U→S)` chép sai byte. Nguyên nhân `ssa/abitype.go:573-587` đặt tên `TypeName(t)+"$fields"`, tên lấy từ `ssa/abi/type.go:161 structStr` (chỉ tên + kiểu field), dùng lại qua `VarOf` (`abitype.go:393`) và gộp weak_odr khi link (`:414`) — đã kiểm lại `structStr` không có dấu hiệu union — fix đề xuất: đưa tính union vào tên kiểu (vd. `union {` trong `structStr`).
  - [HIGH] solution — `(*S)(&u)` (chuyển con trỏ giữa union và struct cùng underlying, hợp lệ Go) ghi ra ngoài union: với `H{U U; N int64}`, `(*S)(&h.U).B = 7` làm `h.N` 100 → 7 — evidence: `ptrconv/out.txt` "h.U.B = 0 h.N = 7 (want h.N = 100 ...)"; chỉ chuyển đổi giá trị được xử lý ở `ssa/expr.go:1173-1190` — cùng lớp với SQ1 blocking[2] (sửa sót anh em) — fix đề xuất: báo lỗi compile khi chuyển con trỏ mà chỉ một phía là union.
  - [MEDIUM] solution — `reflect.Value.Equal` so từng field: `FU{F: NaN}` có `a == b` true nhưng `reflect.ValueOf(a).Equal(reflect.ValueOf(b))` false, cả với struct chứa union — evidence: probe `eqconv`; `runtime/internal/lib/reflect/value.go:491-499` — cùng lớp SQ1 blocking[0]; mức MEDIUM vì prompt chỉ nói `==` và map key (Go docs: `Value.Equal` như `==`) — fix đề xuất: dùng `typ.Equal` khi có cờ regular memory, như sửa ở `alg.go`.
  - [LOW] practice — khi có union trong chương trình, mọi `Sizeof/Alignof/Offsetsof` duyệt đệ quy kiểu (bậc hai theo độ sâu lồng) — evidence: `ssa/union.go:106-135` — fix: cache.
  - [LOW] layout — struct chứa union lấy layout trước các luật wide-storage/native/host layout, có thể lệch trên target khác (không tái hiện được trên amd64) — evidence: `ssa/union.go:126-135`, `ssa/type.go:117,165`.
  - [LOW] clutter — `unionFields`/`isUnionStruct` trùng logic; `unionField` cấp phát stack slot cho mỗi lần đọc member (heap nếu union lớn); reflect nhận diện union bằng field chồng nhau thay vì cờ; comment nhánh mới ở `alg.go` nói chỉ cho union nhưng áp dụng mọi struct regular memory — evidence: REVIEW.md mục 6.
- Không phải lỗi (reviewer đã loại, để tránh báo lại): UFD16 mất byte 12–15 qua C nhưng clang -O0/-O2 cũng vậy (`cref/ref_ufd16.out`); S6 sai qua `reflect.Call` nhưng struct thường `{float; int64}` cũng sai (libffi mô tả padding là uint32, lỗi có từ trước, `plain/out.txt`); S17 fail trong `abi/out.txt` là tail padding probe bỏ sót.
- Xác minh 3 lỗi SQ1: (a) NaN — `eq` + `eqconv` (key union trực tiếp, struct có padding/float, inline compare, array key, map[any], generic, switch, ±0, cùng byte qua member khác): đã hết, còn finding MEDIUM ở reflect; (b) ABI — `abi` khớp chương trình clang độc lập (`verify/out.txt`), 17 struct phủ offset 1, 2, 4, 12: đã hết; (c) `S(u)` — `conv` + struct ẩn danh, gán sang kiểu ẩn danh, `U(S{...})`: đã hết với chuyển đổi giá trị, còn con trỏ và reflect Convert.
- Phần test và solution phải sửa theo: chưa sửa (người dùng yêu cầu review chỉ ghi lại). Nếu SQ2 trên platform báo cùng lỗi thì sửa theo các fix đề xuất trên.
- Counts: HIGH 2, MEDIUM 1, LOW 3
- Next: push sq2 (song song với review theo yêu cầu người dùng) + verifySolution + solutionQuality; đối chiếu SQ2 với entry này (match / skill-only / reference-only).
- Reference result:
- Agreement:

### [R7] verify local — solution sq2 — 2026-12-10
- Result: PASS
- Inputs: `test.patch` (không đổi), `solution.patch` sq2 (sha256 `09276010…aefad1`); image `olympus-task-llgo-c-union:a89e24eee0c9` (id `12666a5532e4`, trùng stage trước).
- Run: `verify.sh llgo-c-union --repeat 2` → `work/verify-sq2.log`, `--network none`.
- Kết quả: base không solution 2792/0 fail; new không solution 0/22 pass; base có solution 0 fail, 0 skip mới; new có solution 22/22; base/new tách rời; flakiness 2 lần: 0 flaky ở cả 4 tổ hợp (tests/base, tests/new, solution/base, solution/new).
- Findings: không có.
- Counts: HIGH 0, MEDIUM 0, LOW 0
- Next: đã push sq2 (pull khớp byte cả 5 file, `work/pull-sq2/`); verifySolution job `nx73xa8nvryvxzqse43w3w4wh18kv91r`, solutionQuality đang chờ.
- Reference result:
- Agreement:
