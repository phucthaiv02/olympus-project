# Task: Support lambda expressions and nested functions inside Warp kernels and user functions (NVIDIA/warp)

- Repo: https://github.com/NVIDIA/warp (Apache-2.0, Python + C++/CUDA, ~7,5K sao)
- Commit: b35503f5c0c131d51de085861f065f587578b422 (main, 2026-12-16, version 1.21.0.dev0)
- Clone: `warp-kernel-closures/warp` (`git clone -c core.autocrlf=false`, đầy đủ lịch sử; LFS chỉ là ảnh/asset, không cần cho build/test)
- Issue URL: (không có; `ISSUE.md` viết local, không đăng GitHub)
- Slot lúc chọn: all_used 1/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`); `slots.sh need NVIDIA/warp` không in gì ngày 2026-12-18. `repo_check.sh`: OK, last_commit 2026-12-16.
- Title: Support lambda expressions and nested functions inside Warp kernels and user functions
- Language: python — Category: feature_request
- Trạng thái: v1 pilot (description + Dockerfile + task.json). Chưa viết test/solution. Bước tiếp: rollout thử.

## Description
`description_vi.md` (nguồn), `description.md` (tiếng Anh, 282 từ, 13 câu; `make_description.py --no-translate` không flag). **Dịch tay, không qua gtx**: endpoint gtx trả HTTP 429 Too Many Requests liên tục từ 02:31 tới 02:48 (6 lần thử). Bản tiếng Anh dịch sát từng câu của bản tiếng Việt, câu ngắn, giọng người dùng. Khi gtx dùng lại được thì chạy lại `make_description.py` và so; nếu TPQ flag `ai_generated` thì nguyên nhân đầu tiên cần nghi là bản dịch tay này. Khuôn int128: câu yêu cầu + ví dụ cú pháp; một bất biến rộng ("closure giống Python", đọc giá trị lúc gọi, phạm vi riêng, kiểu theo đối số) + danh sách ngữ cảnh ở mức nhóm (gọi trực tiếp, truyền cho `@wp.func` có tham số hàm, `wp.tile_map`, gradient về đối số và biến bị bắt, hai kernel khác thân/giá trị bắt từ Python); oracle ngoài (Python thuần + numpy, sai phân hữu hạn). Không có đoạn loại trừ ở v1.

Mệnh đề yêu cầu (~10):
1. `lambda` viết trong thân `@wp.kernel`/`@wp.func` biên dịch và gọi được.
2. `def` lồng (có `if`, `return` sớm) biên dịch và gọi được.
3. Hàm lồng đọc tham số và biến cục bộ của hàm bao quanh.
4. Đọc giá trị lúc gọi (late binding), kể cả biến gán lại trong vòng lặp.
5. Tham số, biến cục bộ, `return` của hàm lồng chỉ thuộc hàm lồng.
6. Tham số không cần annotation; kiểu theo đối số; cùng một hàm lồng gọi với số/vector/ma trận/struct, trả về các kiểu đó.
7. Truyền hàm lồng làm đối số cho `@wp.func` có tham số kiểu hàm.
8. Truyền hàm lồng cho `wp.tile_map`.
9. `wp.Tape`: gradient qua lời gọi hàm lồng về đối số và biến bị bắt.
10. Hai kernel chỉ khác thân hàm lồng hoặc giá trị bắt từ phạm vi Python cho kết quả riêng (không dùng chung mã/cache).
11. Oracle: giống Python thuần + numpy; gradient khớp sai phân hữu hạn.

## Hiện trạng (đã chạy trong image probe, 2026-12-18)
- `lambda` trong kernel: `WarpCodegenError: Error while parsing function "lk"` (bảng `node_visitors` ở `warp/_src/codegen.py:7066-7091` không có `ast.Lambda`).
- `def` lồng trong kernel: `WarpCodegenKeyError ... Referencing undefined symbol: v` (`emit_FunctionDef` `codegen.py:4006` eval thân hàm lồng tại chỗ định nghĩa).
- Tham số `wp.Function` (`apply(sq, x)`) và `wp.tile_map(wp.sin, t)` chạy đúng trên CPU.

## Tầng dự kiến phải sửa (chưa có solution; từ đọc code)
| Tầng | File | Vai trò |
|---|---|---|
| Parse/emit | `warp/_src/codegen.py` (`node_visitors`, `emit_FunctionDef`, `emit_Call`, `emit_Assign`, `emit_Return`) | nhận `ast.Lambda` và `def` lồng thành giá trị hàm cục bộ; phạm vi tên riêng; `return` của hàm lồng |
| Vòng lặp | `codegen.py` `emit_For`/`emit_While`, `materialize_redefinitions`, đường unroll | biến bị bắt gán lại trong vòng lặp → late binding đúng |
| Adjoint | `codegen.py` `add_call`, `codegen_func` reverse args | gradient về biến bị bắt và đối số |
| Đặc hoá hàm | `codegen.py` (tham số `wp.Function`, ~1374, 3392-3420), `warp/_src/context.py` (build_function, overload) | truyền closure (danh tính tĩnh + môi trường lúc chạy) cho `@wp.func`, kể cả lồng 2 cấp |
| Tile | `warp/_src/builtins.py` `tile_map` (~9065-9260), `warp/native/tile.h` (~3857-3944, functor `op`/`adj_op`) | closure làm op của `tile_map`; adjoint biến bị bắt cộng dồn qua phần tử |
| Hash/cache | `codegen.py` `get_references`, `_TreeSyntax` (~2012-2058, 7590-7640), `context.py` module hash | thân lambda/giá trị closure Python vào hash; factory kernel không dùng chung mã |

Có thể bị chép theo: `warp/_src/utils.py:1323-1364` `create_warp_function` (lambda host → `wp.Function` cho `wp.map`, ghép source text) — chỉ là mẫu cho phần "thân lambda → Function", không có môi trường bắt được, late binding, adjoint biến bị bắt hay functor tile. Không cần sửa `.cpp`/`.cu` của runtime (không rebuild `warp.so`).

## Hành vi test cần phủ (dự kiến, mỗi dòng một ngữ cảnh)
- lambda bắt biến cục bộ, gọi nhiều lần, so với Python thuần
- late binding: biến bị bắt gán lại sau định nghĩa, trong `for` động, trong `while`, trong vòng unroll (`range` hằng)
- def lồng có `if`/`return` sớm; tham số/biến cục bộ trùng tên biến kernel không bị đè
- generic: cùng lambda gọi với float, `vec3`, `mat33`, struct; trả về vec/mat/struct
- lambda/def lồng trong `@wp.func` (không chỉ kernel), bắt tham số của func
- truyền closure cho `@wp.func` có tham số `wp.Function`, kể cả lồng 2 cấp
- `wp.tile_map(closure, t)` forward và gradient
- gradient (`wp.Tape`) về đối số và biến bị bắt, so với sai phân hữu hạn (kernel thường, qua `@wp.func`, qua `tile_map`, trong vòng lặp)
- hai kernel từ factory chỉ khác thân lambda / giá trị closure Python → kết quả riêng
- regression: test module có sẵn liên quan (`test_func_parameter_targets`, `test_map`, `test_codegen`)

## Kiểm trùng
Chi tiết ở `ideation-report.md` (bảng 8 bước). Tóm tắt: không có code, PR, issue, Discussion, fork hay task nào trong project làm lambda / def lồng trong thân kernel. PR gần: #2577 (open, default args cho `wp.map`), #1476 (merged, bind `wp.func` vào biến cục bộ, GH-1423) — khác cơ chế. `limitations.rst` liệt kê "Lambda functions" là limitation (không phải non-goal hay quyết định bác).

## Cổng (G1–G15)
| # | Kết quả | Bằng chứng |
|---|---|---|
| G1 mẫu sẵn | RISK trung bình | `create_warp_function` (`utils.py:1323`) là mẫu cho "lambda → Function", nhưng không có môi trường closure/adjoint/tile |
| G2 port tham chiếu | PASS | không có cài đặt tham chiếu; CPython closure là ngữ nghĩa, không phải code để port |
| G3 PR/fork | PASS | `dup_search.sh`, `gh search prs/issues`, `pr_code_check.sh` (200 PR), `gh search code "emit_Lambda"`: không |
| G4 all_used | RISK thấp | 1/50 (bài ẩn chưa biết nội dung) |
| G5 chỗ thiếu hiển nhiên | RISK | "Lambda functions" nằm trong limitations.rst: bài ẩn có thể đã nhắm |
| G6 phạm vi kiến trúc | PASS | 6 tầng ở bảng trên (codegen emit, vòng lặp, adjoint, đặc hoá/context, builtins+tile.h, hash) |
| G7 phạm vi hành vi | PASS | 1 nhóm (closure trong kernel), ~11 mệnh đề, ~300 từ |
| G8 repo nổi tiếng | RISK thấp | 7,5K sao nhưng slot 1/50 |
| G9 thư viện nền | PASS | không có |
| G10 lần thử đầu sai | PASS (dự đoán) | inline tại chỗ gọi: đè symbol, `return` sớm thoát kernel; hàm tổng hợp: early binding, mất closure constants; truyền cho `@wp.func`: môi trường không có adjoint → gradient 0; `tile_map`: adjoint biến bắt không cộng dồn; hash theo text → factory dùng chung mã. Mỗi cái chỉ lộ khi chạy và so với Python/finite difference |
| G11 một chiều? | PASS | closure tương tác với vòng lặp, adjoint, đặc hoá, cache |
| G12 prechecks | chưa chạy | (không chạy platform ở pilot) |
| G13 phủ khắp | PASS | ≥ 10 ngữ cảnh ở đường code riêng, không hook chung |
| G14 vòng đắt | **RISK cao** | đo trong image: import+init 1 s; compile module CPU đầu tiên 3,6 s, các module sau 0,1–0,6 s; `unittest warp.tests.test_func_parameter_targets` (25 test, 18 module) 6 s lạnh / 3 s ấm. Không có bước build lại compiler (lời giải chỉ sửa Python + header) |
| G15 oracle ngoài | PASS (có lưu ý) | CPython + numpy chạy cùng hàm; sai phân hữu hạn cho gradient. Oracle nằm trong image (như brython): agent có thể tự fuzz |

## Môi trường (Dockerfile)
- Image: `olympus-task-warp-kernel-closures:abe2a654dd34` (sha256:112ef4bfcea5…, `image.json`); kiểm offline (`--network none`, user 1000) ngày 2026-12-18: `git status` sạch, kernel CPU compile/chạy được.
- Lưu ý cho agent/test: hash module không gồm nội dung header `warp/native/*.h` (grep `context.py` không thấy), nên sửa header thì phải xoá cache kernel (`~/.cache/warp`) hoặc tắt cache mới thấy tác dụng (chưa kiểm bằng chạy).
- Base `olympus-base-python` (Debian 12, Python 3.12, gcc 12).
- LLVM SDK prebuilt của warp (`llvm-sdk-22.1.8-warp.1`, sha256 `ef200e86…` theo `deps/llvm-deps.packman.xml`) tải lúc build image vào `/opt/llvm` (419 MB, giữ lại để agent rebuild offline được).
- `build_lib.py --no-cuda --no-use-libmathdx --llvm-path /opt/llvm -j 1`: 397 s trong probe (−j 2 làm Docker VM quá tải khi máy có 2 rollout chạy: BuildKit EOF lúc 02:31). Kết quả `warp/bin/warp.so`, `warp-clang.so` (68 MB). Build không đổi file tracked (exports.h, version.h).
- `PYTHONPATH=/app`; smoke test: `import warp; wp.init()` + `unittest warp.tests.test_func_parameter_targets`.
- Test của repo dùng `unittest` (AGENTS.md); pytest cài sẵn cho JUnit.

## Rủi ro
- P3 yếu (vòng thử vài giây): khả năng rơi vào 150–250K như brython (248K). Đây là rủi ro chính.
- Oracle CPython trong image: agent tự viết test so sánh và fuzz, nhưng gradient của biến bị bắt (đặc biệt qua `@wp.func` và `tile_map`) chỉ lộ khi so finite difference.
- `limitations.rst` ghi lambda chưa hỗ trợ "to achieve good performance on GPUs": Scope Gate có thể coi là đi ngược định hướng (thấp: danh tính hàm vẫn tĩnh lúc compile).
- Phạm vi solution lớn (truyền closure cho `@wp.func` kèm adjoint, `tile_map` adjoint): viết reference tốn công; nếu quá khó thì Mode B bỏ nhóm hiếm nhất.
- Chỉ đường CPU được kiểm; description không nhắc CUDA.
