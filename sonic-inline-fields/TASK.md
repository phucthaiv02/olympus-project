# Task: Support inline catch-all fields (json:",inline") in sonic (bytedance/sonic)

- Repo: https://github.com/bytedance/sonic (Apache-2.0, Go, 9673 stars, commit cuối 2026-12-04, `repo_check.sh` OK 2026-12-11)
- Commit: c5d26496badb26bed65fb8cfefe9972cbeb06dc4 (2026-12-04)
- Issue URL: (không có; `ISSUE.md` viết local)
- Slot lúc chọn: all_used 2/50, mine 0/12, kiểm 2026-12-10
- Title: Support inline catch-all fields (json:",inline") in sonic
- Language: go — Category: feature_request
- Trạng thái: v1 pilot (description + Dockerfile). Chưa viết test/solution.

## Oracle (đã kiểm)
Go 1.26.10 trong `olympus-base-go`, `GOEXPERIMENT=jsonv2`: `encoding/json` (v1 facade) Unmarshal `{"id":1,"x":[1, 2],"Name":"a","y":null}` vào struct `{ID id; Name name,omitempty; Extra map[string]jsontext.Value inline}` → `Name:a` (khớp không phân biệt hoa thường), `Extra={x,y}`, không lỗi; v2 thì báo duplicate và không khớp "Name". Marshal ra `{"id":1,"a":2,"b":1}`. Script: scratchpad `jsonv2/main.go` (tạm). Vậy oracle là v1 facade dưới jsonv2, khớp ConfigStd.

## Description
`description_vi.md` → gtx → sửa tay `description.md` (~250 từ). Sửa tay: câu mở gtx "Add sonic tag … of the struct" → "Add support in sonic for the … tag on struct fields"; "unmarshal … for `ID` equals 1" → "unmarshaling … gives `ID` equal to 1"; "(not case sensitive)" → "(including case-insensitive matching)" (gtx đổi nghĩa); "result must be true" → "results must be correct"; "stream `Config`, `Encoder`" → "the `Config` values, the streaming `Encoder` and `Decoder`"; "is the same" → "must be the same"; "pipelines" → "processing paths"; bỏ zero-width space.

## Cổng — chi tiết ở `ideation-report.md`
| # | Kết quả | Ghi chú |
|---|---|---|
| G1 | PASS | không có mẫu unknown-member capture; chỉ giữ map/RawMessage (inline struct ≈ embedded → bỏ) |
| G2 | RISK thấp | v2 cài bằng reflect, không port vào IR/asm được |
| G3 | PASS | ~13 từ khoá PR/issue, branch upstream, 11 fork: không |
| G6/G13 | PASS | resolver, encoder IR + x86 JIT + VM, jitdec compiler + asm, optdec, Pretouch ×3, stream |
| G9 | RISK | đường tắt Go helper bằng reflect (như `_OP_unmarshal`) né asm |
| G10 | PASS (dự đoán) | key escape/CopyString, write barrier, dấu phẩy khi omitempty, case-insensitive 2 nhánh, optdec Path[0], Pretouch thiếu kiểu |
| G14 | RISK | 15–40 s/vòng × 3 cấu hình env |
| G15 | PASS | encoding/json + GOEXPERIMENT=jsonv2 trong GOROOT; repo có `compatibility/jsonv2_test.go` |

## Rủi ro
- Ước lượng 200K–550K, trung vị ~300K (subagent). Nếu < 250K → bỏ repo sonic.
