# Ideation report: NVIDIA/warp (2026-12-18, Mode A, pilot)

- Repo: https://github.com/NVIDIA/warp (Apache-2.0, ~7,5K sao, Python + C++/CUDA)
- Commit pin: `b35503f5c0c131d51de085861f065f587578b422` (main, 2026-12-16; version 1.21.0.dev0)
- Slot: all_used 1/50, mine 0/12, kiểm 2026-12-17 (`slots.sh usable`; `slots.sh need NVIDIA/warp` không in gì ngày 2026-12-18)
- `repo_check.sh NVIDIA/warp`: OK (stars 7462, last_commit 2026-12-16)
- Đọc code: subagent opus (chỉ đọc, không chạy) + tự đọc `codegen.py`, `docs/user_guide/limitations.rst`, `design/forward-mode-jets.md`.

## Ràng buộc môi trường

Container không có GPU: chỉ đường CPU (codegen Python → C++ → clang/LLVM nhúng `warp-clang.so`, include `warp/native/*.h`). Build native CPU-only từ source khả thi (xem `TASK.md` mục Môi trường): `build_lib.py --no-cuda --no-use-libmathdx --llvm-path /opt/llvm` với LLVM SDK prebuilt của chính warp (GitHub release `llvm-sdk-22.1.8-warp.1`, sha256 trong `deps/llvm-deps.packman.xml`) tải lúc build image. Ý tưởng được chọn chỉ cần sửa Python + header (compile lúc chạy kernel), không cần rebuild `warp.so`.

## Ứng viên

### 1. Lambda và `def` lồng (closure) trong thân `@wp.kernel` / `@wp.func` — CHỌN

Chỗ thiếu: `codegen.py:7066-7091` (bảng `node_visitors`) không có `ast.Lambda`; `codegen.py:5154-5156` `NotImplementedError("Lambda expressions are not yet supported")`; `emit_FunctionDef` (`codegen.py:4006`) eval thân `def` lồng tại chỗ định nghĩa (không tạo hàm); `docs/user_guide/limitations.rst:14` liệt kê "Lambda functions" là chưa hỗ trợ (limitation chung "dynamic language features", không phải quyết định bác). Lambda của host đã có cho `wp.map` (`utils.py:1323-1364` `create_warp_function`, ghép source text) và tham số `wp.Function` cho `@wp.func`.

- P1 (≥ 10 ngữ cảnh, không hook chung): gọi trực tiếp + late binding (`emit_Call`, `emit_Assign`, `adj.symbols`); vòng lặp động (`materialize_redefinitions`, `emit_For`/`emit_While` loop_symbols) và vòng unroll (đường riêng); phạm vi tên (tham số/biến cục bộ/`return` sớm của hàm lồng); adjoint (gradient về biến bị bắt: `add_call`, reverse args `codegen_func`); truyền làm tham số `wp.Function` cho `@wp.func` (đặc hoá theo danh tính, `codegen.py:1374`, 3392-3420) kể cả lồng 2 cấp; `wp.tile_map` (`builtins.py:9065-9260`, functor `native/tile.h:3857-3944`, adjoint của biến bị bắt phải cộng dồn qua phần tử); generic (float/vec/mat/struct, overload); module hash/cache (`get_references`, `_TreeSyntax`, `codegen.py:2012-2058`, 7590-7640; factory kernels cùng source khác closure); `wp.static` trong thân lambda; kiểu trả về vec/mat/struct/tuple.
- P2: CPython chạy cùng hàm (thân kernel viết lại thành Python thuần + numpy); gradient so với finite difference. Description không đưa ví dụ vào/ra đầy đủ.
- P3: mỗi vòng = import warp + codegen + compile module C++ bằng clang nhúng (đo trong image, xem `TASK.md`). Không có bước build lại compiler. RISK (giống brython 248K).
- P4 (bản đầu hợp lý: inline thân lambda tại chỗ gọi, hoặc chép `create_warp_function` ghép source → `wp.Function`): (a) inline làm tham số/biến cục bộ của hàm lồng đè symbol cùng tên của kernel, `return` sớm thoát luôn kernel; (b) hàm tổng hợp bind giá trị lúc định nghĩa → sai late binding so với CPython; mất closure constants/globals của hàm bao; (c) truyền vào `@wp.func` nhận tham số hàm: môi trường truyền theo giá trị không có adjoint → gradient về biến bị bắt bằng 0 (chỉ finite difference bắt được); (d) `tile_map` forward đúng nhưng adjoint của biến bị bắt không cộng dồn; (e) key/hash theo text thân lambda → hai kernel factory dùng chung mã.
- G1: RISK trung bình (có mẫu cục bộ `create_warp_function` cho phần ghép source; phần lõi môi trường closure/adjoint/tile_map không có mẫu). G6: PASS (codegen, context/hash, builtins `tile_map`, header `tile.h`). G9: PASS. G11: PASS (tương tác vòng lặp, adjoint, đặc hoá, cache). G13: PASS. G14: RISK. G15: PASS.

### 2. Đệ quy trong `@wp.func` (CPU, có adjoint) — dự phòng, không chọn

`limitations.rst:16`; `context.py:3739-3748` (build_function thêm func sau khi build xong), `context.py:3868-3870` ("call graph should be acyclic"). P1 sát ngưỡng (~8 ngữ cảnh nhưng phần lớn là prototype C++), P4 yếu: chỗ sai chủ yếu là lỗi compile C++ do thiếu khai báo, clang chỉ đúng chỗ, sửa nhanh. G10/G13 RISK → không pilot.

### 3. Gán lại biến cục bộ giữ hàm lúc chạy (`op = f if c else g`) — loại

`codegen.py:6160-6182` báo rõ "Warp does not have function pointers": quyết định thiết kế; một điểm quyết định (tag + switch) → G13 DROP.

### Đã loại khi đọc
- `%`/`//` lệch Python: `%` số nguyên ghi rõ "truncated division" (`builtins.py:17709`), quyết định có chủ đích; `//` có dấu đã floor (`native/builtin.h:704-727`).
- So sánh chuỗi, `and`/`or`: một điểm quyết định (`emit_Compare`, `emit_BoolOp`).
- Toán tử so sánh trên jet: non-goal (`design/forward-mode-jets.md:58`, GH-2184).
- Kiểu float8 mới: chép mẫu bfloat16 (G1 DROP).

## Kiểm trùng (ứng viên 1)

| # | Kiểm | Cách | Kết quả |
|---|---|---|---|
| 1 | code đã có | grep `emit_Lambda`, `ast.Lambda`, `node_visitors`; `git log -S"emit_Lambda"` | không có `emit_Lambda`; `ast.Lambda` chỉ ở `extract_lambda_source` (wp.map); thân `def` lồng bị eval inline |
| 2 | từng bị gỡ | `git log -S"ast.Lambda"` → 3c32d9eb5 (wp.map), 2abd428db, 24ee0108c; `git log -S"Lambda expressions are not yet supported"` → chỉ commit wp.map | không có commit thêm rồi gỡ lambda trong kernel |
| 3 | PR theo từ khóa | `dup_search.sh` với "lambda kernel", "lambda", "nested function", "closure kernel", "inner function", "Lambda expressions are not yet supported", "local function", "tile_map lambda", "function pointer", "recursion" (`dup_search.txt`); `gh search prs/issues` "nested def", "def inside kernel", "closure capture", "local closure", "lambda wp.func", "ast.Lambda" | không PR nào; PR gần nhất: #2577 (open, default args cho `wp.map`), #1476 (merged, bind `wp.func` vào biến cục bộ, GH-1423) — khác cơ chế |
| 4 | code của PR khác | `pr_code_check.sh --limit 200 --grep "ast\.Lambda\|emit_Lambda\|Lambda" warp/_src/codegen.py` (`pr_code_check.txt`) | 35 PR chạm codegen.py; dòng khớp chỉ là `lambda` Python trong test/sort, không PR nào thêm lambda trong kernel |
| 5 | issue tương tự | `issue_check.sh show NVIDIA/warp 1423` | #1423 (bind wp.func vào biến local) đã fix bằng #1476; không có issue lambda-in-kernel, không có not_planned |
| 6 | quyết định thiết kế | `design/*.md`, `AGENTS.md`, `limitations.rst`, `faq.rst:269` | chỉ "Lambda functions" trong danh sách limitations ("to achieve good performance on GPUs"); không có non-goal/RFC bác |
| 7 | hệ sinh thái / fork | `gh search code "emit_Lambda"` | không fork warp nào có |
| 8 | project này | `grep -ril "NVIDIA/warp" */TASK.md` | chưa có task warp nào |

Rủi ro trùng: G4 all_used 1/50 (bài ẩn chưa biết nội dung).
