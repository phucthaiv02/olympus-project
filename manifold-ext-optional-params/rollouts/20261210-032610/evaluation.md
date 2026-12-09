# Đánh giá local rollout — manifold-ext-optional-params (v1)

Run `rollouts/20261210-032610`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-manifold-ext-optional-params:9a11a591fd62` (ba58d8b17227).
Sequence length **187.291**, 1 cửa sổ, 0 compact, 76 request, 14 phút, $2,16. FAIL.
(Hai lần chạy trước, 03:02 và 03:21, hỏng vì Docker Desktop crash, không có request nào; không tính.)

## 1. Agent dùng sequence length vào đâu
- 76 tool call: đọc hiểu và build thử chiếm 2/3 (sửa đầu tiên ở call 50, tín hiệu EXPLORE_HEAVY); build Maven 22 lần, test 21 lần, không lần nào fail.
- Dừng vì tự cho là xong (`STOPPED_EARLY`): mọi ví dụ trong description chạy được, cả trường hợp jar biên dịch sẵn.
- Phạm vi: theo `workspace.diff`, sửa 5 file nguồn (`ExtCodeGen.java`, `ParamsProcessor.java`, `ClassSymbols.java`, `SrcClassUtil.java`, parser factory mới `ParamsParserFactory.java`), gần khớp tập file của `solution.patch`, cộng test và module middle riêng. (`analysis.md` chỉ đếm 2 file vì không thấy file mới và file sửa qua đường khác; tín hiệu NARROW là báo nhầm.) Tầng ManAttr/ExtensionTransformer mà scout dự đoán hoá ra không phải sửa — solution tham chiếu cũng chỉ 4 file.
- Đường tắt: đường xử lý tham số tùy chọn cho method thường trong ParamsProcessor được dùng lại qua stub sinh ra; chỉ cần đưa default vào stub.
- Không bị thổi lên: build Maven offline chạy ổn, egress không chặn gì.

## 2. Đủ sequence length không
Không: 37% ngưỡng, dưới mốc 250K.

## 3. Quyết định
< 250K → **Mode A**. Phạm vi thật hẹp hơn dự đoán: thay đổi gói ở tầng sinh stub (ExtCodeGen), phần còn lại tái dùng cơ chế params có sẵn. Bài học: dự đoán tầng phải sửa của scout cần đối chiếu với kích thước solution thật trước khi tốn Scope Gate.
