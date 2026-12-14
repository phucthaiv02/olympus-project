# Mẫu lỗi từ các task rejected/accepted — cơ sở để gộp test/solution/review vào task-generator

Nguồn: 26 `CHECK-LOG.md` trong `tasks/rejected/*/` (accepted không có CHECK-LOG), README của 38 task, `SUBMISSION.md` của các task kiểu cũ (golua, gopherjs-evaluation-order, myst, otto, xgo-*, jedi, gopherjs-pointer, first_chall). Có đối chiếu `docs/CHECKLIST.md` và bảng bài học trong `.claude/skills/task-generator/SKILL.md` khi log tham chiếu.
Cách ghi tham chiếu: `<task> [Rn] <stage>` = entry trong CHECK-LOG của task đó; `SUB` = SUBMISSION.md của task.
Lưu ý thời kỳ: jedi, gopherjs-pointer, golua, otto, myst, xgo-*, first_chall chạy theo quy trình cũ (Nova, Auto Review, expert review, Contest). Từ 2026-12-09 không còn Auto Review/Contest; Solution Quality, Test Quality, Trial QA soi cùng loại lỗi, và **không còn Contest** nên lỗi kiểu `FAIL_UNDOCUMENTED_REQUIREMENT` phải chặn từ trước.

---

## 1. Kết cục từng task (1 dòng/task)

Nhóm A — bỏ vì run quá ngắn (local rollout Sonnet, ngưỡng 500K, cắt 250K):
| Task | Kết cục | Nguyên nhân gốc | Bằng chứng |
|---|---|---|---|
| bramble-defer | FAIL 4b, 170K | gqlgen có sẵn transport multipart; luồng boundary step chỉ đường; agent làm đủ rồi dừng | bramble-defer [R1] 4b |
| bramble-partial-errors | FAIL pilot, 52K | `go test` vài giây + description đưa đủ ví dụ vào/ra làm oracle | [R1] local rollout |
| bramble-serial-mutations | FAIL pilot, 40K | agent viết đường thực thi riêng cho mutation, né hết bẫy | [R1] local rollout |
| codechecker-report-fixits | FAIL 4b, 87K | mỗi tầng vài dòng theo mẫu notes có sẵn; xong 4 phút | [R1] 4b |
| globstar-module-resolution | FAIL 4b, 56K (prechecks đã dự đoán Orion ~195K) | module mới độc lập, API nêu tên trong description | [R1] stage 3 + 4b |
| gopherjs-runtime-errors | FAIL pilot, 142K | điểm phát lỗi grep được; thông báo gc có sẵn trong GOROOT để chép | [R1] local rollout |
| gotreesitter-injection-ranges | FAIL 4b, 98K | thuật toán chuẩn upstream (tree-sitter), một hàm dùng chung | [R1] 4b |
| icalendar-vtimezone-resolution | FAIL 4b, 135K (prechecks dự đoán ~199K, similar_idea 0.760) | gói trong 1 package, oracle `zoneinfo` stdlib để tự kiểm | [R1] stage 3, 4b |
| llgo-deadlock-detection | FAIL pilot, 181K (lần 3, 6 GB) | chỉ sửa runtime, đọc `runtime/` là thấy hết, 0 lần test đỏ | [R1] rollout lần 3 |
| llgo-trimpath | FAIL 4b, 163K | thay chuỗi đường dẫn ở điểm grep được; không lỗi lúc chạy | [R1] 4b |
| manifold-ext-optional-params | FAIL 4b, 187K | tái dùng cơ chế params có sẵn; Maven nhanh; 0 lần đỏ | [R1] 4b |
| networknt-draft3 | FAIL 4b, 126K | chép dialect Draft 4 + suite draft3 có sẵn để tự kiểm | [R1] 4b |
| pkl-codegen-self-types | FAIL 4b, 109K | chép từ generator Java sang Kotlin | [R1] 4b |
| pkl-recursive-typealias | FAIL pilot, 78K (similar_idea 0.847) | một điểm quyết định (bộ đếm độ sâu) | [R1] stage 3, 4b |
| thymeleaf-text-fragments | FAIL 4b, 81K | chép handler fragment của markup | [R1] 4b |
| sonic-inline-fields | pilot 270K (<500K), đề xuất Mode A | oracle jsonv2 trong image, `go test` vài giây, agent so ~150 ca | [R1] local rollout |
| tinygrad-complex-dtypes | pilot 279K, đề xuất Mode A | không build, NumPy oracle, agent tự tạo hook chung `IMAG/COMPLEX` | [R1] local rollout |
| brython-exception-context | pilot 247.5K; bỏ | P3 yếu (~1 s/vòng), CPython trong image → agent fuzz 400 chương trình; pilot Sonnet pass 32/33 test new (quá dễ) + TPQ FAIL 11 vòng | [R1] rollout, build v1, [R2] |

Nhóm B — bỏ vì trùng/đã có lời giải công khai (Scope Gate / Plagiarism):
| Task | Kết cục | Lý do nguyên văn ngắn | Bằng chứng |
|---|---|---|---|
| fastjsonschema-unevaluated | Scope Gate drop, publicly-solved | "An open PR in a fork of this very repository already contains working ... implementations" (43/63 test) | [R1] Scope Gate |
| goawk-runtime-error-positions | Scope Gate drop, derivative | "84/188 discounted subject lines, 44.7%"; slot hiện 0/50 nhưng có ≥5 bài cũ | [R1] stage 4 |
| myst-only-directive-headings | Scope Gate drop, publicly-solved | PR mở #1102 phủ 9/16 test (56%) | myst SUB |
| golua-debug-library | Scope Gate drop, publicly-solved (2026-10-20) | port trực tiếp từ ldblib/ldebug.c của Lua tham chiếu | xgo-go-expression SUB, xgo-virtual-fields SUB |
| otto-strict-mode | Scope Gate drop, duplicate (2026-10-20) | "most visible gap", repo 6/50 | otto SUB, xgo-virtual-fields SUB |
| xgo-static-members | Scope Gate drop, publicly-solved (2026-10-22) | commit trên fork của PR #2792 phủ 5/7 test | xgo-index-operators SUB |
| xgo-virtual-fields | Plagiarism "derivative" của bài cũ | — | xgo-slice-spread SUB |
| gopherjs-evaluation-order | Scope Gate reject (lý do không ghi lại) | — | xgo-static-members SUB |

Nhóm C — bỏ vì repo / môi trường:
| prolog-coroutining | precheck github_setup FAIL | "No commits in the past year" (activeMaintenance fail) | [R1] prechecks |
| jpype-generic-conversions | pilot không hợp lệ (144K), không chạy lại | Dockerfile: agent non-root không ghi được `_jpype.so` trong site-packages | [R1] rollout, [R2] |

Nhóm D — vòng lặp check kéo dài rồi bỏ (quy trình cũ):
| jedi-overload-arguments | bỏ sau R7 | TPQ FAIL 6 lần (`ai_generated` ×3 vòng, "too many requirements" ×3), verifyFairness 2, solutionQuality 3; khi gom description thành "normal typing rules" thì rollout 0/11 (TypeVar thành bức tường) | jedi bảng tổng kết, [R5] runs |
| gopherjs-pointer-conversions | bỏ sau R17 | solutionQuality FAIL ≥9 vòng; quá dễ (Orion 1/1, Vega 3/3) ↔ quá khó (0/15) dao động theo từng test cổng; expert review 7 HIGH; v3 0/15, closure fail 15/15 | bảng tổng kết, [R11]…[R17] |

Nhóm E — dừng trước khi xong / không có log:
| gotreesitter-nested-rewrite | chỉ pilot gen, không rollout | tự đánh G6/G10 RISK high (1 package, `go test` vài giây), tiền lệ 78K/98K | [R1] gen |
| llgo-c-bitfields | pilot 362K → Mode B v2, chưa rollout | derivative với llgo-c-union cùng repo; xếp sau | [R1], [R2] |
| xgo-slice-spread, xgo-go-expression, xgo-index-operators, rust-analyzer-semantic | không chạy check / không log | slice-spread: solution ~140 dòng (tự ghi rủi ro quá dễ); go-expression: CHECKLIST §5 "go test trong Dockerfile = hard fail"; index-operators: description 552 từ | SUB, CHECKLIST §5 |

Accepted: first_chall (go-jsonnet `??`/`?.`), llgo-link-type (int128) — xem mục 4.

Thống kê: 18/38 chết vì độ dài run (mọi ý tưởng rollout local: 40K–279K, chỉ int128 441–576K và llgo-c-union 259K pilot); 8 vì trùng/công khai; 2 môi trường/repo; 2 vòng check bất tận; còn lại dừng giữa chừng.

---

## 2. Check của platform từng FAIL — lý do nguyên văn và cách sửa

### 2.1 Prechecks
| Check | Nguyên văn | Task / entry | Sửa |
|---|---|---|---|
| predictable_test_names FAIL | "Some new test files use predictable names that an implementer would also pick ... `www/tests/exc_ctx_4b9e21/test_exception_context.py`" (thư mục có hash nhưng tên file không) | brython [R1] prechecks | đổi tên file thành `test_exception_context_7d3f19.py` → PASS |
| predictable_test_names FAIL | "`analysis/module_graph_test.go` test file may cause test name collisions … rename these test files to include a random hash" | globstar [R1] stage 3 | `module_graph_6916f8_test.go` → PASS |
| category_alignment FAIL | "Suggested category: bugfix. The primary goal is correcting wrong behavior…" | gotreesitter-injection [R1] stage 3 | đổi `feature_request`→`bugfix` → PASS |
| github_setup FAIL | "No commits in the past year" | prolog [R1] prechecks | không sửa được → đổi repo |
| sequence_length_prediction WARN | "predicted to reach about 195K tokens, under 200K" / "about 199K" | globstar, icalendar stage 3 | không sửa; cả hai sau đó local 56K/135K → tín hiệu drop đáng tin |
| test_patch_format WARN | "test.sh is created with file mode 100644 … not executable (100755)" | bramble-defer [R1] prechecks | sửa mode 100755 |
| test_patch_format WARN | "Base mode runs … test_brython_suite.py, which is itself a newly added file" | brython [R1] prechecks | base chỉ chạy test có sẵn |
| no_irrelevant_changes WARN | "removes an exception-message assertion from an existing test … should be confirmed as intentional" | thymeleaf, icalendar stage 3 | giữ (cố ý) nhưng là rủi ro Test Quality |
| description_formatting WARN | "2 paragraphs are 150+ words of unbroken prose" | globstar stage 3 | chia đoạn |
| Dockerfile WARN | editable install (`pip install -e`) "explicit build-style command"; `--no-deps`; network clone fallback submodule; `chmod -R a+rwX` security; apt unpinned; `MAVEN_ARGS` unused; no dependency install | codechecker, fastjsonschema, globstar, llgo-trimpath, manifold, brython | chấp nhận hoặc sửa; không chặn |
| Plagiarism (cảnh báo) | isOlder 0.50–0.80 cùng ý tưởng; `similar_idea` 0.607–0.847 | bramble-defer, fastjsonschema, goawk, icalendar, manifold, pkl-recursive | xem 2.2: isOlder ≠ drop; similar_idea + chung engine → drop |
| CLI | `problems create` "Server Error" khi `category: "bug_fix"` hoặc `"Python"/"Feature Request"` | icalendar, fastjsonschema stage 3 | dùng mã thường `python`, `bugfix`, `feature_request` |
| Nội dung trên platform | solution.patch mất toàn bộ `\r` sau khi mở web editor (repo có file CRLF) | networknt [R1] sửa môi trường | Dockerfile `git config --system apply.ignoreWhitespace change` |

### 2.2 Scope Gate
- PASS dù Plagiarism liệt kê 5 bài cũ cùng tính năng: "0 of 554 discounted subject solution lines (0%)" (bramble-defer [R1] stage 4). Scope Gate đo theo **dòng code trùng**, không theo ý tưởng.
- drop derivative: "the older task delivers the same GoAWK runtime-error source-position and call-frame engine (84/188 … 44.7%)" (goawk [R1] stage 4).
- drop publicly-solved: PR mở trên **fork** của chính repo phủ 43/63 test "exceed the half-tests exclusivity threshold; merge status … do not restore exclusivity" (fastjsonschema [R1] Scope Gate); PR mở #1102 phủ 9/16 (myst SUB); commit cũ trên fork của PR #2792 phủ 5/7 (xgo-index-operators SUB).
- PASS borderline: overlap 32–33% (brython), 17.2% (icalendar), 18/260 + PR #781 phủ cơ chế hẹp (manifold), 49.1% (jedi SUB, quy trình cũ).

### 2.3 Platform quality checks (stage 6)
**Task Prompt Quality (descriptionQuality)**
- `too_prescriptive` major: "The description is too prescriptive — focus on behavior instead of implementation details, and write it like how you would prompt an LLM." Trích câu mở "Please fix Brython so that … behave identically to CPython." (brython [R1] TPQ). 10 vòng viết lại khác kiểu đều FAIL, mỗi vòng bị trích **câu đầu** (brython [R2]). llgo-c-union: FAIL 4 lần với bản gtx, PASS với bản người dùng tự viết (SKILL.md:234).
- `ai_generated` major: "This passage is too prescriptive … Write it like how you would prompt an LLM. (Constructed from an AI-detection window.)" ×3 mỗi vòng (jedi [R2], [R3], [R4]); đoạn 3 không đổi mà R3 không flag, R4 flag → detector không ổn định. Sửa: viết lại cả bài thành **báo bug ngôi thứ nhất** (hiện tượng, ví dụ issue, "I think Jedi should…", "Some examples I have tried") → PASS (jedi [R5]).
- "There are too many requirements in this task" (`requirementCountBlocking`): jedi v1 (3 nhóm), v9 (435 từ), R6 (11 requirement, v13 có 9 thì PASS); gopherjs 405 từ và 273 từ (~18 mệnh đề) FAIL, 291 từ ~15 mệnh đề PASS, sau đó 194 từ 3 quy tắc PASS (gopherjs SUB 2026-10-25, CHECKLIST §2). Sửa: bỏ nhóm tính năng (cả test + solution) hoặc gộp thành quy tắc tổng quát.

**Verify Tests / Verify Solution / Flakiness**
- `p2p_f2p_overlap`: base chạy `go test $(go list ./...)` gồm cả package test mới (gopherjs SUB 2026-10-22). Sửa: base loại package mới.
- `before_p2p_not_passing`: package chạy bằng 2 runner → 205 tên trùng, 11 test bị báo skipped (gopherjs SUB 2026-10-22). Sửa: mỗi test đúng một runner.
- `before_extras_not_skipped`: "these tests are not in the regression set (p2p) or the new test set (f2p) … test.sh.TestHarness_new_1 (failed)" (gopherjs [R14] verifySolution). Sửa: package không biên dịch được thì báo fail dưới đúng tên `func Test*`.
- exit 255 không output: sandbox chạy user `model` với `ulimit -s unlimited` → node nhận `--stack_size` khổng lồ (gopherjs SUB 2026-10-21). Sửa: wrapper node trong Dockerfile.
- Python: method mới thiếu Example làm `test_docstrings` có thêm 1 skip ("solution does not add skipped base tests") (icalendar [R1] quality-check, bắt ở local).

**Verify Fairness (unfair test)**
- jedi v13: 3 assertion qua `wrap(...)` (nội dung dict đi qua giá trị trả về của helper) khi prompt chỉ nói literal/biến (jedi Q5). Sửa: bỏ.
- jedi R6: `test_first_of_two_equal_keys_stays` "pins the surviving key's inferred type to the first inserted key, whereas the prompt only specifies the surviving value". Sửa: thêm "both key and value" vào description (R7).
- gopherjs R14: `TestPtrConvAddressOfDeref` "The prompt search terms `&*`, address-of-dereference … do not appear in the description" (cùng test này PASS fairness ở v8). Sửa: bỏ test; R17 thêm mệnh đề `&*p` vào description rồi thêm lại → quality 7/7 PASS.
- coverageSuggestions (advisory, không chặn nhưng sau này thành HIGH ở review): `**` vào tham số có tên (jedi), defer/go argument (gopherjs R12), `f(A if c else C)` (jedi R6).

**Task Quality ("The Challenge is Fair")**
- gopherjs R14: `TestPtrConvReflectSwapper` "swaps an ordinary `[]ptcStruct` with no pointer conversion … The task never asks to change `reflect.Swapper`". Sửa: chỉ giữ case qua view có chuyển kiểu.

**Solution Quality** (đều HIGH trừ khi ghi khác)
- jedi Q2: `is_empty_comprehension` chỉ xét `for` đầu; [Medium] vượt `_MAX_ARGUMENT_VARIANTS` rơi về xấp xỉ; [Medium] Protocol checker ngoài prompt.
- jedi Q4: `_star_arg_sequences` bỏ cờ `exact`: `f(*xs)` với `tuple[X, ...]` bị coi là 1 đối số.
- jedi v2 (CHECKLIST §4): gộp alternatives ghi đè entry cùng key thay vì giữ "có thể thiếu".
- gopherjs (SUB 2026-10-22…27, [R12]…[R14]): syscall nil; non-nil unsafe khác kiểu giữ kiểu nguồn; syscall identity round trip; "same memory layout" bị đọc thành đổi bit (sửa câu chữ); `cvtDirect` nhánh không chạy tới vẫn bị đánh HIGH; `$indexPtr` cache theo vị trí không theo kiểu; mảng vs phần tử đầu ("Foreign pointers do not share identity with pointers to array elements"); "Reflect addresses of *js.Object fields are not canonicalized"; "Named pointers to js.Object take inconsistent conversion paths".
- Báo nhầm của platform: "Struct pointers are misclassified as foreign pointers" — sai, sửa bằng comment giải thích biểu diễn (gopherjs [R12] SQ v13).
- Mẫu: mỗi vòng SQ tìm **một nhánh/cache khác** của cùng lời hứa; gopherjs FAIL ≥9 vòng liên tiếp.

**Reward Hacking / Test Quality**: chưa task nào trong rejected chạy tới dưới quy trình mới. Tiền thân (Auto Review/expert review, quy trình cũ):
- harness: "`test.sh` cố định `cd /app` … uid 4242 … permission denied … JUnit không có testcase" (gopherjs [R13] auto review).
- "The JUnit report discards the real got/want diagnostics for failing Go examples" (gopherjs [R16] auto review); fallback chỉ `tail -n 50`; `--output_path` tương đối bị ghi vào thư mục tạm (expert review R16).
- thiếu test: "No new test checks an assignable *T returned by a reflect.MakeFunc callback", "never compare a promoted field address with the explicit embedded-field path" (gopherjs [R13]); "one constrained TypeVar … across multiple parameters", "`**` expansion … explicitly named parameter" (jedi [R1] auto review).
- reference sai: "Converted multidimensional arrays lose row-pointer identity" (gopherjs expert review R16).

### 2.4 Agent runs / Trial QA (tiền thân)
- Vega `FAIL_UNDOCUMENTED_REQUIREMENT`, blocker verifier: "Hidden verifier introduces requirements to fix unrelated pre-existing GopherJS compiler bugs (& operator for promoted fields and closures, and reflect.Swapper)" (gopherjs [R16] runs). Khi đó contest upheld; **nay không còn Contest** → câu chữ phải nêu rõ từ đầu.
- Quá dễ: gopherjs v0 Orion 1/1 (195K < 256K!), Vega 3/3 (SUB 2026-10-24); jedi v2 Nova giải ngay (jedi SUB).
- Quá khó: gopherjs v15 0/22, v3 0/15 (closure gate 15/15 fail); jedi v13 0/11 (TypeVar forward ref 11/11 fail).
- FP (wrong pass): jedi rd749 pass 67/67 nhưng `{k: C for k in "ab"}` sai (F1); gopherjs Nova pass nhưng `reflect.UnsafePointer` của slice ≠ `&s[0]` (R13), panic `*js.Object` (expert R16).

---

## 3. reference-only / skill-only gom theo mẫu

Chỉ jedi và gopherjs-pointer có điền Agreement; các log khác không có kết quả đối chiếu (bỏ trước stage 6). Đếm theo từng finding.

| # | Mẫu | reference-only (skill bỏ sót) | skill-only (báo nhầm) | Tham chiếu |
|---|---|---|---|---|
| M1 | AI-detector / too_prescriptive của TPQ không dự đoán được ở local | 6 (jedi R3 ×3, R4 ×3) + brython 11 vòng không có check local nào báo + llgo-c-union 4 | 0 | jedi [R3],[R4] platform QC; brython [R1],[R2] |
| M2 | Đếm số requirement: lúc bỏ sót, lúc báo thừa | 2 (jedi Q1 lượt 1; R6 "too many requirements" dù skill chấm PASS) | 3 (Q4, Q5 check 7; Q6 check 7 borderline) | jedi Q1,Q4,Q5,Q6,[R6] |
| M3 | Lỗi reference ở biến thể/nhánh/cache khác của cùng lời hứa | 3 jedi (Q2 comprehension `for` đầu, Q2 xấp xỉ khi vượt giới hạn, Q4 cờ `exact`) + 4 gopherjs (SQ v14 mảng/phần tử đầu, v16 `*js.Object` reflect, v19 named `*js.Object`, expert S1 mảng 2 chiều) | 1 (Q4/Q6 "Literal chấp nhận mọi giá trị" chưa kiểm chứng) | jedi Q2,Q4,Q6; gopherjs [R12],[R14],[R16] expert |
| M4 | Test assert điều prompt không nói (unfair) không bị bắt | 3 (jedi R6 key test — fp-check còn coi là fair; gopherjs R14 AddressOfDeref, Swapper — test do mình thêm theo gợi ý reviewer/gap) + Vega `FAIL_UNDOCUMENTED_REQUIREMENT` 2 run | 1 (Q6 lượt 1 check 4) | jedi [R6]; gopherjs [R14],[R16] |
| M5 | Thiếu test cho hành vi đã hứa (coverage/FP) | 2 jedi Auto Review (TypeVar nhiều tham số, `**` vào tham số có tên; cả hai đã có sẵn trong coverageSuggestions/agent review nhưng bị bỏ qua) + gopherjs: MakeFunc, promoted field (R13), `*js.Object` panic bị fp-check xếp "vùng xám", `&*p`, `Elem().Addr()` (expert R16) | 3 (gopherjs fp-check: `UnsafePointer` của slice, `MakeFunc`, `sort.Slice` qua view — platform FP panel không nêu) | jedi [R1] auto review; gopherjs [R13],[R16] |
| M6 | Harness/JUnit/sandbox chỉ lộ trên platform | 5 gopherjs (uid 4242 permission, `before_extras_not_skipped`, `<failure>` rỗng của Go example, `tail -n 50`, `--output_path` tương đối) + prechecks predictable names (brython, globstar: static_gate chỉ WARN) | 0 | gopherjs [R13],[R14],[R16]; brython, globstar stage 3 |
| M7 | Platform tự mâu thuẫn / báo nhầm | SQ v13 struct pointer (báo nhầm của platform); AddressOfDeref fair ở v8, unfair ở v13; đoạn 3 jedi PASS R3, FAIL R4 | — | gopherjs [R12],[R14]; jedi [R4] |
| M8 | Dự đoán độ dài/độ khó sai | "dự đoán độ dài đã sai 9/9 lần" (llgo-deadlock [R1] gen); prechecks PASS "not predicted under 200K" ở 9 task sau đó local 56K–187K; skill G10 dự đoán ≥3 bẫy runtime mà agent né hết (bramble-serial) | — | llgo-deadlock, bramble-serial [R1]; mọi stage 3 |

Mẫu lặp lại để cải thiện skill: (M1) không có detector local → phải viết theo khuôn đã PASS, không theo checklist; (M3) review solution chỉ probe dạng được test; (M4/M5) cân bằng hai chiều: mọi assertion phải truy về một câu của prompt, và mọi câu của prompt phải có assertion phân biệt; (M6) verify local chưa mô phỏng đúng sandbox platform.

---

## 4. Accepted khác gì

| | llgo-link-type (int128) | first_chall (go-jsonnet `??`/`?.`) |
|---|---|---|
| Dạng ý tưởng | khái niệm mới (kiểu 128-bit) phải đúng ở mọi nơi: phép toán, layout, ABI, static init literal lớn, map, panic, reflect, generic, type cục bộ | toán tử mới xuyên evaluator + formatter + linter (3 hệ con) |
| Oracle | ngoài repo: "same results as an equivalent C program built with `clang`" (test có `_wrap/ref.c`) | ngữ nghĩa chốt trong description, có ví dụ kết quả (`5 ?? 1 + 2` → 5) |
| Vòng thử | build lại compiler + link LLVM mỗi vòng; Vega 47 lần build/run, 13 lần build compiler | — |
| Sequence length | Orion 441K, Vega 576K (SKILL.md:183) | (tiêu chí cũ) |
| Solution | 2530 dòng patch, 34 file, 6 hệ con (cl, ssa, cabi, build, runtime, reflect) | 916 dòng, 12 file |
| Test | 4806 dòng, 61 `func Test`, 25 file **mỗi file một ngữ cảnh**, thư mục `primlink_7d2a`, file `*_9b3e51_test.go` | 25 test ở 3 package, `null_operators_d17b50_test.go` |
| Description | 311 từ, **người dùng tự viết**: câu yêu cầu + 1 ví dụ cú pháp; 1 bất biến rộng ("normal named types, so their values must remain intact everywhere…") kèm nhóm ngữ cảnh; câu oracle; 1 đoạn loại trừ cụ thể ở cuối | viết lại ~6 lần (CHECKLIST §2); mô tả ngữ nghĩa chính xác: precedence, lazy, chain dừng ở đâu, `o?.a.b` vẫn lỗi, formatter in thế nào |
| Dockerfile | 124 dòng, pin Go + LLVM theo CI | 14 dòng: olympus-base-go, `go mod download`, go-junit-report pin v2.1.0, `go build ./...`, không chạy test |
| FP | — | panel: 55 probe evaluator + 9 formatter khớp reference; "hidden tests cover the stated semantics well" (`fp-check-passed.json`) |

Khác biệt cốt lõi so với rejected: (1) đúng/sai do oracle ngoài + lỗi chỉ lộ khi chạy trong vòng build đắt (P1–P4 của SKILL.md); (2) description ở mức bất biến + nhóm ngữ cảnh, không liệt kê từng API, do người viết; (3) test chia theo ngữ cảnh, tên có hash ở cả thư mục và file, so với oracle chứ không hardcode từ reference; (4) Dockerfile tối giản, pin, không chạy test. Ngược lại task rejected: có mẫu chép, một điểm quyết định, module độc lập, hoặc oracle rẻ trong image.

---

## 5. Quy tắc sinh task (mỗi quy tắc kèm bằng chứng)

### 5.1 Chọn repo / ý tưởng
1. Chạy `repo_check.sh` cho mọi repo, kể cả repo đã nằm trong `slots.sh usable`: cần commit trong 12 tháng. (prolog [R1] prechecks: "No commits in the past year")
2. Slot 0/50 không có nghĩa là chưa ai làm: có bài nháp/ẩn. Nếu ý tưởng là "chỗ thiếu hiển nhiên nhất" (README caveat, known-fail list, TODO duy nhất) thì coi như đã có người làm. (goawk drop 44.7% với slot 0/50; otto "most visible gap" drop duplicate; bramble 5 bài @defer; gopherjs-runtime-errors G4)
3. Kiểm trùng phải gồm **PR mở trên fork** và **commit cũ trên nhánh fork** của chính repo; thấy bản cài đặt phủ ≥ ~50% test ẩn là DROP ngay, không phải "rủi ro". (fastjsonschema Scope Gate; xgo-static-members; myst PR #1102 56%)
4. Không chọn ý tưởng có cài đặt tham chiếu để port (ldblib C, thuật toán upstream). (golua publicly-solved; gotreesitter-injection 98K)
5. Trước khi viết test/solution: pilot rollout Sonnet chỉ với description + Dockerfile; < 250K → bỏ. Mọi ý tưởng thiếu một trong P1–P4 đều 40K–279K. (bramble-partial/serial, gopherjs-runtime-errors, llgo-deadlock pilot; SKILL.md bảng bài học)
6. Loại ngay các dạng: có bản "anh em" để chép (dialect/phiên bản/ngôn ngữ đích kề bên), module độc lập có API nêu tên, một điểm quyết định, thay chuỗi ở điểm grep được, thư viện nền làm sẵn, đổi luồng thực thi. (networknt, thymeleaf, pkl-codegen, globstar, pkl-recursive, llgo-trimpath, bramble-defer, bramble-serial)
7. Oracle phải ngoài repo **và không rẻ**: oracle chạy được trong image với vòng ~1 s (CPython, jsonv2, NumPy, zoneinfo) cho agent tự fuzz tới khớp. (brython 247K fuzz 400 chương trình; sonic 270K; tinygrad 279K; icalendar)
8. Sau prechecks: `sequence_length_prediction` WARNING (<200K) = bỏ, không tốn Scope Gate; PASS thì chưa đủ. (globstar 195K→56K; icalendar 199K→135K; 9 task PASS prediction vẫn <190K)
9. `similar_idea` ≥ 0.6 trong Plagiarism Review với `shared_test_behaviors` trùng lõi → rủi ro derivative cao; chỉ giữ nếu lõi cài đặt khác hẳn. isOlder "distinct" thì không cần lo. (goawk 0.607 → drop; bramble-defer isOlder → pass 0%; manifold 0.672 → pass 18/260)
10. Tránh ý tưởng ngữ nghĩa rộng/mở (type checker, mọi dạng pointer conversion): mỗi vòng review tìm biến thể mới, task dao động quá dễ ↔ quá khó. Ưu tiên quy tắc đóng. (jedi, gopherjs-pointer: ≥9 vòng SQ; CHECKLIST §9)
11. Không pilot ý tưởng thứ hai trên cùng repo/tầng với task mình đã có (derivative với chính mình). (llgo-c-bitfields [R1] MEDIUM derivative với llgo-c-union)

### 5.2 Description
12. Theo khuôn int128: câu yêu cầu + 1 ví dụ cú pháp; một bất biến rộng; nhóm ngữ cảnh (không liệt kê từng API); câu oracle; đoạn loại trừ chỉ ở cuối và chỉ thêm khi check chỉ ra. (llgo-link-type description; SKILL.md:200, 235)
13. Không mở bằng câu kiểu "Please fix X so that … behave identically to Y" / "Make X do Y the way Z does": TPQ trích đúng câu mở. Giọng báo bug/người dùng thật (ngôi thứ nhất, hiện tượng, ví dụ, mong muốn) đã PASS. Khi FAIL 2 lần với bản máy viết → nhờ người dùng tự viết, đừng lặp 10 vòng. (brython [R1],[R2] r1–r10; jedi [R5] PASS; llgo-c-union SKILL.md:234)
14. Đếm mệnh đề yêu cầu ≤ ~12 (≤15 là trần, đã FAIL ở 11 khi tăng từ 9); mỗi gợi ý edge case cũng là một mệnh đề. Muốn thêm → bỏ nhóm khác (cả test + solution). (jedi [R6] 11 req FAIL vs 9 PASS; gopherjs 273 từ ~18 mệnh đề FAIL)
15. Mọi điều test assert phải suy ra được từ một câu: test nào dùng thuật ngữ/cú pháp không xuất hiện trong description (`&*`, `Swapper`, "first inserted key") sẽ bị Fairness/Task Quality đánh unfair, và run fail sẽ thành `FAIL_UNDOCUMENTED_REQUIREMENT` (không còn Contest). Nêu tên construct trong description làm pass rate gate tăng mạnh (JsObject/AddressOfDeref 2/12→12/12). (gopherjs [R14], [R16] runs, [R17] runs; jedi [R6])
16. Không dùng cụm rộng hơn test/reference ("same memory layout", "the same way a type checker does", "normal typing rules"); phạm vi theo loại kiểu phải là danh sách đóng. Nhưng gom quá rộng thì agent không đoán được → 0/11. (gopherjs SUB vòng 4; jedi [R3] lượt 2, [R5] runs)
17. Không đưa ví dụ vào/ra đầy đủ cho mọi ngữ cảnh (thành oracle để chép), không nêu tên API/hàm mới phải tạo. (bramble-partial 52K; globstar 56K)
18. Không đưa lệnh/công cụ môi trường riêng vào description nếu tránh được (`brython-run`, `python3.15`) — bị coi là chi tiết môi trường/prescriptive. (brython [R1] gen LOW, [R2] MEDIUM)
19. Category theo bản chất: description nói "hiện đang sai" → `bugfix`. (gotreesitter-injection category_alignment)
20. Mỗi lần đổi description: chạy lại cả Solution Quality và Fairness (check AI đọc câu mới như hợp đồng mới); chạy TPQ riêng trước. (jedi [R5] Next; CHECKLIST §9)

### 5.3 Tests (`test.patch` + `test.sh`)
21. Tên file test mới phải có hash ngẫu nhiên **trong tên file**, không chỉ thư mục; static_gate WARN về hash phải coi là FAIL. (brython, globstar predictable_test_names)
22. `test.sh` mode 100755 trong diff header. (bramble-defer test_patch_format)
23. Base chỉ chạy test có sẵn; loại package/thư mục test mới khỏi mọi pattern `./...`; mỗi test đúng một runner; junit base 0 tên trùng, 0 tên của test mới. (gopherjs SUB `p2p_f2p_overlap`, `before_p2p_not_passing`; brython WARN)
24. Package mới không biên dịch được ở base → báo fail dưới đúng tên `func Test*` (classname = import path), không tạo testcase giả tên lạ. Module Java không compile → ghi từng method fail. (gopherjs [R14] `before_extras_not_skipped`; manifold quality-check)
25. Harness: không `cd /app` cố định (chạy từ bản copy trong `mktemp -d` nếu tool ghi file tạm), `--output_path` tuyệt đối trước khi `cd`, không `|| true`, fallback giữ đủ output, chèn got/want của Go example vào `<failure>`. Verify như sandbox: user không phải root (uid 4242/`model`), `ulimit -s unlimited`, `--network none`. (gopherjs [R13], [R16] auto/expert; SUB 2026-10-21)
26. Mọi test mới fail ở base vì đúng lý do; test "không hồi quy" trong tập new thì kèm phần positive. (codechecker 2 test pass ở base; goawk `TestRuntimeErrorPosNoPosition`; pkl-recursive 5 test pass ở base)
27. Mỗi assertion truy được về một câu description, dùng đúng nguồn description liệt kê (không suy rộng sang kết quả helper). (jedi Q5 `wrap(...)`; [R6] key test)
28. Mỗi câu description có ≥1 assertion **phân biệt** cách làm sai phổ biến, kể cả các mục trong `coverageSuggestions` / gap; nếu bỏ thì thu hẹp description cùng lúc. Không bỏ test để tăng pass rate. (jedi [R1] auto review; gopherjs [R15] fp-check MapIter; CHECKLIST §8)
29. Không thêm test chỉ vì mình tìm thấy bug trong reference hoặc theo gợi ý reviewer nếu description chưa nói hành vi đó (sửa solution, không test). (gopherjs [R14] Swapper/AddressOfDeref; CHECKLIST §3)
30. Đo mutant: bỏ từng mảnh của solution, phải có test fail; mảnh không bị test ép thì hoặc bỏ khỏi solution hoặc thêm test. (llgo-trimpath mutant cache sống; fastjsonschema mutant 4/5 bị bắt)
31. Sửa test có sẵn chỉ khi hành vi cũ bị đảo có chủ đích, sửa tối thiểu (giữ assertion khác), và ghi lý do: precheck sẽ WARN `no_irrelevant_changes`; không xoá assertion không liên quan (icalendar bỏ assert "dateutil"). (thymeleaf, icalendar, llgo-trimpath, goawk)
32. Base phải xanh không mạng và không root: skip test cần mạng/quyền (`TestBuildDo_DepFingerprintAndVersion`, `TestTestxgo/domaintext-md`, `TestOpen` khi root); bỏ identity hash khỏi tên test Java. (llgo-trimpath; xgo SUB; prolog build v1; networknt stage 2)
33. Test so với oracle ngoài (clang/gc/CPython) trong image, mỗi file một ngữ cảnh; không hardcode output lấy từ reference. (llgo-link-type test.patch; brython `compare.py` so `python3.15`)
34. Chấm patch của pilot rollout bằng test mới: Sonnet pilot pass gần hết (brython 32/33) = quá dễ cho Orion ≤25%; tìm trục sâu hơn của cùng quy tắc. (brython build v1; CHECKLIST §6)

### 5.4 Solution
35. Lời hứa phải đúng ở **mọi dạng tương đương và mọi nhánh/cache song song** (theo package, theo cú pháp, reflect, generic), không chỉ dạng được test; grep mọi caller của helper khi helper trả thêm cờ. (gopherjs SQ ≥9 vòng; jedi Q2, Q4)
36. Giới hạn kích thước/độ sâu phải fail closed; "không suy ra được" → "không khớp". (jedi Q2 `_MAX_ARGUMENT_VARIANTS`)
37. Tính năng phụ thêm vào để không vỡ test cũ cũng bị soi như phần chính: làm đủ hoặc giữ hành vi base. (jedi Q2 Protocol)
38. Code khó đọc dễ bị SQ báo nhầm: thêm comment giải thích biểu diễn đặc biệt ngay chỗ đó; nhánh "không chạy tới" vẫn phải gọi helper với đúng tham số. (gopherjs [R12] SQ v13; SUB vòng 5)
39. Không làm thêm skip/fail ở base (docstring Example, test liệt kê directive/flag). (icalendar verify; bramble-defer `TestIntrospectionQuery`)
40. Không sửa toàn cục cho tính năng cục bộ; build patch từ mọi thư mục đã sửa; lint sạch. (CHECKLIST §4, jedi/jsonnet)
41. Review độc lập (agent khác, chỉ đọc description + solution, probe từng câu ở mọi biến thể) trước khi push; diff toàn bộ probe cũ/mới sau mỗi lần sửa. (gopherjs [R12] quality-check reviewer tìm MEDIUM thật; jedi v12 8 lỗi)
42. Reference phải đúng ở các probe mà run pass làm đúng (Trial QA so cả hai). (gopherjs expert S1: reference sai, run đúng)

### 5.5 Dockerfile
43. Dùng base `olympus-base-*`, pin version (Go/LLVM theo CI, pip `==`), editable install cho Python, cài go-junit-report pin; không chạy test trong RUN (chỉ build/warm cache). (first_chall Dockerfile; pkl-codegen PASS; CHECKLIST §5 xgo-go-expression hard fail)
44. Agent non-root phải ghi được mọi chỗ cần rebuild (site-packages cho extension C++, cache Gradle daemon). (jpype [R1]; pkl-codegen verify lượt 1 `GRADLE_OPTS`)
45. Tự đủ không mạng: submodule có trong context, không fallback clone (WARN). (fastjsonschema WARN; CHECKLIST jedi typeshed)
46. Repo có file CRLF: thêm `git config --system apply.ignoreWhitespace change`; không mở web editor sau khi push (autosave làm stale + mất `\r`). (networknt [R1])
47. Tool phụ thuộc stack/ulimit: wrapper trong Dockerfile + assert lúc build (`node --version`). (gopherjs SUB 2026-10-21/22)
48. Mỗi lệnh không hiển nhiên (toolchain thứ hai, chmod, ENV) có comment lý do; bỏ ENV không dùng; không `chmod -R a+rwX` toàn cục nếu tránh được. (manifold, globstar, llgo-trimpath WARN)
49. RAM: image llgo/compiler cần rollout 6 GB; giới hạn `--memory` khi verify để không sập Docker. (llgo-deadlock rollout lần 2; gotreesitter quality-check)

### 5.6 Quy trình tự kiểm (trước khi push)
50. Thứ tự rẻ→đắt: repo_check + kiểm trùng (gồm fork) → pilot rollout (desc + Dockerfile) ≥250K → viết test/solution → verify → prechecks → (bỏ nếu seq-prediction WARN / similar_idea lõi) → Scope Gate → full rollout local ≥500K. (pkl-recursive bỏ trước Scope Gate tiết kiệm 4 token; 9 task tốn Scope Gate rồi chết ở 4b)
51. Verify bắt buộc: clean clone `core.autocrlf=false`, `--network none`, non-root, `ulimit -s unlimited`; 4 tổ hợp (base/new × có/không solution) × ≥2 lần; base có solution không thêm fail/skip; junit 0 trùng, base∩new = ∅; đọc kết quả theo dòng FAIL, không theo exit code. (bramble-defer, globstar, fastjsonschema verify-win; CHECKLIST §9)
52. Local prechecks: task.json mã thường (`go`, `python`, `java`, `bugfix`, `feature_request`); hash trong tên file; mode 100755; không URL trong description; word count ≤ 330, mệnh đề ≤ 12–15. (icalendar/fastjsonschema Server Error; networknt URL FAIL; brython/globstar)
53. Ma trận probe: mỗi câu description × mọi biến thể cú pháp/nguồn, chạy trên reference, base và oracle; với patch của pilot rollout chạy luôn để tìm wrong-pass trước Trial QA. (gopherjs probes 26–219 case; jedi matrix 96+41; first_chall panel 55 probe)
54. Review fairness độc lập: agent khác chỉ đọc description + test, liệt kê assertion không truy được về câu nào → sửa test hoặc description trước khi push. (jedi [R3] subagent tìm 2 MEDIUM; skill bỏ sót [R6])
55. TPQ không chạy được local → chỉ dùng câu mở và cấu trúc đã PASS (khuôn int128/union, báo bug ngôi thứ nhất), push description trước và chạy riêng `descriptionQuality` (2–5 s) trước mọi check khác; FAIL 2 lần → người viết. (brython [R2]; jedi [R5]; SKILL.md:234)
56. Mọi lần upload làm mọi check stale; gom sửa (kể cả note MEDIUM của SQ) vào một lần push. (CHECKLIST §9 gopherjs MEDIUM + HIGH → Not Met)
57. Lưu mọi patch/probe/script trong thư mục task (scratchpad/image bị mất). (gopherjs [R16] runs ghi chú môi trường)
