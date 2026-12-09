# Task: CodeChecker — fix-it là thành phần riêng của report (plist, clang-tidy YAML, parse, fixit --apply)

- Repo: https://github.com/Ericsson/codechecker (Apache-2.0 WITH LLVM-exception; không phải fork)
- Commit: `f3765d4531613919c5338434a39f401f90b16e49` (Merge PR #5188)
- Issue URL: (để trống, issue tự viết trong `ISSUE.md`, không đăng lên GitHub)
- Slot: 4/50 all, 0/12 mine, checked 2026-12-10
- Title: Keep analyzer fix-its in CodeChecker reports and apply them without clang-apply-replacements
- Ngôn ngữ: Python. Category: Feature Request (`feature_request` trong `task.json`)
- Mode: A, Round 1. Ý tưởng do orchestrator chọn (scout đã kiểm trùng).
- Description: viết tiếng Việt (`description_vi.md`), dịch bằng `make_description.py` (gtx thô ở `desc-vi/description.gtx-raw.md`, 355 từ theo script), rồi sửa tay bản tiếng Anh: sửa nghĩa sai của gtx ("The following position"/"next column" → "The second location"/"end column"; "Read the plist and then record it" → "Reading and rewriting a plist"; "the form Clang says" → "the form Clang writes"; "Fix-it appearing" → "A fix-it that appears") và rút gọn câu cho đủ ngưỡng (gộp câu clang-tidy vào câu mở đầu, bỏ câu "Each fix-it consists of..." vì phần JSON đã nêu). 326 từ (`wc -w`), 4 đoạn, không URL/list/code block.

## Description (tiếng Anh)

Xem `description.md`.

## Kiểm tra trùng (scout, 2026-12-10)

| # | Kiểm tra | Từ khóa / đường dẫn | Kết quả | Bằng chứng |
|---|---|---|---|---|
| 1 | code đã có | `plist.py`, `clang_tidy_yaml/parser.py`, `cli/fixit.py` ở f3765d4 | chưa có: plist reader bỏ `fixits`; tidy YAML replacement thành note `"<text> (fixit)"`; `fixit` chỉ đọc `DIR/fixit/*.yaml` và cần clang-apply-replacements | `clang_tidy_yaml/parser.py:76-89`; `cli/fixit.py:363-375` (TODO "clang-tidy is the only tool...") |
| 2 | PR theo từ khóa | `gh pr list --state all --search fixit` / `fixits` | chỉ có #4062, #4052 (merged) và #1061 (closed), không PR nào làm fix-it trong plist/Report | output gh của scout |
| 3 | code search | `gh search code "remove_range insert_string"` | không có kết quả trong hệ CodeChecker | output gh của scout |
| 4 | fork | quét 24 fork mới cập nhật | không branch nào về fix-it trong report | scout |
| 5 | issue | #4064 (maintainer: FixIt nên là loại riêng, không phải note), #799, #4063 | ủng hộ, không bác | issue GitHub |
| 6 | project này | `grep -ril codechecker */TASK.md` | không có task khác trên repo | — |

## Các tầng phải sửa (reference)

- `tools/report-converter/codechecker_report_converter/report/__init__.py`: class `FixIt` (file, range end-exclusive, replacement, `to_json`, `__eq__`/`__hash__`); `BugPathEvent.fixits`; `Report.fixits`, `Report.all_fixits`; `files`/`trim_path_prefixes` gồm file của fix-it; `to_json()["fixits"]`.
- `.../report/parser/plist.py`: đọc `fixits` ở diagnostic và event (end col + 1); ghi lại theo dạng Clang (end col − 1).
- `.../analyzers/clang_tidy_yaml/parser.py`: Replacements → `FixIt` (Offset/Length), bỏ note "(fixit)".
- `.../report/output/plaintext.py`: dòng `Fix-it: ...` sau dòng mã nguồn của report.
- `.../report/output/json.py`: không sửa (đi qua `Report.to_json`).
- `analyzer/codechecker_analyzer/analyzers/clangsa/result_handler.py`: không sửa; việc giữ fix-it khi ghi lại plist sau phân tích đến từ reader/writer plist (test gọi `ClangSAResultHandler.postprocess_result`).
- `analyzer/codechecker_analyzer/cli/fixit.py`: `apply_plist_fixits` (Python thuần: gom fix-it từ mọi plist, bỏ trùng, kiểm mtime, phát hiện xung đột, áp từ cuối file lên); `make_regex` lên mức module; không còn thoát sớm khi thiếu clang-apply-replacements.
- Solution: 5 file, +307/−33.

## Hành vi test phủ

File mới `analyzer/tests/unit/test_report_fixits_7c1e5a.py` (18 test) + 2 test có sẵn được cập nhật expected (`test_clang_tidy_yaml_parser.py::test_tidy3`, `::test_tidy7`, sửa `tidy3_cpp.plist`, `tidy7.plist`: note "(fixit)" → `fixits`).

- parse plaintext: dòng `Fix-it:` cho fix-it diagnostic rồi event, sau dòng tiêu đề, cột cuối exclusive, chèn có đầu = cuối
- parse plaintext: replacement có `"`, `\n`, `\t` in thành chuỗi JSON
- parse plaintext: report không có fix-it thì không có dòng `Fix-it:`
- parse plaintext: fix-it ở file khác (header) in đường dẫn file đó
- parse `-e json`: `fixits` (file.path, range 4 khóa, replacement) đúng thứ tự; report không fix-it có `fixits: []`
- ghi lại plist sau phân tích (ClangSAResultHandler, có và không đổi hash): fix-it diagnostic (2 file) và event giữ nguyên dạng Clang
- ghi lại plist: xóa nhiều dòng giữ nguyên; report không fix-it không có khóa `fixits`
- report-converter clang-tidy-yaml: replacement thành `fixits` dạng Clang (thay thế và chèn), không còn note "(fixit)"
- parse trên kết quả clang-tidy YAML: in dòng `Fix-it:` đúng vùng
- fixit --apply: nhiều fix-it trên cùng dòng/khác dòng theo vị trí gốc, gồm fix-it ở event
- fixit --apply: xóa nhiều dòng
- fixit --apply: fix-it trùng (cùng plist, nhiều plist, nhiều thư mục) chỉ áp một lần
- fixit --apply: hai thay thế chồng nhau và hai chèn cùng vị trí đều bị bỏ, fix-it khác vẫn áp
- fixit --apply: chèn nằm trong vùng xóa là xung đột
- fixit --apply: file sửa sau plist giữ nguyên, file khác trong cùng plist vẫn được áp
- fixit --apply: fix-it từ clang-tidy YAML (qua report-converter) được áp

## Mệnh đề yêu cầu (14)

1. Fix-it của report = của diagnostic rồi của event theo thứ tự path; 2. trong plist dạng `remove_range` + `insert_string` như Clang; 3. vị trí sau là ký tự cuối bị xóa, cột cuối = cột đầu − 1 là chèn; 4. đọc/ghi lại plist (cả sau phân tích) giữ fix-it đúng chỗ; 5. replacement clang-tidy YAML thành fix-it của diagnostic (Offset/Length); 6. ngoài plist, cuối vùng là vị trí ngay sau phần bị xóa; 7. parse in dòng `Fix-it: <path>:<sl>:<sc>-<el>:<ec> <replacement>` dưới mỗi report, path như tiêu đề, replacement là chuỗi JSON; 8. `-e json`: `fixits` với `file`, `range` (4 khóa), `replacement`; 9. `fixit DIR --apply` áp fix-it plist, không cần clang-apply-replacements; 10. vị trí theo nội dung lúc phân tích; 11. trùng thì áp một lần; 12. cùng điểm đầu hoặc bắt đầu trong vùng kia → cả hai bị bỏ; 13. fix-it khác vẫn áp; 14. file sửa sau plist giữ nguyên.

## Ngoài phạm vi (cố ý)

- Web server / store; parse stdout của clang-tidy; chế độ `--interactive` và liệt kê (không `--apply`) cho fix-it plist; Replacements nằm trong Notes của clang-tidy.
- Bộ lọc `--checker-name`/`--file` được reference áp cho fix-it plist (vì là option có sẵn) nhưng description không nói và test không kiểm.

## Rủi ro

- Repo có nhiều PR mở do LLM viết; scout không thấy PR nào về fix-it trong plist/Report, nhưng cần kiểm lại trước khi push.
- Test gọi CLI `CodeChecker parse`/`fixit` và `report-converter` qua PATH của package dựng trong Dockerfile (`build/CodeChecker`, thư viện Python symlink về mã nguồn); test vùng phân tích gọi `ClangSAResultHandler` (lớp có sẵn, không phải tên mới).
- Test có sẵn `test_tidy3`/`test_tidy7` (YAML) đổi expected nên chuyển sang mode `new` và bị deselect ở `base`; static gate có thể WARN vì sửa fixture có sẵn.
- `base` loại các test analyzer cần binary clang/clang-tidy (`test_checker_handling.py`, `AnalyzerCommandClangSATest`, `test_cc_analyzer_internal_env`, 7 test option/log parser `*_clang`) — chúng fail ở image sạch vì không có clang, không liên quan thay đổi. Một số test option parser chỉ pass khi chạy sau `test_checker_handling` (phụ thuộc thứ tự), nên deselect.
- Quy tắc xung đột (cùng điểm đầu hoặc bắt đầu strictly trong vùng kia) là lựa chọn thiết kế; description nêu rõ, test kiểm cả chèn trong vùng xóa.
- Độ khó/sequence length chưa đo (chưa rollout). Solution ~270 dòng code; phạm vi 6 tầng (model, plist, tidy YAML, plaintext, JSON, fixit CLI).

## Platform
- Challenge ID: kh70cwpcz7xe647vvh870dp56h8krsss
- URL: https://shipd.ai/quests/olympus/challenges/kh70cwpcz7xe647vvh870dp56h8krsss
- Version (create 2026-12-10): kd78yxpr8eyqdbsgm30e9gspp98ks5yc
