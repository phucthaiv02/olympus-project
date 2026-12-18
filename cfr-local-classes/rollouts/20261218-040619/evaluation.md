# Đánh giá rollout thử — cfr-local-classes v1 — 2026-12-18 04:11–05:03

- Model sonnet[1m], 1,8 GB RAM / 4 CPU (song song với hpy → warp → llgo v3). Agent tự kết thúc (success).
- Sequence length **440.558** (88% ngưỡng 500K), cửa sổ [370.757, 69.801], 1 compact, 228 request, 51 phút, 7,62 USD.

## 1. Agent dùng sequence length vào đâu
- Sửa từ sớm (call 4 là script round-trip). **66 lần build** CFR, 111 lần chạy (round-trip decompile → javac → java so với bản gốc; các lần round-trip sai không được `analysis.md` đếm là "test đỏ" vì chạy bằng script riêng).
- 23 file ở nhiều giai đoạn riêng của pipeline: opgraph (`Op02WithProcessedDataAndRefs`, `Op04StructuredStatement`), op2rewriters (getClass/outer-this mới), op4rewriters (`LocalClassCaptureRewriter` mới +229, `ScopeHidingVariableRewriter`, constructor rewriters), scope discovery (`LocalClassScopeDiscoverImpl` +130), types (`MethodPrototype`, `InnerClassInfoUtils`), entities/dumper (`ClassFile`, `Method`, dumper enum/interface), expressions (`ConstructorInvokation*`, `MemberFunctionInvokation`), state. Không có hook chung, không chép mẫu.
- Diễn tiến đều: đọc → sửa → build → round-trip lặp qua 6 nhóm probe (P2…P6, Q), đúng dạng "mỗi lần biên dịch lại mới lộ tầng kế tiếp" (P4).
- Cuối run tự chạy regression trên corpus test của repo (`java_8`, `java_16`, `ecj_8`): không thêm lỗi javac.
- Môi trường: sạch (các request bị chặn trong `egress.log` là của run song song — proxy dùng chung).

## 2. Có đủ sequence length không
- 440K: 250K–500K, sát ngưỡng. Con số do task tạo ra.

## 3. Quyết định
- Bảng local-rollout: 250K–500K, agent làm đúng phạm vi → Mode B nếu cần đào sâu; vì sát ngưỡng, chạy thêm một rollout cùng v1 để xem ổn định trước (đã xếp hàng 05:05).
- Hướng Mode B nếu cần: ngữ cảnh local class trong generic method với type param bị capture, local class trong static/instance initializer và lambda lồng nhau, anonymous class kế thừa local class có capture qua nhiều tầng — chỉ những ngữ cảnh mà diff này chưa phủ.
