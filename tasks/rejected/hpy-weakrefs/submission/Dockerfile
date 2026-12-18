FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app
COPY . .

# HPy is a C API for Python extensions: the hpy.universal module and the HPy
# runtime are C, and every test compiles small C extensions at run time
# (test/support.py, make_module) for the cpython, universal, debug and trace
# ABIs, so gcc and the Python headers are needed when the tests run.
RUN apt-get update \
    && apt-get install -y --no-install-recommends gcc g++ make \
    && rm -rf /var/lib/apt/lists/*

# Build tools (as upstream CI), the autogen requirements (python3 -m
# hpy.tools.autogen . regenerates the ctx/trampoline/debug/trace files from
# hpy/tools/autogen/public_api.h) and the test requirements; nothing is
# downloaded when the tests run.
RUN python3 -m pip install --no-cache-dir \
        "setuptools>=64" "setuptools-scm[toml]>=6.0" wheel \
        pycparser==2.21 attrs py packaging \
        pytest pytest-xdist filelock

# The shallow clone has no tags, so setuptools-scm is given the version.
ENV SETUPTOOLS_SCM_PRETEND_VERSION=0.9.0

# Editable install, then the in-place build that upstream's Makefile does
# (`make` = setup.py build_clib -f build_ext -if): hpy/universal*.so and
# hpy/debug, hpy/trace live in the source tree. After a change to the C
# sources, `make` (and `make autogen` after a change to public_api.h) rebuilds.
RUN python3 -m pip install --no-cache-dir --no-build-isolation -e . \
    && make \
    && python3 -c "import hpy.universal, hpy.debug, hpy.trace; print('hpy ok')"

# Smoke test: one test module over every ABI, run from the repo root as CI does;
# autogen must reproduce the committed generated files.
RUN python3 -m pytest -q -x test/test_00_basic.py -k "test_noop_function or test_self_is_module" \
    && python3 -m hpy.tools.autogen . && git diff --exit-code --stat

# The tests (and the agent) may run as a non-root user: the in-place build
# writes into /app (hpy/*.so, build/), autogen rewrites files under hpy/, and
# the editable install keeps its finder in site-packages.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app \
    && chmod -R a+rwX "$(python3 -c 'import sysconfig; print(sysconfig.get_paths()["purelib"])')"

CMD ["/bin/bash"]
