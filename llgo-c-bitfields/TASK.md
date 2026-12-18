# Task: Support C bit-fields in Go structs with a bits:"N" field tag (xgo-dev/llgo)

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go)
- Commit: 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (2026-12-09; cùng pin với llgo-c-union/llgo-trimpath/llgo-deadlock-detection; upstream main e1138f07 ngày 2026-12-11 hơn 92 commit, không commit nào đụng layout struct/bit-field — `_scout` compare, xem `ideation-report.md`)
- Issue URL: (không có; `ISSUE.md` viết local)
- Slot lúc chọn: all_used 1/50, mine 1/12, kiểm 2026-12-10 (`slots.sh usable`; `slots.sh need xgo-dev/llgo` không in gì ngày 2026-12-11). Lưu ý: llgo-c-union cũng dùng repo này (chưa nộp).
- Title: Support C bit-fields in Go structs with a bits:"N" field tag
- Language: go — Category: feature_request
- Trạng thái: v3 pilot (chỉ description + Dockerfile), chờ rollout thử v3. Chưa viết test/solution.

## Description
`description_vi.md` (nguồn), `desc-vi/description.gtx-raw.md` (gtx thô), `description.md` (312 từ). Sửa tay bản gtx: gtx làm mất nửa sau câu ví dụ ("… and `ID int32` must be the same as `struct {…}` in C. The tag can be used on …") → dịch lại tay từ tiếng Việt; "Add bit-field of C to struct Go" → "Add C bit-fields to Go structs"; "struct C" → "C struct"; "signed-expanded" → "sign-extended"; "lower N bits" → "low N bits"; "composite assignments" → "compound assignments"; "type declarations in functions" → "types declared inside functions"; "when making map keys" → "as map keys"; "all fields with their names" → "all their named fields"; bỏ zero-width space; "must usually match" → "must match" (gtx thêm "usually" sai nghĩa).

Khuôn: description int128/union (yêu cầu + ví dụ cú pháp; một bất biến rộng + danh sách ngữ cảnh ở mức nhóm; oracle clang; một quy tắc cho chỗ C không định nghĩa (`==`)). Không có đoạn loại trừ ở v1 (theo task-generator: chỉ thêm khi check chỉ ra).

## Cổng (G1–G15) — chi tiết và bằng chứng ở `ideation-report.md` (subagent, 2026-12-11)
| # | Kết quả | Ghi chú |
|---|---|---|
| G1 mẫu sẵn | PASS | `git grep -i "bitfield\|bit-field\|bits:\""` rỗng; `structLayout` HostLayout chỉ ánh xạ field↔phần tử 1-1 |
| G2 port tham chiếu | PASS | quy tắc SysV/clang `LayoutBitField` là C++; phần lớn là tích hợp codegen/runtime |
| G3 PR/fork | PASS | gh search prs/issues/code "bitfield", "bit-field", "bit field": không; 7 fork mới push, 1004 nhánh: không nhánh bit-field |
| G4 all_used | RISK thấp | 1/50 (int128 của người khác? + bài của mình); union cùng repo của mình |
| G6 phạm vi kiến trúc | PASS | ≥ 7 tầng: ssa/type.go (sizes), ssa/type_layout.go (LLVM body), ssa/datastruct.go + ssa/memory.go (truy cập), cl/compile.go nhánh FieldAddr, cl/static_init.go, ssa/expr.go + ssa/abitype.go (==/hash), ssa/expr.go Convert, runtime/abi + reflect |
| G7 phạm vi hành vi | PASS | 1 nhóm (bit-field layout + giá trị), ~13 mệnh đề |
| G9 thư viện nền | PASS | LLVM/go/types không có bit-field |
| G10 lần thử đầu sai | PASS (dự đoán) | ≥ 6 chỗ: Offsetsof không thấy tag; quy tắc dùng chung đơn vị/`:0`; mở rộng dấu/mask; static init; ==/hash theo byte; Convert khác tag; reflect đọc trọn đơn vị |
| G13 phủ khắp | PASS | ≥ 8 ngữ cảnh ở file riêng, không hook chung |
| G14 vòng đắt | PASS | build lại compiler + llgo build + clang (~4,5 phút/lượt test theo llgo-c-union) |
| G15 oracle ngoài | PASS | clang-22 trong image |
| Derivative so với union | RISK MEDIUM-LOW | cùng tầng nhưng cốt lõi khác (dưới mức byte, không directive) |

## Rủi ro
- Hệ sinh thái: llcppg #770/#942 (đã merge) xử lý bit-field ở tầng generator; giống tình huống llcppg #764 với union (union vẫn PASS Scope Gate).
- Hai task C-layout trên cùng repo của cùng người nộp: reviewer có thể coi là "loạt".
- Run dự đoán 250K–450K (union 259K).

## v2 (Mode B, 2026-12-11)
- Lý do: rollout thử v1 = 362.430 (`rollouts/20261211-003322/evaluation.md`), agent tự báo xong; các giới hạn agent tự nêu thành yêu cầu mới.
- Thêm đoạn 4: tag sai → lỗi biên dịch có vị trí (không panic); lấy địa chỉ bit-field (tường minh/ngầm) → lỗi biên dịch; `reflect.StructOf` với tag `bits` = cùng layout/hành vi như kiểu khai báo (reflection, `==` qua interface, map key).
- Dịch: chỉ đoạn mới qua gtx; sửa tay "compilation error" → "compile error", "reported in the position of" → "reported at the field's position", "does not cause" → "and must not make", "declaration type" → "type declared in source", "making map keys" → "using them as map keys". v1 lưu ở `desc-vi/description.v1.md`.

## v3 (Mode B, 2026-12-18)
- Lý do: rollout thử v2 = 413.436 (`rollouts/20261218-023416/evaluation.md`, 83% ngưỡng 500K), agent tự kết thúc; evaluation mục 3 gợi ý đào sâu cùng mục đích "bit-field đúng ở mọi nơi giá trị struct đi qua".
- Finding evaluation v2 → thay đổi:
  - [MEDIUM] < 500K, SHORT + STOPPED_EARLY → mở rộng câu oracle clang (đoạn 3, ở mức nhóm như int128): struct bit-field truyền/trả theo giá trị hay qua con trỏ giữa Go và C **theo cả hai chiều** (thêm chiều C gọi lại hàm Go = callback), và qua `reflect.Value.Call` / hàm tạo bằng `reflect.MakeFunc`.
    - Vì sao bản v2 của agent chưa phủ: `workspace.diff` chỉ có test Go→C (`cl/_testbitfield/cabi/main.go`: 10 hàm `//go:linkname C.*`, không có callback); `cl/_testbitfield/reflect/main.go` không gọi `Call`/`MakeFunc` (grep rỗng); evaluation mục 1: "`reflect.Call`/`MakeFunc` với struct bit-field chưa chạy xong vì timeout". Bản v2 mô tả bit-field cho libffi bằng padding nguyên (`call_bridge_ffi.go` hunk `toFFIStructType`), chưa chạy lần nào.
    - Đường code riêng (G13), không qua hook layout/truy cập agent đã sửa: callback C→Go đi qua adapter native riêng `ssa/native_abi.go:227` (gọi `nativeFuncvalAdapter`) và `ssa/native_abi.go:239` (`nativeCallback`, "when the two physical ABIs differ") rồi phân loại SysV theo kiểu LLVM ở `internal/cabi/arch.go:96` (`classifyAggregate`) — agent không sửa `native_abi.go` hay `internal/cabi`, còn kiểu LLVM của struct bit-field là các mảng `[N x i8]` + phần tử căn lề (`ssa/type_layout.go` hunk `toLLVMBitfieldBody`); `reflect.Value.Call` dựng chữ ký libffi ở `runtime/internal/lib/reflect/call_bridge_ffi.go:41`/`:97` (`toFFIType`/`toFFIStructType`), `reflect.MakeFunc` dựng closure libffi ở `runtime/internal/lib/reflect/makefunc_ffi.go:22` (`ffi.NewClosure`) và đọc/ghi tham số theo layout ở phía nhận.
    - Kiểm offline: linux/amd64, oracle clang-22 (C gọi callback nhận/trả struct bit-field, in field) và gc cho phần reflect (bit-field so với struct Go thường cùng giá trị field).
  - Các gợi ý khác của evaluation không lấy: struct lồng/nhúng/mảng trong struct — agent v2 đã có test (`Nest`, `Wrap`, `Node` nhúng `Flags`, `G[T]` trong `workspace.diff`); `reflect.DeepEqual`/`Value.Equal` với field `_` — gc so cả field `_` nên "bỏ qua `_`" trái gc, không có oracle rõ; `unsafe.Offsetof` của bit-field — phải tự chọn một quy ước không có oracle (gc bỏ qua tag), dễ thành unfair. wasm/Windows/big-endian: không kiểm được offline.
  - [LOW] môi trường nửa máy (kill/timeout) → không đổi description; rollout v3 nên chạy 6 GB như R1 nếu có thể.
- Câu chữ: chỉ thay câu đầu đoạn 3 thành 2 câu; không đổi đoạn khác, không thêm câu loại trừ. 484 từ tiếng Anh (v2 438), < 1000.
- Dịch: gtx chạy được (không 429), bản thô ở `desc-vi/description.gtx-raw.md` (bản thô cũ: `desc-vi/description.gtx-raw.v2.md`). gtx lại làm mất nửa sau câu ví dụ và lặp các lỗi v1/v2 ("struct Go", "signed-expanded", "must usually match", "making map keys", "declaration type"...), nên `description.md` = bản v2 tiếng Anh (đã sửa tay, `desc-vi/description.v2.md`) + câu mới dịch theo gtx có sửa tay: "even if the struct has bit-fields passed in" → "including when a struct with bit-fields is passed in"; "the C function calls back" → "a C function calls back"; "a constructor using `reflect.MakeFunc`" → "functions created with `reflect.MakeFunc`" (gtx sai nghĩa). v2 lưu ở `desc-vi/description.v2.md`, `desc-vi/description_vi.v2.md`.
- Dockerfile, task.json, image không đổi (`olympus-task-llgo-c-bitfields:8d1b64710f37`, 3c6e4e008b9b).
