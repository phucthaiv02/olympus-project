FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app
COPY . .

# tinygrad's CPU device compiles every kernel with clang (renderer/cstyle.py
# ClangRenderer, runtime/ops_cpu.py); the base image only has gcc.
RUN apt-get update \
    && apt-get install -y --no-install-recommends clang \
    && rm -rf /var/lib/apt/lists/* \
    && clang --version | head -1

# tinygrad itself has no dependencies; the test suite's minimal extras
# (pyproject.toml [testing_minimal]) are installed, with the CPU-only build of
# torch 2.9.1 (the version pinned there) so no CUDA libraries are pulled in.
RUN python3 -m pip install --no-cache-dir \
        --extra-index-url https://download.pytorch.org/whl/cpu \
        "torch==2.9.1+cpu" numpy pytest pytest-xdist pytest-split \
        "hypothesis>=6.148.9" "z3-solver==5.1.0.0" \
    && python3 -m pip install --no-cache-dir --no-deps -e . \
    && python3 -c "import tinygrad, numpy, torch, pytest, hypothesis, z3"

# The tests run on the CPU device. Smoke test: one kernel compiled with clang,
# and the small end-to-end suite test/test_tiny.py.
ENV DEV=CPU
RUN python3 -c "from tinygrad import Tensor; r = (Tensor([1.0, 2.0]) * 3 + 1).tolist(); assert r == [4.0, 7.0], r" \
    && python3 -m pytest -q -x -p no:cacheprovider test/test_tiny.py

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app

CMD ["/bin/bash"]
