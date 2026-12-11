# Task: Convert Python values using the declared generic type arguments (jpype-project/jpype)

- Repo: https://github.com/jpype-project/jpype (Apache-2.0, Python, 1299 stars, commit cuối 2026-12-05, `repo_check.sh` OK 2026-12-11)
- Commit: 95ba5d3c6d263186b91a70888995e460c19526a7 (2026-12-05)
- Issue URL: (không có; `ISSUE.md` viết local)
- Slot lúc chọn: all_used 0/50, mine 0/12, kiểm 2026-12-10
- Title: Convert Python values using the declared generic type arguments of Java parameters, fields and functional interfaces
- Language: python — Category: feature_request
- Trạng thái: v1 pilot dự phòng (description + Dockerfile). Chưa viết test/solution.

## Description
gtx làm mất `Function<Integer, Integer>`, nửa sau câu đầu, và tách sai câu `@JImplements` ("…in classes. Python implements…") → dịch tay lại; "Nested styles" → "Nested types"; "inherits from … using `Integer`" → "inherited from … uses `Integer`"; "Wildcard uses its bounds" → "A wildcard uses its bound"; "undefined" → "cannot be determined"; bỏ zero-width space.

## Cổng — chi tiết ở `ideation-report.md`
| # | Kết quả | Ghi chú |
|---|---|---|
| G1/G2/G9 | PASS | không có `getGeneric*` trong repo; Py4J/pyjnius không làm; giải biến kiểu qua cây kế thừa phải tự viết |
| G3 | RISK | PR #835 và #1437 (`.typed()`) bị maintainer đóng (type erasure) — khác hướng nhưng có thể bị coi là đã từ chối "generic support"; PR #1563 open chạm đường trả về proxy |
| G6/G13 | PASS | Java (TypeManager, JPypeProxy) + C++ (typefactory, method, field, proxy, functional, classhints) + Python (protocol.py, _jcustomizer) ; ~8 ngữ cảnh |
| G10 | PASS (dự đoán) | getGenericReturnType trong proxy ra TypeVariable; giải biến kiểu chỉ theo class khai báo; lệch chỉ số self; cache overload; lồng nhau; wildcard bound; JNI lệch chữ ký |
| G14 | PASS (chưa đo) | ant + rebuild C++ + JVM: ~1–2 phút/vòng |
| G15 | PASS | ngữ nghĩa Java (JDK trong image, test compile Java lúc chạy bằng javax.tools) |

## Rủi ro
- "maintainer từ chối" (#1437) → Scope Gate có thể drop.
- ~95 PR open đang sửa vùng overload/conversion → xung đột.
