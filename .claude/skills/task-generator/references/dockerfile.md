# Viết Dockerfile

Bằng chứng: `docs/lessons/2026-12-14-*.md`, `docs/CHECKLIST.md` mục 5.

Dockerfile phải **đầy đủ ngay từ bản pilot**, vì rollout thử đo trên chính môi trường đó: thiếu toolchain hay dependency thì agent không build hoặc chạy được, và số đo sai lệch. Đổi Dockerfile thì image đổi (`_shared/task_image.sh`), nên mọi kết quả verify và rollout trước đó hết hiệu lực.

- `FROM public.ecr.aws/d3j8x8q7/olympus-base-<language>:latest`, `WORKDIR /app`, kết thúc bằng `CMD ["/bin/bash"]`.
- **Không chạy test trong `RUN`** (hard fail: xgo go-expression). Chỉ build hoặc làm ấm cache.
- **Chạy được offline**: làm ấm cache module bằng một bước build thật (G R1: bỏ smoke test thì "module lookup disabled by GOPROXY=off"); tải sẵn mọi tài nguyên test cần, nếu không thì test skip ở base; submodule và data nằm trong image, không có fallback clone qua mạng.
- **Pin**: Go và LLVM theo CI của repo; pip `==` hoặc lockfile; tool phụ pin version (go-junit-report v2.1.0). Python: `pip install --no-deps -e .`. Apt không pin hay PEP 668 chỉ WARN, chấp nhận nếu build xanh (L R2, G R1).
- **Agent non-root ghi được** mọi chỗ cần build lại (site-packages của extension C++, cache Gradle): jpype pilot không hợp lệ vì không ghi được `_jpype.so`.
- Tool phụ thuộc stack limit: wrapper trong Dockerfile (gopherjs: node với `ulimit -s unlimited`) và assert lúc build (`RUN test -x /usr/bin/node && node --version`), vì check AI có thể đoán nhầm là thiếu tool.
- Repo có file CRLF: `git config --system apply.ignoreWhitespace change`; sau khi push không mở web editor (autosave làm mất `\r`: networknt).
- Mỗi lệnh không hiển nhiên (toolchain thứ hai, `chmod`, `ENV`) có comment lý do; bỏ `ENV` không dùng; tránh `chmod -R a+rwX` toàn cục.
- Cùng repo và commit với một task accepted thì dùng lại Dockerfile đó nguyên byte (L R1).
- Vòng build của agent: build sẵn phần nặng để agent làm việc được, nhưng nhớ rằng vòng thử rẻ làm run ngắn (P3 trong `idea.md`).
- Fixture dùng chung giữa các tiến trình test song song (thư viện tĩnh) có thể gây lỗi môi trường; mỗi tiến trình dùng bản riêng (G R2).
- Repo nặng (llgo) cần rollout với `ROLLOUT_MEMORY=6g`; verify thì giới hạn `--memory` để không làm sập Docker.
