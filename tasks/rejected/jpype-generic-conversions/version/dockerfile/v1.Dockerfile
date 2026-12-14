FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app
COPY . .

# JPype builds a C++ extension (_jpype, scikit-build-core + CMake) and a Java
# jar (org.jpype.jar, ant, built by CMake when a JDK is present); the tests
# need a JDK and the test harness classes (ant -f test/build.xml).
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        openjdk-17-jdk-headless ant cmake ninja-build g++ \
    && rm -rf /var/lib/apt/lists/*
ENV JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64

# Build tools and the test requirements that run offline (test-requirements.txt
# without the packaging/coverage tools).
RUN python3 -m pip install --no-cache-dir \
        "scikit-build-core>=0.9" packaging pytest pytest-xdist numpy typing_extensions

# Editable install (pyproject.toml: editable.mode = "redirect", build dir
# build/<wheel tag>); after a change to native/ the same command rebuilds the
# extension and the jar.
RUN python3 -m pip install --no-cache-dir --no-build-isolation -e . \
    && ant -f test/build.xml \
    && cd test && python3 -c "import jpype; jpype.startJVM(); print(jpype.java.lang.String('ok'))"

# Smoke test: one test module, run from test/ as upstream CI does.
RUN cd test && python3 -m pytest -q -x -p no:randomly jpypetest/test_jstring.py

# The tests (and the agent) may run as a non-root user. The editable install
# (redirect mode) keeps _jpype*.so and the jar in site-packages, so a rebuild
# with pip install -e . must be able to write there too.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app \
    && chmod -R a+rwX "$(python3 -c 'import sysconfig; print(sysconfig.get_paths()["purelib"])')"

CMD ["/bin/bash"]
