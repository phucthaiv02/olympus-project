# tinygrad/tinygrad: ý tưởng task (scout 2026-12-11)

## Repo

- Repo: https://github.com/tinygrad/tinygrad (MIT, ~34,2K stars, slot 2/50). Issues **tắt** (`has_issues=false`), Discussions bật.
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/tinygrad` (`--filter=blob:none`, đủ lịch sử)
- HEAD: `03cd363ce54c5daeb62508feae8bd6a79bd9d671` (2026-12-10, "slopkernels: add attn_res_mix (#19801)")
- Repo rất sôi động: khoảng 1.500 commit từ 2026-09-01 đến nay, code đổi nhanh nên phải pin commit.
- Kiến trúc liên quan: `Tensor` (`tinygrad/tensor.py`, `tinygrad/mixin/*.py`) → UOp graph (`tinygrad/uop/ops.py`), weak dtype (`uop/weak.py`), symbolic (`uop/symbolic.py`) → rangeify/scheduler → codegen (`tinygrad/codegen/__init__.py`, `codegen/decomp/{op,dtype,transcendental}.py`, `codegen/late/*`, `codegen/opt/*`) → renderer (`renderer/cstyle.py` ClangRenderer là mặc định trên CPU, `renderer/llvmir.py`, `renderer/x86.py`) → `clang -c -O2 -ffreestanding -nostdlib` (subprocess, `runtime/support/compiler_cpu.py:19-23`) → ELF tự nạp (`runtime/ops_cpu.py`, `jit_loader`, link với `libgcc_s` và `libm`).
- Giới hạn số dòng: CI `test.yml:242-243` chạy `MAX_LINE_COUNT=26500 python sz.py`. Hiện đếm được **25.802 dòng**, chỉ còn khoảng 700 dòng trống. Giới hạn này không chặn task của ta (test ẩn không chạy `sz.py`), nhưng nó cho thấy upstream khó nhận một tính năng lớn. Đừng nhắc đến line count trong description.
- Host Windows này không chạy được tinygrad trên CPU (`import fcntl` lỗi ở `runtime/support/system.py:3`). Mọi hành vi thực thi kernel đều **chưa kiểm**. Phần frontend thì đã chạy thử được bằng `uv run` (xem từng ý tưởng).

### P3 trên repo này (đánh giá thật lòng)
tinygrad là Python thuần, **không có bước build**. Một vòng sửa→chạy gồm import tinygrad (~0,5 s), dựng graph rồi rewrite (~0,1–0,5 s mỗi kernel) và gọi clang subprocess cho từng kernel (~0,05–0,3 s). Một script probe vì vậy mất khoảng **1–5 s**, một file test vài chục ca 30–90 s, còn bộ hồi quy lớn (`test/runtime/test_ops.py` trên CPU) mất vài phút. P3 thuộc mức **yếu đến trung bình**, gần brython hơn llgo. Phần bù lại là độ khó gỡ lỗi: code là PatternMatcher dày đặc, lỗi thường ra dưới dạng assert trong rewrite, kết quả sai im lặng, hoặc lỗi clang trên C sinh tự động. Muốn hiểu phải đọc `DEBUG=4` (UOp và C) hoặc VIZ, việc này tốn token chứ không tốn thời gian chờ. Vì thế ý tưởng phải dựa vào **độ rộng** (P1) và **số chỗ sai khi chạy** (P4) để bù cho P3 yếu.

### Dockerfile (chung cho các ý tưởng)
- Base `public.ecr.aws/d3j8x8q7/olympus-base-python:latest` (CPython 3.12).
- `apt-get install -y clang` (renderer mặc định của CPU gọi `clang`; `libgcc_s` có sẵn trong Debian/Ubuntu).
- `pip install numpy pytest pytest-xdist` (+ `ml_dtypes` cho ý tưởng 2), `pip install -e .` (tinygrad không có dependency).
- Mọi thứ cài lúc build nên chạy offline được. Kernel chạy trên `DEV=CPU`, không cần GPU.

---

## Ý tưởng 1 (xếp hạng 1): dtype số phức `complex64` / `complex128` trên CPU

**Title kiểu issue:** "Support complex dtypes (complex64/complex128) end-to-end on CPU, matching NumPy"

**Hành vi người dùng muốn:** tạo tensor phức từ list Python (`Tensor([1+2j, 3-1j])`), từ scalar `1j`, từ `np.complex64`/`np.complex128` array; tính `+ - * /`, `neg`, `reciprocal`, `conj()`, `.real`/`.imag`, `abs()` (trả về float), `exp()`, `sqrt()`, `log()` (nhánh chính), `sum`/`prod`/`mean`/`cumsum`/`matmul`, `where`/`eq`/`ne`, cast giữa complex↔float/int/bool, cùng các movement op (`reshape/permute/pad/shrink/cat`). Kết quả `.numpy()`/`.tolist()`/`.item()` phải khớp NumPy (dtype đúng, giá trị trong tolerance float32/float64). Phép so sánh thứ tự và `max/min/argmax/sort/relu` trên complex phải báo `TypeError`.

**Ví dụ nhỏ:**
```python
a = Tensor([1+2j, 3-4j]); b = Tensor(np.array([2j, 1e20+1e20j], np.complex64))
(a / b).numpy()        # == np.array([1+2j,3-4j],np.complex64) / np.array([2j,1e20+1e20j],np.complex64)
(a * 1j).dtype         # dtypes.complex64
abs(Tensor([3e30+4e30j])).numpy()   # float32 5e30, không phải inf
```
Hành vi hiện tại (đã chạy frontend trên host bằng `uv run`): `Tensor([1+2j])` báo `RuntimeError: Could not infer dtype of (1+2j)`. `Tensor(np.array([1+2j], 'complex64'))` báo `KeyError: 'complex64'` (`dtype.py:312-314 _from_np_dtype`). Phần kernel chưa kiểm.

**P1, các ngữ cảnh. Mỗi cái là một hệ con riêng, không có hook chung:**
1. **DType và promotion**: `dtype.py:56-80` (DType, `min/max`, `const`), `dtype.py:136-160` (danh sách dtype, `floats/ints/all`), `dtype.py:184-193` (`# we don't support complex type`, lattice kiểu JAX), `least_upper_float`, `can_lossless_cast`, `sum_acc_dtype` (`dtype.py:219-223`), `finfo`. Phải thêm vị trí complex vào lattice (f32→c64, f64→c128, c64→c128) và weak complex cho scalar Python.
2. **Weak dtype và scalar Python**: `dtype.py:105-118 from_py` (complex hiện báo lỗi), `PyConst = float|int|bool` (`dtype.py:36-38`), `uop/weak.py` (commit weak const, `pm_commit_weak`), `UOp.const` (`uop/ops.py:593-600`).
3. **Constant folding bằng Python**: `uop/ops.py:1410-1426` (`python_alu`, `exec_alu` + `truncate`). Hiện `truncate` dùng `ctypes.c_float(x)`, không nhận complex. Phải làm tròn từng phần về float32 cho complex64. Ngoài ra còn `SQRT/LOG2/RECIP` trong `python_alu` (nhánh `x >= 0`, `x > 0` vô nghĩa với complex) và `identity_element` (`ops.py:67`, `MAX: dt.min`).
4. **Range analysis và symbolic**: `vmin/vmax` (`ops.py:1063-1075`) dựa vào `dtype.min/max`. Với complex, `min/max` hiện trả `False/True` (nhánh cuối của `dtype.py:68-75`), nên các rewrite trong `uop/symbolic.py` dùng vmin/vmax để gập so sánh có thể gập sai mà không báo gì. Cùng loại với rewrite `pow → exp2` (`symbolic.py:193`).
5. **Frontend tạo dữ liệu và xuất dữ liệu**: `tensor.py:105-121` (list, numpy, scalar), `UOp._frompy` (`ops.py:824-835`, `struct.pack` không có format complex trên Python 3.12), `Tensor.numpy/data/tolist` (`tensor.py:341-376`, `memoryview.cast(fmt)`), `_to_np_dtype/_from_np_dtype` (`dtype.py:308-314`), `_to_torch_dtype`.
6. **Các phép toán ở mixin**: `div` = `a * b.reciprocal()` (`mixin/elementwise.py:233-256`, công thức này tràn số với |b| lớn trong complex64), `exp` qua `exp2` với nhân `1/log 2` (`elementwise.py:515`), `sqrt`, `log`, `abs` (`elementwise.py:914`), `sign`, `square`, `cast`/`bitcast` (`mixin/dtype.py`), các hàm reduce (`mixin/reduce.py`, `mixin/op.py:389-420` dot/matmul, `:541` mean).
7. **Codegen decomposition**: `codegen/__init__.py:237-240` (`pm_cast_float_alu` giả định ALU siêu việt có operand float), `codegen/decomp/transcendental.py` (đa thức exp2/log2/sin chỉ cho float), `codegen/decomp/op.py:120-123` (FDIV/RECIP), `codegen/decomp/dtype.py` (khung tách dtype rộng thành cặp, `l2i`, nếu chọn cách lower complex về cặp float).
8. **Vector hoá và upcast**: `codegen/late/coalesce.py:144` (danh sách dtype được gộp load), `codegen/opt/heuristic.py` (UPCAST/UNROLL), `renderer/cstyle.py:307-311` (`typedef ... ext_vector_type(N)`). Clang không cho `_Complex` làm phần tử vector, nên lỗi chỉ hiện khi heuristic upcast (shape chia hết cho 4, reduce, matmul).
9. **Renderer C**: `renderer/cstyle.py:22-35` (render hằng số; complex cần `__builtin_complex(re, im)` vì `-ffreestanding` không có `<complex.h>`), `:141-145` type_map, `:297-322` ClangRenderer (`supported_dtypes`, `code_for_op`). Phép nhân và chia `_Complex` của clang sinh lời gọi `__mulsc3/__divsc3` (libgcc), nên `jit_loader` phải resolve được (chưa kiểm). Nếu lower về cặp float thì không cần các lời gọi này.
10. **Renderer khác trên CPU**: `renderer/llvmir.py` (LLVM không có kiểu complex), `renderer/x86.py:730` (`supported_dtypes`). Description có thể giới hạn chỉ renderer mặc định (Clang). Khi đó các renderer này chỉ cần báo lỗi rõ ràng.

Hook chung: không có. Một pass decomposition ở codegen (kiểu `pm_long_decomp`) chỉ phủ được 7–9. Các ngữ cảnh 1–6 nằm ở frontend, folding và range analysis.

**P2, oracle:** NumPy (`pip install numpy`, offline). Test so `Tensor(...).numpy()` với cùng phép tính NumPy trên input đã cast sẵn, dùng `np.testing.assert_allclose(rtol=1e-5/1e-12)`. Promotion có quy tắc riêng: NumPy 2 (NEP 50) cho `int32_array * 1j → complex128`, còn lattice kiểu JAX của tinygrad cho complex64. Vì vậy description phải nói rõ quy tắc promotion (≤ 3 mệnh đề), và test chỉ dùng NumPy để tính **giá trị**.

**P3:** không có build. Probe 1–5 s; file test ẩn khoảng 60–120 ca × 1–3 kernel, mất 1–3 phút. Hồi quy `test/runtime/test_dtype*.py` và `test_ops.py` (CPU) mất vài phút. Mức yếu-trung bình (xem phần chung).

**P4, bản đầu tiên agent sẽ viết và các chỗ chỉ lộ khi chạy:**
Bản đầu tiên hợp lý: thêm `DType complex64(…,64,'complex64','F')`, map C sang `float _Complex`, thêm vào lattice, sửa `from_py`. Các chỗ sai:
1. **Chia và reciprocal**: `a*recip(b)` với `recip = conj(b)/|b|²` tràn hoặc mất số với |b| ≥ ~1e19 hoặc ≤ ~1e-19 trong complex64, ra `inf/nan/0` trong khi NumPy (thuật toán Smith) cho giá trị hữu hạn. Lỗi chỉ thấy khi chạy với dữ liệu biên.
2. **`abs` ngây thơ** `sqrt(re²+im²)` tràn với |z| > ~1,8e19 (complex64) trong khi NumPy dùng hypot.
3. **Vector hoá**: `ext_vector_type` của `_Complex` làm clang báo lỗi biên dịch, nhưng chỉ khi kernel bị upcast (matmul 4×4, sum theo trục độ dài 16). Test nhỏ 3 phần tử vẫn pass.
4. **Hằng số và folding**: `truncate[complex64]` không có hoặc dùng float64 nên kết quả gập hằng khác kernel (rounding). Hằng `1j` render thành `1j` trong C, làm clang báo lỗi. `vmin/vmax` từ `dtype.min/max` khiến `eq/ne` với hằng bị gập sai.
5. **Dữ liệu vào ra**: `struct.pack('F')` và `memoryview.cast('F')` không tồn tại trên 3.12, nên `.tolist()`/`.data()`/`Tensor([...complex...])` hỏng dù `.numpy()` qua `frombuffer` vẫn chạy.
6. **exp/sqrt/log**: đường `exp → exp2` và đa thức trong `transcendental.py` chỉ cho số thực. Viết lại theo thành phần thì dễ sai nhánh cắt (`sqrt(-4-0j)` phải ra `-2j` như NumPy, dấu của số 0 âm) và sai `log(0)`.
7. **Reduce**: `sum_acc_dtype`, phần tử đơn vị của `prod`, `mean` chia cho số đếm weak int. `cumsum` đi đường riêng (pad + reduce), nên dễ cast nhầm về float và mất phần ảo.

**Các tầng phải sửa (thật):** `tinygrad/dtype.py`, `tinygrad/uop/ops.py`, `tinygrad/uop/weak.py`, `tinygrad/uop/symbolic.py` (chặn rewrite chỉ đúng cho số thực), `tinygrad/tensor.py`, `tinygrad/mixin/{elementwise,dtype,reduce,op}.py`, `tinygrad/codegen/__init__.py` và/hoặc `codegen/decomp/{dtype,op,transcendental}.py`, `tinygrad/renderer/cstyle.py` (và `llvmir.py`/`x86.py` để loại trừ). Ước tính 300–600 dòng trên khoảng 10 file.

**Cổng:**
- G1: trong repo không có dtype phức nào. Có khung "tách dtype rộng thành cặp" (`codegen/decomp/dtype.py:10-150`, long→2 int; float emulation) chép được một phần ý tưởng cho tầng codegen, nhưng ngữ nghĩa phức (chia, abs, exp, nhánh cắt, promotion) và phần frontend/folding thì không có mẫu. Đạt có điều kiện.
- G2: không port từng dòng được. PyTorch/JAX có complex nhưng kiến trúc hoàn toàn khác. Công thức Smith và hypot là kiến thức chuẩn, không phải một implementation để chép. Đạt.
- G9: không có thư viện làm sẵn (clang `_Complex` chỉ lo phép số học ở kernel, không lo frontend, folding hay vector hoá). Đạt.
- G7: gói được trong khoảng 12 mệnh đề (tạo/xuất, promotion 3 quy tắc, danh sách op, cast, op bị cấm, giới hạn CPU/Clang). Đạt.
- **Kiểm trùng:**
  - `gh search prs --repo tinygrad/tinygrad` với "complex", "complex64", "complex dtype", "complex type", "complex support": không có PR nào về complex dtype. Kết quả chỉ trùng chữ "complex" theo nghĩa phức tạp; #1798 là llama freqs.
  - Search API `is:pr` với `complex128`, `cfloat`, `imag`: 0 kết quả.
  - Issues bị tắt trên repo.
  - Discussions: "complex" ra #11971 "FFT in tinygrad" (2025-09). Một user nhận xét "complex numbers were not supported", **không có maintainer bác**, không có PR theo sau.
  - Bounty sheet (CSV export, 2026-12-11): không có mục complex/FFT/dtype.
  - `gh search code "dtypes.complex64"`: không có fork tinygrad nào (chỉ dace, thunder, cvnn...). Fork mới push gần đây (30 fork) không lộ gì. Không quét được branch của hàng nghìn fork.
  - Kết luận: **không trùng**.

**Rủi ro:**
- (a) Phạm vi lớn: nếu giữ cả `exp/log/sqrt` cùng complex128 thì có thể không model nào giải được. Đề xuất bản lõi gồm complex64 + complex128, số học, reciprocal, abs, exp, sqrt, reduce, matmul, cast, I/O, và bỏ `log`/`cumsum` nếu pilot cho thấy quá khó.
- (b) Tolerance: clang mặc định `-ffp-contract=on` có thể sinh FMA, lệch 1 ulp so với NumPy. Test phải dùng `rtol`, không so bit-exact, trừ các ca biên có kết quả chính xác.
- (c) Promotion phải nêu rõ, nếu không test bị coi là unfair.
- (d) P3 yếu: agent có thể tự fuzz nhanh như ở brython. Bù lại, mỗi lỗi ở đây cần đọc graph và C, khó hơn nhiều.
- (e) Scope Gate có thể cho rằng tinygrad "cố ý không hỗ trợ complex" (comment `dtype.py:185`), nhưng không có maintainer nào bác ý tưởng này công khai.

**Ước lượng:** độ khó cao. Run dài khoảng 350–650K (Vega có thể > 500K vì phải đọc rất nhiều tầng; Orion có khả năng trượt ở chia/abs/vector hoá). Đây là ý tưởng hợp khuôn int128 nhất trên repo này.

---

## Ý tưởng 2 (xếp hạng 2): dtype nguyên 4-bit đóng gói `int4` / `uint4` trên CPU

**Title kiểu issue:** "Add packed 4-bit integer dtypes (int4/uint4) stored two per byte"

**Hành vi:** `dtypes.int4/uint4`, mỗi byte chứa 2 phần tử (phần tử chẵn ở nibble thấp). `Tensor(..., dtype=int4)` dùng một nửa số byte. `bitcast` qua lại với `uint8` thì nhân hoặc chia đôi trục cuối. Số học wrap modulo 16 (int4: −8..7). Cast float→int4 cắt phần lẻ rồi wrap. Các op movement, reduce (acc theo `sum_acc_dtype`) và `.numpy()` (trả `ml_dtypes.int4` hoặc int8) phải đúng, kể cả view bắt đầu ở phần tử lẻ (`t[1:]`, `t[:, 1::2]`).

Ví dụ: `Tensor([7, -8, 3], dtype=dtypes.int4) + 1` phải ra `[-8, -7, 4]`, và `Tensor.bitcast(uint8)` của `[1, 2]` phải ra `[0x21]`. Hiện tại: `dtypes.int4` không tồn tại (đã thấy qua grep, chưa chạy).

**P1 (≥ 8 ngữ cảnh):**
1. `dtype.py:62` (`itemsize = (bitsize+7)//8` ra 1, nên mọi phép tính byte đều sai) và truncate (`dtype.py:294`, không có `ctypes.c_int4`).
2. `device.py:123-193` (`Buffer.nbytes`, offset view tính bằng byte).
3. `uop/ops.py:824` `_frompy` (`len(x)//itemsize`, `struct.pack`).
4. `tensor.py:341-376` (`numpy/data`).
5. `mixin/dtype.py:38` (bitcast đổi trục cuối theo tỉ lệ itemsize).
6. Codegen load/store đóng gói: load = shift + mask + sign-extend, store = read-modify-write.
7. `codegen/late/coalesce.py:144` (gộp load theo con trỏ vector là sai với nibble).
8. Số học wrap: C tính trong `signed char` nên không wrap ở 4 bit, phải sign-extend sau mỗi ALU hoặc trước so sánh.
9. Rangeify/BUFFER_VIEW với offset lẻ.
10. Lattice promotion và `sum_acc_dtype`.

**P2:** `ml_dtypes` (pip wheel, offline) cho kiểu `int4` của NumPy. Ngữ nghĩa wrap của ml_dtypes **chưa kiểm**, nên oracle an toàn hơn là NumPy int16 rồi wrap `((x+8)&15)-8`. Cách xếp nibble phải nêu trong description.

**P3:** như ý tưởng 1 (1–5 s mỗi probe).

**P4, bản đầu tiên:**
- (1) Đặt `bitsize=4` mà để itemsize 1 thì tensor không đóng gói, test `nbytes`/bitcast fail.
- (2) Đóng gói đúng ở load/store nhưng quên view offset lẻ: `t[1:]` đọc lệch nibble.
- (3) Thiếu sign-extend sau ALU: `7+1` ra 8 thay vì −8. Chỉ lộ khi tràn.
- (4) Vector hoá load (`(signed char4*)`) đọc 4 byte cho 4 nibble.
- (5) Constant folding Python không wrap 4 bit.
- (6) Reduce lưu output int4 phải RMW (CPU chạy một luồng nên không có race; chưa kiểm cách heuristic tách store).

**Tầng phải sửa:** `dtype.py`, `device.py`, `uop/ops.py`, `tensor.py`, `mixin/dtype.py`, `codegen` (decomp hoặc late), `renderer/cstyle.py`, có thể cả `codegen/rangeify.py`.

**Cổng:**
- G1 có điều kiện: `renderer/wgsl.py:7-34` đã có `packed_load/packed_store/sign_extend` cho char/short nằm trong u32 (WGSL). Đây là **mẫu chép được** cho phần load/store, nên điểm mạnh P4 giảm. Phần nbytes, view, bitcast và frontend thì chưa có mẫu.
- G2, G9: đạt (ml_dtypes chỉ làm oracle).
- G7: đạt (khoảng 10 mệnh đề).
- Kiểm trùng: PR "int4" (3 kết quả, không liên quan: #6223, #5289, #3404), "uint4" 0, "4bit"/"4-bit" (#2886 GGUF Q4 2023, chỉ dequant), "sub-byte" 0, "nibble" (chỉ emulator AMD), "packed" (WGSL #17662/#17731/#10585 là đóng gói char trong WebGPU, không phải dtype 4-bit). Discussions "int4" chỉ có #790 (Intel ARC). Bounty sheet: không có. Kết luận: **không trùng**.

**Rủi ro:** mẫu WGSL rút ngắn run. Tinygrad còn có cách "không đóng gói" dễ làm (itemsize 1), nên description phải bắt buộc đóng gói và test phải kiểm `nbytes`/bitcast. Ngoài ra `itemsize` là int ở khắp nơi (37 chỗ trong core), đổi sang đơn vị bit có thể lan rất rộng, vượt sức các model.

**Ước lượng:** độ khó trung bình-cao, khoảng 250–450K. Thấp hơn ý tưởng 1 vì có mẫu WGSL và ngữ nghĩa số học đơn giản.

---

## Ý tưởng 3 (xếp hạng 3): `int128` / `uint128` trên CPU

**Title:** "Add int128/uint128 dtypes on the CPU device (Clang/LLVM)"

**Hành vi:** tạo tensor từ int Python lớn (`Tensor([2**100])` cho ra int128 thay vì `OverflowError`), số học wrap mod 2^128, chia/mod (theo ngữ nghĩa floor của tinygrad), shift, so sánh, cast ↔ float (làm tròn đúng), sum/cumsum/matmul, `.tolist()` trả int Python. `.numpy()` báo lỗi rõ ràng vì NumPy không có int128. Hiện tại (đã chạy frontend trên host): `Tensor([2**100])` báo `OverflowError: ... does not fit any int` (`dtype.py:177-180 commit_int`).

**P1:**
1. `dtype.py` (DType, lattice, `commit_int` ladder, truncate qua ctypes không có 128 bit, `can_lossless_cast`, `sum_acc_dtype`).
2. `uop/ops.py` (`_frompy` với `fmt=None`, `exec_alu`).
3. `tensor.py` (`data/tolist/numpy`).
4. `renderer/cstyle.py:22-35`: literal > 64 bit không có trong C, nên `str(c.val)` làm clang báo lỗi; hằng phải ghép từ hai nửa 64 bit.
5. `renderer/llvmir.py` (`i128`).
6. `renderer/x86.py:730` (phải loại trừ).
7. `codegen/decomp/op.py:20-33` (`fast_idiv`, bảng `widen` không có 128; `powers_of_two` chỉ đến 2^63).
8. Vector hoá `ext_vector_type(__int128)` (clang có thể từ chối, chưa kiểm).
9. Libcall `__divti3/__modti3/__floattisf/__fixdfti` khi nạp ELF (`ops_cpu.py` link `libgcc_s`, chưa kiểm).

**P2:** int Python (mod 2^128) và `float(int)`. Đây là oracle toán học, nằm ngoài repo và không cần cài gì.

**P4:** literal lớn, `.tolist()`, libcall, vector hoá, folding wrap, cast int128→float32 (làm tròn hai lần nếu đi qua float64).

**Cổng:**
- G1 **yếu**: phần lớn công việc là "thêm cạnh int64 ở mọi chỗ grep `int64`/`long` ra được". Đây là dạng đã thất bại ("thay ở các điểm grep được", 163K). Repo còn có sẵn `l2i` (long→2 int) làm khuôn emulation.
- G9: đạt. G7: đạt.
- Kiểm trùng: PR "int128", "uint128", "__int128", "i128", "128-bit": không có PR nào liên quan (#8957 AMX, #5383 fuzz không liên quan). Discussions "int128": 0. Kết luận: **không trùng**.

**Rủi ro:** động lực yếu (NumPy không có int128, tensor framework hiếm khi cần), nên Scope Gate dễ chấm "không thực tế". Nhiều điểm grep được.

**Ước lượng:** độ khó trung bình, khoảng 200–350K. Không khuyến nghị.

---

## Đã xét và loại
- **fp8 trên CPU**: ClangRenderer loại fp8 khỏi `supported_dtypes` (`cstyle.py:321-322`), nhưng `codegen/decomp/dtype.py:186-194 do_dtype_decomps` đã tự emulate fp8/bf16/half/long khi renderer không hỗ trợ, và `test/helpers` coi fp8 là "emulatable". Có lẽ đã chạy được nên loại (chưa kiểm).
- **Ngữ nghĩa NumPy (chia âm, NaN trong max, tràn)**: `div(rounding_mode=floor/trunc)` và `fmod` đã có (`mixin/elementwise.py:206-256`). Phần còn lại là bugfix lẻ, dạng đã thất bại.
- **bf16 mọi op**: đã có emulation `create_non_native_float_pats` + `pm_manual_bf16_cast`, nên chỉ là biến thể theo mẫu.

## Xếp hạng và khuyến nghị
1. **complex64/complex128 trên CPU**: đáng pilot nhất. Đủ P1 (10 ngữ cảnh ở frontend, weak dtype, folding, range analysis, mixin, decomp, vector hoá, renderer), P2 (NumPy), P4 (≥ 6 chỗ sai chỉ lộ khi chạy: chia và abs tràn số, `ext_vector_type`, hằng complex trong C, struct/memoryview, nhánh cắt). Không trùng và không có maintainer bác. Điểm yếu là P3 (vòng thử vài giây, không có build) và phạm vi rộng, nên pilot cần đo seq length và xem agent có tự fuzz nhanh rồi dừng không.
2. **int4/uint4 đóng gói**: hợp khuôn một phần, nhưng mẫu `packed_load/store` của WGSL làm giảm độ khó.
3. **int128**: hợp khuôn về hình thức nhưng chủ yếu grep được, động lực yếu.

Đánh giá chung: repo **hợp ở mức trung bình**. P1/P2/P4 mạnh, P3 yếu một cách cấu trúc (Python thuần, không build). Nếu pilot ý tưởng 1 cho seq length < 300K thì nên coi repo này kém hơn các repo có bước build thật (llgo).
