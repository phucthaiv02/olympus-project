# Repo candidates 2026-12-18

Mọi repo dưới đây: `repo_check.sh` = OK (license cho phép, sao ≥ 500, commit trong 12 tháng, không archived) ngày 2026-12-18. Đã loại repo trong `REPO-SLOTS.csv`, repo các thư mục task đã dùng, và repo nêu trong brief. Chưa kiểm slot platform.

| # | Repo | Sao | Ngôn ngữ | Vì sao hợp (oracle / vòng build) | Hợp khuôn |
|---|---|---|---|---|---|
| 1 | konsoletyper/teavm | 3159 | Java | Java bytecode → JS/Wasm/C; oracle JVM (cùng chương trình chạy trên `java`); mỗi vòng build lại compiler rồi biên dịch + chạy trong node; khái niệm mới đi qua class model, IR, optimizer, backend, runtime | cao |
| 2 | xlab/c-for-go | 1684 | Go | sinh Go bindings (cgo) từ header C; oracle clang/C; mỗi vòng sinh lại binding rồi build cgo; kiểu C mới đi qua parser, translator, generator, conversion helpers | cao |
| 3 | pkujhd/goloader | 580 | Go | nạp/link object file của gc lúc chạy; oracle gc (`go run` cùng chương trình); mỗi vòng compile object rồi relocate + chạy; đụng relocation, itab, type, pclntab, GC | cao |
| 4 | py2many/py2many | 1360 | Python | Python → C++/Go/Rust/...; oracle CPython so với output build bằng g++/go; khái niệm mới đi qua inference, rewriter, từng backend | cao |
| 5 | dylibso/chicory | 1155 | Java | Wasm runtime thuần Java + AOT Wasm → JVM bytecode; oracle wasm spec testsuite / wasmtime; mỗi vòng build Maven + chạy spec test; interpreter và AOT phải cùng đúng | cao |
| 6 | mirkosertic/Bytecoder | 965 | Java | JVM bytecode → JS/Wasm; oracle JVM; vòng build compiler + chạy output; IR, SSA, backend JS và Wasm, runtime | cao |
| 7 | Vineflower/vineflower | 2520 | Java | decompiler Java; oracle javac + JVM (decompile → recompile → chạy ra cùng kết quả); construct mới đi qua bytecode reader, control flow, expression, writer | cao |
| 8 | leibnitz27/cfr | 2773 | Java | decompiler Java; oracle javac + JVM như trên; nhiều pass biến đổi độc lập | cao |
| 9 | spcl/dace | 608 | Python | Python/numpy → SDFG → C++ (build bằng gcc mỗi lần chạy); oracle numpy; frontend, transformation, codegen | cao |
| 10 | NVIDIA/warp | 7462 | Python | kernel Python → C++/CUDA, đường CPU build bằng clang mỗi lần; oracle numpy; kiểu mới đi qua codegen, builtins, adjoint (autodiff), runtime (sao > 5000) | cao |
| 11 | golang/mobile | 6234 | Go | `gomobile bind` sinh binding Go → Java/ObjC; oracle JVM + gc; kiểu mới đi qua bind generator Go, Java, JNI/C glue (sao > 5000; cần Android SDK/JDK trong image) | cao |
| 12 | bytecodealliance/wasmtime-py | 545 | Python | binding Python của wasmtime + bindgen component → Python; oracle wasmtime (CLI/Rust); kiểu WIT mới đi qua bindgen, lift/lower, runtime | vừa |
| 13 | Lightning-AI/lightning-thunder | 1476 | Python | trace compiler cho PyTorch; oracle eager PyTorch; op/kiểu mới đi qua trace, transform (autograd), executor | vừa |
| 14 | cilium/ebpf | 8069 | Go | assembler/loader eBPF, BTF, link; oracle verifier kernel; nhưng cần kernel/privileged trong Docker (`--network none` không đủ) (sao > 5000) | vừa |
| 15 | aquasecurity/libbpfgo | 855 | Go | cgo binding libbpf; oracle libbpf/kernel; cũng cần privileged | vừa |
| 16 | bytecodealliance/wasmtime-go | 926 | Go | cgo binding wasmtime C API; oracle wasmtime; wrapper khá mỏng (P1 yếu) | vừa |
| 17 | Shopify/go-lua | 3471 | Go | Lua 5.2 VM bằng Go; oracle `lua` chuẩn; compiler + VM + stdlib, nhưng vòng `go test` nhanh (P3 yếu) | vừa |
| 18 | hpyproject/hpy | 1140 | Python | C API mới cho Python (universal + CPython ABI); oracle CPython; mỗi vòng build extension C; ABI, debug mode, trampoline | vừa |
| 19 | chaquo/chaquopy | 1279 | Python | bridge Python ↔ Java; oracle JVM + CPython; conversion qua nhiều tầng, nhưng build Android nặng | vừa |
| 20 | amaranth-lang/amaranth | 2149 | Python | HDL Python → RTLIL/Verilog; oracle Yosys + mô phỏng; khái niệm mới qua AST, IR, back-end, simulator | vừa |
| 21 | zhkl0228/unidbg | 5372 | Java | emulator ARM/ARM64 (Android/iOS) bằng Java; oracle CPU thật/unicorn; syscall, linker, JNI (sao > 5000) | vừa |
| 22 | evhub/coconut | 4357 | Python | ngôn ngữ chức năng transpile sang Python; oracle CPython; nhiều tầng compiler, nhưng vòng thử nhanh (P3 yếu) | vừa |
| 23 | chipsalliance/riscv-dv | 1392 | Python | sinh chương trình test RISC-V; oracle ISS (spike) | vừa |
| 24 | angr/angr | 9529 | Python | phân tích nhị phân / thực thi ký hiệu; oracle CPU thật; repo rất lớn (sao > 5000) | vừa |
| 25 | wjakob/nanobind | 3828 | C++ | sinh binding C++ ↔ Python; oracle CPython + compiler C++; mỗi vòng build extension (ngôn ngữ C++) | vừa |

Đã kiểm nhưng loại: ebitengine/purego (lang=Assembly, CHECK), elliotchance/c2go và gotranspile/cxgo (không commit 12 tháng), rogchap/v8go, wasmerio/wasmer-go, google/gapid (không commit), mandiant/GoReSym, ethereum/py-evm, hidet-org/hidet (archived), llir/llvm, gnolang/gno, tinygo-org/tinygo, usbarmory/tamago, vyperlang/vyper, hylang/hy, pycparser, pytype, CrossHair, cppyy, xdsl, py4j, jnr-ffi, jna, javacpp, procyon, Nuitka, executorch, pybind11 (license không cho phép), goplus/ixgo, pyccel, pyvex, ppci, proguard-core, extism/go-sdk, go-gl/glow, golang/arch (sao < 500), cython (lang=Cython), taichi (không commit), d5/tengo, jhump/protoreflect, ncruces/go-sqlite3 (OK nhưng không có oracle ngoài / vòng build nhẹ).

konsoletyper/teavm xlab/c-for-go pkujhd/goloader py2many/py2many dylibso/chicory mirkosertic/Bytecoder Vineflower/vineflower leibnitz27/cfr spcl/dace NVIDIA/warp golang/mobile bytecodealliance/wasmtime-py Lightning-AI/lightning-thunder cilium/ebpf aquasecurity/libbpfgo bytecodealliance/wasmtime-go Shopify/go-lua hpyproject/hpy chaquo/chaquopy amaranth-lang/amaranth zhkl0228/unidbg evhub/coconut chipsalliance/riscv-dv angr/angr wjakob/nanobind
