# Task: Support C bit-fields in Go structs with a bits:"N" field tag (xgo-dev/llgo)

- Repo: https://github.com/xgo-dev/llgo (Apache-2.0, Go)
- Commit: 03fc93dd4e8c0d1d71dffc53febdbbba601f461c (2026-12-09; cùng pin với llgo-c-union/llgo-trimpath/llgo-deadlock-detection; upstream main e1138f07 ngày 2026-12-11 hơn 92 commit, không commit nào đụng layout struct/bit-field — `_scout` compare, xem `ideation-report.md`)
- Issue URL: (không có; `ISSUE.md` viết local)
- Slot lúc chọn: all_used 1/50, mine 1/12, kiểm 2026-12-10 (`slots.sh usable`; `slots.sh need xgo-dev/llgo` không in gì ngày 2026-12-11). Lưu ý: llgo-c-union cũng dùng repo này (chưa nộp).
- Title: Support C bit-fields in Go structs with a bits:"N" field tag
- Language: go — Category: feature_request
- Trạng thái: v1 pilot (chỉ description + Dockerfile), đang rollout thử. Chưa viết test/solution.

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
