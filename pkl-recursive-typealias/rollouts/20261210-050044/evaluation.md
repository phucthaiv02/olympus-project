# Đánh giá local rollout (pilot, trước Scope Gate) — pkl-recursive-typealias (v1)

Run `rollouts/20261210-050044`, model `sonnet[1m]`, Claude Code 2.1.340, image `olympus-task-pkl-recursive-typealias:01466721d6ff` (b53d8267f5ae).
Sequence length **78.211**, 1 cửa sổ, 0 compact, 23 request, 8 phút, $0,60. FAIL.

## 1. Agent dùng sequence length vào đâu
- 11 call đọc mã (TypeAliasNode, UnresolvedTypeNode, VmTypeAlias), rồi sửa ngay ở call 12. Không lần nào bị build đỏ kéo dài.
- Cách giải: đếm độ sâu "đang resolve type argument" trong `VmContext`, so với mốc ghi lúc alias bắt đầu evaluate (`VmTypeAlias.isLegalRecursion`). Ý tưởng một bước, cùng 5 file nguồn như solution tham chiếu. Phần còn lại là snippet test tự viết.
- Dừng vì tự cho là xong (STOPPED_EARLY); chạy full `pkl-core` test một lần là xanh.
- Không bị thổi lên: Gradle offline chạy được trong image, egress không chặn gì.

## 2. Đủ sequence length không
Không: 16% ngưỡng, xa mốc 250K.

## 3. Quyết định
< 250K → **Mode A**. Không chạy Scope Gate (tiết kiệm 4 token; Plagiarism Review đã báo similar_idea 0.847).
Bài học: "lỗi kiểm chu trình" trong một evaluator Truffle chỉ là một điểm quyết định (cho/không cho tham chiếu vòng); các tầng VmType/AliasType mà solution đụng tới không bị test ép, đúng như builder đã cảnh báo.
