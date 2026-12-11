# Đánh giá rollout thử — jpype-generic-conversions (description v1, pilot ngắn)

- Model sonnet[1m], Claude Code 2.1.340, giới hạn 40 phút (chỉ để ước lượng tốc độ, vì gần 6:30). Sequence length **144.506**, 0 compact, 53 request, **13 phút**, 1,69 USD. Agent tự dừng (exit 0).
- **Run không hợp lệ để đo độ dài — lỗi môi trường (Dockerfile):** editable install (scikit-build-core, `editable.mode = "redirect"`) đặt `_jpype.so` trong `/usr/local/lib/python3.12/site-packages`, còn agent chạy non-root nên không ghi được (`cp: cannot create regular file '/usr/local/lib/python3.12/site-packages/_jpype.so': Permission denied`, stream.jsonl dòng 293). Agent build `.so` mới trong `build/cp312-cp312-linux_x86_64`, nạp tay để test, rồi dừng và nói "The change only takes effect once `_jpype.so` is rebuilt and reinstalled, which I couldn't do here". Vòng thử thật (rebuild + chạy JVM) bị cắt cụt nên agent dừng sớm.
- Agent làm gì trong 13 phút: run 27, edit 12, test 8 (0 lần đỏ), build 4. Diff 847 dòng thêm / 17 file: `native/common/{jp_method,jp_methoddispatch,jp_field,jp_classhints,jp_proxy}.cpp` + header, `native/python/{pyjp_classhints,pyjp_field}.cpp`, `jpype/protocol.py`, `jpype/_jgeneric.py` (mới), harness Java `test/harness/jpype/generics/Sink*.java`, `test/jpypetest/test_generics.py` (14 test).
- Đáng chú ý: agent không sửa phía Java (`TypeManager`, `JPypeProxy`) — có thể đọc kiểu generic qua reflection lúc chạy từ C++/Python (`_jgeneric.py`), tức đường ngắn hơn ideation dự đoán. Chưa biết có phủ hết proxy/kế thừa không.

## Kết luận
- Chưa kết luận được về ý tưởng. Đã sửa Dockerfile (chmod site-packages) và build lại image; cần rollout lại đủ dài.
- Dấu hiệu sớm không tốt: 0 lần test đỏ, diff gọn, agent tự đọc generic qua reflection → có thể dễ hơn ước 300–550K.
