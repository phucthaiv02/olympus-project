# Dockerfile

Viết đầy đủ ngay từ bản pilot, vì rollout thử đo trên chính môi trường này. Đổi Dockerfile thì image đổi (`_shared/task_image.sh`), và mọi kết quả verify hay rollout trước đó hết hiệu lực.

- `FROM public.ecr.aws/d3j8x8q7/olympus-base-<language>:latest`, `WORKDIR /app`, kết thúc bằng `CMD ["/bin/bash"]`.
- Không chạy test trong `RUN`; chỉ build hoặc làm ấm cache.
- Chạy offline được: làm ấm cache dependency bằng một bước build thật; tải sẵn mọi tài nguyên test cần; submodule và data nằm trong image, không fallback clone.
- Pin toolchain theo CI của repo, dependency `==` hoặc lockfile, tool phụ có version. Project Python: `pip install --no-deps -e .`.
- User thường phải ghi được mọi chỗ agent cần build lại.
- Tool phụ thuộc stack limit hay ulimit: đặt wrapper và assert lúc build (`RUN test -x <tool> && <tool> --version`).
- Repo có file CRLF: `git config --system apply.ignoreWhitespace change`.
- Lệnh không hiển nhiên (toolchain thứ hai, `chmod`, `ENV`) có comment lý do; không `ENV` thừa, tránh `chmod -R` toàn cục.
- Fixture dùng chung giữa các tiến trình test song song thì tách riêng cho từng tiến trình.
- Build sẵn phần nặng để agent làm việc được, nhưng nhớ rằng vòng thử rẻ làm run ngắn (P3).
