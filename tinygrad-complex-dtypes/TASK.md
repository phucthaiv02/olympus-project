# Task: Support complex64 and complex128 dtypes on CPU (tinygrad/tinygrad)

- Repo: https://github.com/tinygrad/tinygrad (MIT, Python, 34191 stars, commit cuối 2026-12-10, `repo_check.sh` OK 2026-12-11)
- Commit: 03cd363ce54c5daeb62508feae8bd6a79bd9d671 (2026-12-10)
- Issue URL: (không có; `ISSUE.md` viết local; repo tắt Issues)
- Slot lúc chọn: all_used 2/50, mine 0/12, kiểm 2026-12-10
- Title: Support complex64 and complex128 dtypes on CPU
- Language: python — Category: feature_request
- Trạng thái: v1 pilot (description + Dockerfile). Chưa viết test/solution.

## Description
`description_vi.md` → gtx (`desc-vi/description.gtx-raw.md`) → sửa tay `description.md`. gtx làm mất nguyên một đoạn giữa đoạn 2 (từ "`imag` (trả về …" đến "… mọi movement op") và câu `TypeError` mất động từ → dịch tay lại từ tiếng Việt; "run on CPU with default renderer" → "running on the CPU with the default renderer"; "change sign" → "negation"; "The result must be true" → "Results must be correct"; "Compare the order" → "Ordering comparisons … raise"; "complex number with integer … for complex64" → "a complex dtype with … gives complex64"; "Scalar Python complex numbers do not increase tensor precision" → "A Python complex scalar does not raise the precision of a tensor".

Quyết định phạm vi (pilot): complex64 + complex128; bỏ `log` và `cumsum` ngay từ đầu (subagent đề xuất bỏ nếu quá khó; giữ phạm vi hành vi ≤ 15 mệnh đề); chỉ CPU + renderer mặc định (Clang). Promotion: lattice tinygrad (không theo NEP 50 của NumPy 2) — nêu trong description.

## Cổng — chi tiết ở `ideation-report.md` (subagent, 2026-12-11)
| # | Kết quả | Ghi chú |
|---|---|---|
| G1 | PASS có điều kiện | không có dtype phức; khung tách dtype (`codegen/decomp/dtype.py`, long→2 int) chỉ chép được phần codegen |
| G2 | PASS | Smith/hypot là kiến thức chuẩn, không phải code để chép |
| G3 | PASS | gh search PR "complex", "complex64", "complex128", "cfloat", "imag": không; Discussions #11971 không bác; bounty sheet không có |
| G4 | RISK thấp | 2/50 |
| G6/G13 | PASS | ~10 hệ con: dtype/promotion, weak scalar, python_alu/truncate, vmin/vmax symbolic, tensor I/O (struct/memoryview), mixin ops, codegen decomp, vector hoá/upcast, renderer C |
| G9 | PASS | clang `_Complex` chỉ lo số học trong kernel |
| G10 | PASS (dự đoán) | chia/abs tràn, ext_vector_type `_Complex` khi upcast, hằng `1j` render sai, struct 'F' thiếu trên 3.12, nhánh cắt sqrt, vmin/vmax gập sai |
| G14 | RISK cao | không có bước build, probe 1–5 s (như brython) |
| G15 | PASS | NumPy |
| G8 | RISK | repo rất nổi tiếng; dtype.py:185 "we don't support complex type" có thể bị đọc là cố ý |

## Rủi ro
- P3 yếu → có thể dừng quanh 250K như brython; ước 350–650K (subagent).
- Giới hạn dòng code của upstream (26.500, hiện 25.802): không ảnh hưởng test ẩn; không nhắc trong description.
