FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app
COPY . .

# PyJNIus is a Cython extension (jnius/jnius.pyx includes every jnius/*.pxi)
# talking to the JVM through JNI. Building it needs a JDK (setup.py also
# compiles the org.jnius helper classes with javac) and the test suite needs the
# Java test classes compiled by ant (build.xml, target "all").
RUN apt-get update \
    && apt-get install -y --no-install-recommends openjdk-17-jdk-headless ant \
    && rm -rf /var/lib/apt/lists/*
ENV JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64

# Build requirements (pyproject.toml) and the offline test requirements
# (extras dev/ci without the coverage upload tools).
RUN python3 -m pip install --no-cache-dir \
        "setuptools>=58.0.0" wheel "Cython>=3.1.2,<3.4" pytest pytest-rerunfailures

# Same steps as the upstream Makefile (`make`): ant all builds build/classes and
# build/test-classes, build_ext --inplace compiles jnius/jnius.pyx into
# jnius/jnius.*.so next to the sources. After a change to jnius/*.pyx, *.pxi or
# jnius/src/**/*.java, `make` (or the same two commands) rebuilds everything.
RUN ant all && python3 setup.py build_ext --inplace

# The tests run from tests/ with the repo on PYTHONPATH and the compiled Java
# classes on CLASSPATH, as upstream CI does (`make tests`).
ENV PYTHONPATH=/app
ENV CLASSPATH=/app/build/test-classes:/app/build/classes

# Smoke test: one test module.
RUN cd tests && python3 -m pytest -q -x -p no:cacheprovider test_simple.py

# The tests (and the agent) may run as a non-root user: everything the rebuild
# writes (jnius/*.so, jnius/*.c, build/, jnius/src/**/*.class) lives under /app.
RUN git config --system --add safe.directory /app && chmod -R a+rwX /app

CMD ["/bin/bash"]
