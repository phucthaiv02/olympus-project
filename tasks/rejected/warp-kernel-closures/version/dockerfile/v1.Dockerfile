FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app
COPY . .

# Native build tools (the base image has gcc/g++ 12; xz for the LLVM SDK archive).
RUN apt-get update \
    && apt-get install -y --no-install-recommends g++ xz-utils \
    && rm -rf /var/lib/apt/lists/*

# Warp compiles CPU kernels with an embedded Clang/LLVM (warp-clang). Its build
# links the prebuilt Clang/LLVM SDK that the project publishes for this purpose
# (deps/llvm-deps.packman.xml: release llvm-sdk-22.1.8-warp.1, same checksum).
# It is downloaded here, checksum-verified, and kept in /opt/llvm so the native
# libraries can be rebuilt offline:
#   python3 build_lib.py --no-cuda --no-use-libmathdx --llvm-path /opt/llvm
RUN curl -fsSL "https://github.com/NVIDIA/warp/releases/download/llvm-sdk-22.1.8-warp.1/clang+llvm-warp@22.1.8-linux-x86_64-gcc14-cxxabi0-warp.1.tar.xz" -o /tmp/llvm.tar.xz \
    && echo "ef200e86229a515438875193d48305e70811a126feed4fa908f89c8d6ee7e59a  /tmp/llvm.tar.xz" | sha256sum -c - \
    && mkdir -p /opt/llvm \
    && tar -C /opt/llvm -xJf /tmp/llvm.tar.xz \
    && rm /tmp/llvm.tar.xz

# Runtime dependency (numpy) and the test runner used for JUnit output. The
# project's own tests use unittest.
RUN python3 -m pip install --no-cache-dir numpy pytest

# CPU-only build of warp.so and warp-clang.so into warp/bin (no CUDA, no
# libmathdx: the container has no GPU). One job keeps peak memory low.
RUN python3 build_lib.py --no-cuda --no-use-libmathdx --llvm-path /opt/llvm -j 1 > /tmp/warp-build.log 2>&1 \
    || (tail -60 /tmp/warp-build.log; exit 1)

# The checkout is importable as `warp` from any directory.
ENV PYTHONPATH=/app

# Smoke test: compile and launch a CPU kernel, then one test module.
RUN python3 -c "import warp as wp; wp.init(); assert wp.get_device('cpu').is_cpu; print(wp.config.version)" \
    && python3 -m unittest -q warp.tests.test_func_parameter_targets

# Tests and the agent may run as a non-root user: the checkout must be writable,
# and git must accept it. The kernel cache is per user (~/.cache/warp); clear the
# one the smoke test filled.
RUN git config --system --add safe.directory /app \
    && rm -rf /root/.cache/warp \
    && chmod -R a+rwX /app

CMD ["/bin/bash"]
