# numba/llvmlite — scout ý tưởng task (2026-12-11)

- Repo: https://github.com/numba/llvmlite (BSD-2-Clause, ~2.3K stars, slot 3/50)
- Clone: `C:/Users/phuct/Desktop/olympus-project/_scout/llvmlite`
- HEAD: `3943c978ab7f0f1f93b249f6e9f29d4bde613aa1` (2026-12-08, "Merge pull request #1523 from esc/misc/agent_instructions")
- LLVM được hỗ trợ: **22** (`ffi/CMakeLists.txt:26` `LLVMLITE_SUPPORTED_LLVM_VERSION_DEFAULT 22`; wheel 0.50.0 báo `(22, 1, 0)`).
- Quy mô: `llvmlite/ir` ~4.4K dòng Python thuần (sinh text IR), `llvmlite/binding` ~4.3K dòng ctypes, `ffi/` ~4.5K dòng C++ (+1.2K `custom_passes.cpp`).
- AGENTS.md của repo: PR phải gắn issue có nhãn "PR Welcome" (không liên quan, ta không đăng gì).

## Cách kiểm hành vi hiện tại

Không chạy được Linux/Docker. Trên host Windows chạy được wheel chính thức `llvmlite 0.50.0` (LLVM 22.1) qua `uv run --no-project --with llvmlite python ...`. Các probe ở `C:/Users/phuct/AppData/Local/Temp/claude/s/189479775174/scratchpad/{tls_probe.py,tls_probe2.py,weak_probe.py}`. MCJIT trên Windows sinh object **ELF** (asm ra `.tdata`, `@object`), nên đường RuntimeDyldELF giống Linux; ORC trên Windows dùng COFF, khác Linux. Mọi hành vi Linux không ghi "đã kiểm" là **chưa kiểm**.

## Đánh giá chung (thẳng thắn)

llvmlite là binding mỏng. Gần như mọi tính năng còn thiếu ở `llvmlite.ir` đều thuộc dạng "thêm biến thể theo mẫu" (type mới theo `HalfType`, instruction mới theo instruction bên cạnh), và vòng thử của `ir` chỉ mất vài giây (Python thuần + `parse_assembly`). Vậy P3 yếu, G1 fail. Ý tưởng chỉ có P3 thật khi nó **buộc sửa C++ trong `ffi/`**, khi đó mỗi vòng phải build lại `libllvmlite.so`, và nó phải sai khi chạy ở tầng JIT. Mình chỉ tìm được **một** ý tưởng đạt mức đó (TLS). Ý tưởng này vẫn có nguy cơ G9, vì LLVM có sẵn emulated TLS, và độ dài run ước lượng dưới mốc 500K. Các ý tưởng còn lại bị loại vì trùng hoặc vì tính chất.

---

## Ý tưởng 1 (xếp hạng 1): Biến `thread_local` chạy đúng end-to-end: IR builder, binding, MCJIT, ORC, AOT

### Title kiểu issue
"Thread-local global variables abort the process under MCJIT/ORC and cannot be expressed in `llvmlite.ir`"

### Hành vi người dùng muốn
- `ir.GlobalVariable` có thuộc tính `thread_local` (None / `"generaldynamic"` / `"localdynamic"` / `"initialexec"` / `"localexec"`) và in ra IR mà LLVM chấp nhận.
- `binding.ValueRef` đọc và ghi được chế độ thread-local của global.
- Code JIT (MCJIT với cả hai memory manager, ORC LLJIT với cả RTDyld và JITLink, có hoặc không truyền TargetMachine, có hoặc không `add_current_process()`) đọc và ghi biến TLS: mỗi thread OS có bản riêng, khởi tạo bằng initializer (kể cả aggregate, con trỏ tới global khác), và không bao giờ abort process.
- Các API hỏi địa chỉ theo tên (`ExecutionEngine.get_global_value_address`, `ResourceTracker[name]` khi biến TLS được export) trả về địa chỉ bản của **thread đang gọi**.
- Codegen AOT (`TargetMachine.emit_object` / `emit_assembly`) giữ TLS native, để object link được với C biên dịch bằng clang dùng `extern _Thread_local`.

### Ví dụ nhỏ và hành vi hiện tại (đã kiểm trên host, đường ELF)
```llvm
@x = thread_local global i32 5
define i32 @get() { %v = load i32, ptr @x  ret i32 %v }
```
- `create_mcjit_compiler(m, tm)` + `finalize_object()` → **`LLVM ERROR: allocation of TLS not implemented`**, process bị abort. Nguyên nhân: `RuntimeDyld::MemoryManager::allocateTLSSection` mặc định gọi `report_fatal_error` (llvm-project release/22.x `llvm/lib/ExecutionEngine/RuntimeDyld/RuntimeDyld.cpp:1297-1303`). `LlvmliteMemoryManager` (`ffi/memorymanager.h:60`) và `SectionMemoryManager` đều không override hàm này.
- ORC trên Windows (triple MSVC, LLVM tự bật emutls): `JIT session error: Symbols not found: [ __emutls_get_address ]`, rồi `Failed to materialize symbols: { (lib, { __emutls_v.x, get, __emutls_t.x }) }`. Lỗi thứ hai cho thấy symbol `x` biến mất khi dùng emutls. Đã kiểm trên Windows; trên Linux ORC đi đường native TLS: RTDyld abort giống MCJIT, còn JITLink `ELF_x86_64.cpp` chuyển `R_X86_64_TLSGD` thành entry `$__TLSINFO` mà chỉ ELFNixPlatform (cần orc_rt) mới điền khoá. Cả hai **chưa kiểm**.
- `llvmlite.ir` không có `thread_local` (grep toàn repo không có `thread_local`/`tls`, chỉ có tên pass `tlshoist` trong `ffi/PASSREGISTRY.def:258`).

### P1: các ngữ cảnh, mỗi cái ở file hoặc hệ con riêng
1. Text IR: `llvmlite/ir/values.py:793-855` (`GlobalVariable.descr`). Thứ tự từ khoá trong LLVM là linkage, preemption, visibility, DLL storage, `thread_local(...)`, `unnamed_addr`, addrspace, `externally_initialized`, `global`/`constant`; llvmlite hiện in `linkage storage_class unnamed_addr addrspace`.
2. Binding thuộc tính: `ffi/value.cpp:427-440` (mẫu visibility/DLL storage), `llvmlite/binding/value.py:176-195`, khai báo ctypes ở `value.py:530+`.
3. MCJIT tạo engine: `ffi/executionengine.cpp:66-90` (`create_execution_engine`, `EngineBuilder::create(TM)` dùng TM của người dùng; TM thường tạo với `jit=False` mặc định, xem `llvmlite/binding/targets.py:245-247`).
4. TargetMachine options: `ffi/targets.cpp:144-216` (`TargetOptions opt;` chưa set `EmulatedTLS`; có cờ `JIT` nhưng chỉ truyền cho `createTargetMachine`). Đây là chỗ dùng chung cho cả JIT lẫn AOT, nên bật bừa ở đây sẽ làm hỏng ngữ cảnh 7.
5. ORC LLJIT: `ffi/orcjit.cpp:57-141`. JTMB dựng từ template TM (`setOptions(template_tm->Options)`) hoặc `detectHost` khi không có TM; linking layer tự tạo cho RTDyld (`SectionMemoryManager`) và JITLink (`ObjectLinkingLayer`). Đây là hai đường link khác nhau.
6. Phân giải symbol runtime: MCJIT dùng `sys::DynamicLibrary` (`ffi/dylib.cpp`, `binding/dylib.py:add_symbol`). ORC dùng JITDylib do llvmlite tự tạo trong `LLVMPY_LLJIT_Link` (`ffi/orcjit.cpp:175-340`), và chỉ có generator process khi người dùng gọi `add_current_process()` (`orcjit.cpp:299-311`). `libllvmlite.so` được nạp bằng `ctypes.CDLL` (RTLD_LOCAL, `binding/ffi.py:125`).
7. Hỏi địa chỉ theo tên: MCJIT `LLVMPY_GetGlobalValueAddress` (`ffi/executionengine.cpp:100-103`, `binding/executionengine.py:73`); ORC export lookup lúc link (`ffi/orcjit.cpp:330`), `LLVMPY_LLJITLookup` (`orcjit.cpp:144-160`), `ResourceTracker.__getitem__` (`binding/orcjit.py:204`).
8. AOT: `TargetMachine.emit_object/emit_assembly` (`ffi/targets.cpp:229-253`). Object phải link được với C dùng TLS native.
9. Đa module / đa thư viện: `ExecutionEngine.add_module` (`binding/executionengine.py:84`), nhiều `add_ir` trong một `JITLibraryBuilder`, và import giữa JITDylib (`add_jit_library`), tức tham chiếu `external thread_local` tới module khác.

Không có hook chung: MCJIT và ORC tạo TM, chọn linker và phân giải symbol ở những hàm khác nhau; đường hỏi địa chỉ cũng có hai cài đặt riêng.

### P2: oracle
- Ngữ nghĩa TLS của C11 `_Thread_local` / ELF TLS. Oracle thật là **cùng file `.ll` biên dịch bằng `clang-22 -shared -fPIC`**, nạp qua `ctypes`, chạy cùng driver Python đa luồng (`threading`, mỗi luồng ghi và đọc lại, kiểm giá trị khởi tạo, so địa chỉ giữa các luồng). Kết quả JIT phải khớp bản native.
- AOT: `clang-22` link object do llvmlite emit với một `main.c` dùng pthread, rồi chạy.
- Docker: base `olympus-base-python` cộng repo apt.llvm.org (`llvm-toolchain-<distro>-22`), cài `llvm-22-dev clang-22 cmake g++ zlib1g-dev libzstd-dev` lúc build, rồi build llvmlite bằng `LLVM_DIR=/usr/lib/llvm-22/lib/cmake/llvm python ffi/build.py && pip install -e . --no-build-isolation --no-deps`. Sau khi build thì chạy offline và tất định (hidden test chạy mỗi case trong subprocess, vì case sai sẽ abort process).
- Rủi ro P2: llvmlite thường build với llvmdev có patch của Numba (SVML...). Build với LLVM 22 vanilla từ apt có thể làm vài test cũ fail; hidden test chỉ nên nằm trong file mới. **Chưa kiểm** build với apt LLVM.

### P3: vòng thử
Mọi thay đổi ở ngữ cảnh 3–8 là C++ trong `ffi/`, nên phải build lại `libllvmlite.so`. Lần đầu build 16 file C++ (gồm `custom_passes.cpp`, `newpassmanagers.cpp` nặng) ước ~3–6 phút. Sửa một file rồi link lại với các lib LLVM tĩnh ước ~30–90 s (ước lượng, chưa đo). Một lần chạy probe JIT đa luồng mất ~1–2 s. Một vòng vì thế mất khoảng 1–2 phút, đạt mức "đắt" của khuôn. Riêng phần `ir` chỉ vài giây.

### P4: bản cài đặt đầu tiên và các chỗ sai chỉ lộ khi chạy
Bản đầu hợp lý: thêm `thread_local` vào `GlobalVariable.descr`, thêm getter/setter binding, rồi khi thấy abort thì bật `opt.EmulatedTLS = true` trong `LLVMPY_CreateTargetMachine` khi `JIT` true.
1. MCJIT với TM tạo kiểu mặc định (`jit=False`, cách dùng phổ biến) vẫn abort (`allocation of TLS not implemented`). ORC không truyền TM dùng `detectHost` nên cũng không có emutls. Cả hai chỉ lộ khi chạy.
2. `__emutls_get_address` không phân giải được (đã thấy trên ORC/Windows). Trên Linux, symbol này nằm trong `libgcc_s`, vốn được nạp gián tiếp qua `libllvmlite.so` với RTLD_LOCAL. Việc nó có trong global scope hay không tuỳ tiến trình, và MCJIT (`DynamicLibrary` explicit symbols) với ORC (mỗi JITDylib tự tạo, không có process generator nếu người dùng không gọi `add_current_process`) cần hai cách cấp symbol khác nhau. Lộ ra dưới dạng LLVM ERROR/abort hoặc "Symbols not found".
3. Khi dùng emutls, symbol `x` không còn tồn tại (chỉ có `__emutls_v.x`/`__emutls_t.x`). Vì vậy `get_global_value_address("x")` trả về 0 và `export_symbol("x")` làm link thất bại (đã thấy thông báo materialize trên Windows). Bản sửa ngây thơ tính địa chỉ một lần lúc link, trên thread đang link, nên các thread khác nhận địa chỉ của thread chính. Lỗi này chỉ lộ trong test đa luồng.
4. Bật emutls ở chỗ dùng chung (TM hoặc `create_target_machine`) làm `emit_object` sinh `__emutls_v.x`, nên object không link được với C dùng `extern _Thread_local int x` (undefined `x`). Chỉ lộ khi link bằng clang.
5. Bản sửa đầu cho MCJIT thường không phủ ORC JITLink, vì đường `ObjectLinkingLayer` khác RTDyld: native TLSGD cần `$__TLSINFO` do platform điền (chưa kiểm hành vi cụ thể trên Linux).
6. Đặt `thread_local` sai vị trí trong text sẽ bị `parse_assembly` từ chối. Lỗi này lộ nhanh, chỉ tốn vài giây.

### Các tầng phải sửa
`llvmlite/ir/values.py` (GlobalVariable), `ffi/value.cpp` + `llvmlite/binding/value.py` (thuộc tính), `ffi/executionengine.cpp` (MCJIT: options TM, symbol, hỏi địa chỉ TLS theo thread), `ffi/orcjit.cpp` + `llvmlite/binding/orcjit.py` (JTMB options, cấp `__emutls_get_address` cho JITDylib, export/lookup TLS), `ffi/targets.cpp` (không phá AOT), có thể thêm `ffi/dylib.cpp`, docs `docs/source/user-guide/binding/execution-engine.rst`, `docs/source/user-guide/ir/*`.

### G1 / G2 / G9 / G7
- G1: trong repo không có mẫu TLS. Riêng getter/setter binding thì theo mẫu visibility, nhưng đó là phần nhỏ. **Đạt**.
- G2: không có implementation tham chiếu để port; lời giải là ghép nối LLVM (emutls) và runtime libgcc. **Đạt**.
- G9: **rủi ro trung bình**. LLVM có sẵn `TargetOptions::EmulatedTLS` và libgcc có runtime, nên phần "cấp phát TLS" thì thư viện nền đã làm. Phần còn lại cho agent là chọn đúng chỗ bật, cấp symbol theo từng engine, hỏi địa chỉ theo thread và giữ AOT native. Lời giải tham chiếu ước ~250–450 dòng (C++ + Python + test).
- G7: khoảng 9 mệnh đề (thuộc tính ir; thuộc tính binding; MCJIT ×2 memory manager; ORC ×2 linker, có hoặc không TM/process symbols; đa module; per-thread init; hỏi địa chỉ theo thread; AOT native; không abort). **Đạt**.

### Kiểm trùng (G3)
- `gh search prs/issues --repo numba/llvmlite` với "thread_local", "thread local", "TLS", "emulated TLS", "__emutls", "allocation of TLS": không có kết quả liên quan (chỉ ra #1351 wheel 3.14t, #852/#853/#628 cài đặt).
- Dump toàn bộ 968 PR (mọi trạng thái) và 547 issue qua `gh api --paginate`, grep `thread|tls|emut`: không có gì về TLS (chỉ #318 thread-safety, #1338 free-threading, đều không liên quan).
- 40 fork mới nhất (`repos/numba/llvmlite/forks?sort=newest`): không có branch tls/thread/emutls (chỉ `lesshaste:add-x86-fp80-ir-type`).
- numba/numba "thread_local llvmlite": không có kết quả.

### Rủi ro và ước lượng
- Agent mạnh biết ngay "JIT + TLS thì dùng emulated TLS". Các bẫy còn lại (TM mặc định, symbol theo engine, địa chỉ theo thread, AOT) là 3–4 vòng build–chạy, mỗi vòng 1–2 phút.
- Ước lượng thật lòng: **~200–350K** cho Sonnet, khó đạt 500K. Mức này cao hơn các mẫu "thêm biến thể" (81–126K), ngang hoặc thấp hơn llgo C union pilot (259K), và thấp hơn int128 (441–576K). Orion có thể giải dưới 256K nếu nắm emutls.
- Rủi ro môi trường: hành vi `__emutls_get_address` tuỳ image (libgcc_s có trong global scope hay không). Phải kiểm bằng Docker trước khi viết test.
- Rủi ro Scope Gate: có thể bị chấm "LLVM đã có sẵn, chỉ bật cờ" nếu description không nhấn mạnh các ngữ cảnh 5–8.

---

## Ý tưởng 2 (xếp hạng 2, không khuyên pilot): Ngữ nghĩa link ELF cho weak / linkonce / extern_weak / common / comdat giữa nhiều module trong JIT

### Hành vi
Nhiều module đưa vào cùng engine (MCJIT `add_module`, ORC nhiều `add_ir` / nhiều JITDylib) phải chọn định nghĩa giống `clang` + `ld` khi link các object đó: định nghĩa mạnh thắng weak, linkonce_odr hợp nhất, `extern_weak` không có định nghĩa thì có giá trị null, comdat chọn một nhóm. `llvmlite.ir` cũng cần thêm comdat (hiện chưa có).

### Hành vi hiện tại (đã kiểm trên host, probe `weak_probe.py`)
- MCJIT (ELF): module A có `@w = weak global i32 1`, module B có `@w = global i32 2`, cho kết quả `ga 11 gb 12`. Mỗi module dùng **một `w` riêng**, sai so với ld (cả hai phải thấy 2). `extern_weak` không định nghĩa thì cho 0 (đúng).
- ORC (COFF/Windows): `LLVM ERROR: Program used external function 'ew' which could not be resolved!`, abort với `extern_weak`. Trên Linux **chưa kiểm**.

### Đánh giá
- P2 tốt (oracle là clang+ld), P3 tốt (sửa C++ ffi), P4 có.
- Tuy vậy phần lớn lỗi nằm **trong LLVM** (RuntimeDyld resolve symbol cục bộ trong từng object trước). llvmlite chỉ vá vòng ngoài được, ví dụ link module trước khi codegen bằng `llvm::Linker`, mà đó lại là "thư viện nền làm phần nặng" (G9 fail: `binding.Module.link_in` đã có sẵn).
- Ngữ nghĩa ELF tĩnh và động khác nhau (glibc runtime không phân biệt weak/strong giữa các DSO), nên đặc tả dễ bị chê mơ hồ.
- Kiểm trùng: grep PR/issue "weak|extern_weak|comdat": chỉ có PR #169 (merged, initializer mặc định), không trùng.
- Ước lượng: không chắc, rủi ro Scope Gate cao. **Không khuyên.**

---

## Ý tưởng đã loại (kèm lý do)

| Ý tưởng | Lý do loại | Bằng chứng |
|---|---|---|
| fp128 / x86_fp80 / bfloat (long double) end-to-end: ir, binding `as_ir`, hằng số, ABI ctypes | **G3**: PR đang mở #1504 "Add IR-level support for x86_fp80" (lesshaste, fork branch `add-x86-fp80-ir-type`, push 2026-10-08); issue #1140 mở, maintainer nói cần compiler-rt. Riêng bfloat thì là biến thể theo mẫu `HalfType` (G1) | https://github.com/numba/llvmlite/pull/1504, https://github.com/numba/llvmlite/issues/1140 |
| Lift `binding.ModuleRef` thành `ir.Module` (parse .ll vào ir) | **G3**: maintainer từ chối ở #122 (pitrou: "it's lot of work and it's not something we are interested in ... third-party library"); #1117 mở, gmarkall: "large effort". Phạm vi quá rộng (G7) | https://github.com/numba/llvmlite/issues/122, https://github.com/numba/llvmlite/issues/1117 |
| GC statepoints / stackmaps / token type qua JIT | **G3 một phần**: operand bundles có PR mở #1056 (IntelLabs). Phạm vi 3 nhóm quy tắc (G7) | https://github.com/numba/llvmlite/pull/1056 |
| Exception handling (landingpad/invoke/resume) qua JIT | Đã có trong ir (`builder.landingpad/invoke/resume`, `Function.personality` ở `ir/values.py:916`). LLJIT generic platform tự thêm `EHFrameRegistrationPlugin` (llvm `Orc/LLJIT.cpp:1208-1258`); RTDyld đăng ký eh_frame qua `RTDyldMemoryManager`. Gần như không còn gì để làm (P4 không có) | code đã đọc |
| global ctor/dtor qua JIT | Đã có: `run_static_constructors` (`binding/executionengine.py:101`), ORC `initialize`/`deinitialize` (`ffi/orcjit.cpp:321,357`) | code |
| Scalable vector (`<vscale x N x T>`) | x86-64 không codegen được, nên oracle chỉ còn verifier/llvm-as và mỗi vòng vài giây (P2/P3 yếu); lại là biến thể theo mẫu `VectorType` (G1) | `ir/types.py:452-510` |
| Struct trả về / truyền theo giá trị khi gọi qua ctypes (C ABI lowering) | Phải port bộ phân loại ABI của clang (G2 publicly-solved). Thuộc phạm vi numba, không phải llvmlite | — |
| Instruction mới (freeze, catchswitch/catchpad/cleanuppad, va_arg, callbr) | G1: thêm theo mẫu instruction bên cạnh, vòng thử vài giây; `ptrtoaddr` đã có PR mở #1512 | `ir/instructions.py` |
| `TypeRef.as_ir` cho identified struct (hiện trả về type opaque không body, `ir/types.py:645-653`) | Quá nhỏ, một chỗ sửa | code |

## Xếp hạng

1. **TLS end-to-end**: ý tưởng duy nhất hợp khuôn ở mức chấp nhận được (P1 ~9 ngữ cảnh ở ir/binding/MCJIT/ORC/AOT, P2 clang, P3 build ffi 30–90 s, P4 có 4–5 bẫy chỉ lộ khi chạy; đã thấy abort thật trên host). Nếu pilot: trước hết dựng Docker với apt LLVM 22, build llvmlite, kiểm hành vi Linux (MCJIT, ORC RTDyld, ORC JITLink, `__emutls_get_address` có trong global scope không), sau đó mới viết description. Kỳ vọng ~200–350K, có thể không đạt 500K.
2. Weak/linkonce semantics: không khuyên (G9, lỗi nằm trong LLVM, đặc tả mơ hồ).

**Kết luận:** repo hợp khuôn ở mức yếu. Ngoài TLS, mọi hướng đều fail G1/G3/P3. Nếu cần ứng viên chắc ≥500K thì nên ưu tiên repo khác. TLS chỉ đáng pilot nếu kiểm Docker trước để xác nhận các bẫy 2–5 có thật trên Linux.
