# Đánh giá local rollout — codechecker-report-fixits (v1)

Run `rollouts/20261210-020406`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-codechecker-report-fixits:335dd22565f2` (eb94afad0de6).
Sequence length **87.094**, 1 cửa sổ, 0 compact, 30 request, 4 phút, $0,74. FAIL.

## 1. Agent dùng sequence length vào đâu
- 31 tool call: vài lệnh khám phá, sửa từ call 10 (32%), rồi build/test ngắn. Gần như không đọc code (2 read).
- Dừng vì tự cho là xong (`STOPPED_EARLY`), dù chính agent thừa nhận chỉ thử trên plist tổng hợp và không chạy được qua CLI đầy đủ.
- Phạm vi: 5 file nguồn (report model, plist parser, plaintext output, tidy YAML parser, `cli/fixit.py`) + docs + 2 fixture, gần đúng tập file của `solution.patch`. Agent phủ đủ các nhóm yêu cầu, chỉ làm nhanh và kiểm ít.
- Đường tắt: plumbing notes có sẵn trong model và plist writer là mẫu gần như chép được cho fix-it.
- Môi trường: agent thấy 65 test report-converter fail "with or without my change" vì generator name là `CodeChecker` thay vì `report-converter`; có thể do cách chạy test của agent (REPO_ROOT), không phải lỗi image (verify base PASS 273 test). Không làm con số bị thổi lên.

## 2. Đủ sequence length không
Không: 17% ngưỡng.

## 3. Quyết định
< 250K → **Mode A**. Phạm vi kiến trúc trên giấy là 5–7 file, nhưng mỗi tầng chỉ cần vài dòng theo mẫu notes có sẵn; agent làm hết trong 4 phút.
