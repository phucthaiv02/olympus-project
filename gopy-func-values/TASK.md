# Task: Support Go func values as Python callables in gopy bindings (go-python/gopy)

- Repo: https://github.com/go-python/gopy (BSD-3-Clause, Go, 2342 stars, commit cuối 2026-12-01, `repo_check.sh` OK 2026-12-11)
- Commit: e466e0df15e000958f9b3876c20ea9b089f115bf (release 0.6.1, 2026-12-01)
- Issue URL: (không có; `ISSUE.md` viết local)
- Slot lúc chọn: all_used 2/50, mine 0/12, kiểm 2026-12-10 (slot-check, ghi vào REPO-SLOTS.csv)
- Title: Support Go func values as Python callables in gopy bindings
- Language: go — Category: feature_request
- Challenge ID: kh7bhj8ssft2hqmb9p0mkc8yfx8kshny — https://shipd.ai/quests/olympus/challenges/kh7bhj8ssft2hqmb9p0mkc8yfx8kshny (ghi đè bản nháp goawk cũ đã archive, theo yêu cầu người dùng)
- Trạng thái: solution v7 + test.patch v8 (platform v0) — Verify Solution PASS, Solution Quality PASS (SQ4, 2026-12-11, 0 blocking / 2 non-blocking). Còn: Reward Hacking, Test Quality, Verify Flakiness/Verify Tests trên version này; F1/F2 của review lượt 2 chưa sửa.

## Description
v3 (2026-12-11): người dùng tự viết 2 đoạn đầu; chỉ thay dấu `—` (U+2014, 2 chỗ) bằng dấu phẩy; đoạn 3 (oracle 5 backend) giữ từ v2. 278 từ, chỉ ASCII. v2 lưu ở `description.v2.md`.

v2 (2026-12-11, R2 Mode B): viết lại theo mẫu 2 description llgo đã pass TPQ (llgo-c-union, llgo `//llgo:link` int128): câu mở "Allow …" + ví dụ, ngữ cảnh gói ở mức nhóm ("must pass everywhere that a value of the same type passes … in both directions"), câu oracle dồn phần còn lại. 236 từ. Sửa tay sau gtx: bỏ zero-width space; "Allows" → "Allow"; "is calling func Go" → "calls the Go func"; "func is a normal Go value" → "a func is …"; "The Closure" → "A closure"; "Func nil" → "A nil func"; "the case of a non-nil `error` as an exception and a pointer … as a gopy wrapper object" → "a non-nil `error` becoming an exception and a pointer … becoming a gopy wrapper object". Bản v1 bên dưới, lưu ở `description.v1.md`.

v1:
`description_vi.md` → gtx (`desc-vi/description.gtx-raw.md`) → sửa tay `description.md` (284 từ). Sửa tay: "Allows … to be passed" → "Allow …"; "the number of calls" → "its calls"; "Everywhere … must result in the same callable object" → "must give such a callable object" (gtx đổi nghĩa thành "cùng một đối tượng"); câu chuyển đổi gtx đảo ngữ pháp ("`error` is different from nil, an exception is raised") → "a non-nil `error` raises an exception"; "Func nil" → "A nil func"; "So Go keeps it and calling it later" → "So Go can keep it and call it later"; "The Closure" → "A closure"; "the unnamed func and the named func type" → "an unnamed func type and a named func type"; "parameters that Go passes" → "arguments"; bỏ zero-width space.

Quyết định phạm vi: cả 5 backend (P1 mạnh nhất; nếu quá khó thì Mode B bỏ nanobind). Không đưa exception trong callback Python (#423 đang có kế hoạch). Kiểu func có tên + method nằm trong phạm vi.

## Cổng — chi tiết và bằng chứng ở `ideation-report.md` (subagent, 2026-12-11)
| # | Kết quả | Ghi chú |
|---|---|---|
| G1 | PASS | không có đường Go→Python cho func; callback Python→Go là chiều ngược, cơ chế khác |
| G2 | PASS | gomobile cũng không hỗ trợ func type |
| G3 | PASS | 181 PR + 242 issue (mọi trạng thái) dump local: chỉ #33 (2015, gopy cũ); #184, #233 OPEN không PR; fork mới push: không |
| G4 | RISK thấp | 2/50 |
| G6 | PASS | symbols/types, gen_func/struct/varconst/slice/map/type/gen, callback.go + cffi_callback.go + pybind11_callback.go, 4 file *_build.py |
| G7 | PASS | 1 nhóm, ~12 mệnh đề |
| G9 | PASS | không thư viện làm sẵn |
| G10 | PASS (dự đoán) | không unwrap khi truyền ngược (mỗi backend sai một kiểu), assertion named/unnamed panic, nil crash, GIL deadlock pybindgen/capi, callback nhận func bị bỏ lặng lẽ, lệch refcount handle |
| G13 | PASS | ~12 ngữ cảnh × 3 cài đặt callback × 5 backend, không hook chung |
| G14 | PASS | build gopy + go build c-shared + build extension (C/C++) mỗi example mỗi backend: 1–2 phút |
| G15 | PASS | oracle: chương trình Go tương đương + nhất quán giữa backend |

## Rủi ro
- Rất rộng (12 ngữ cảnh × 5 backend): có thể quá khó (Orion/Vega 0 pass). Thu hẹp bằng Mode B nếu cần.
- Test phải tự set `GOPY_BACKEND` cho từng backend (main_test.go lấy từ env).
