FROM public.ecr.aws/d3j8x8q7/olympus-base-python:latest

WORKDIR /app

COPY . .

# The tests read the JSON Schema Test Suite, a git submodule of the repo. Fetch it at
# the commit the repo pins when the build context does not contain it.
RUN if [ ! -f JSON-Schema-Test-Suite/tests/draft2019-09/unevaluatedProperties.json ]; then \
        rm -rf JSON-Schema-Test-Suite \
        && git clone -q https://github.com/json-schema-org/JSON-Schema-Test-Suite.git JSON-Schema-Test-Suite \
        && git -C JSON-Schema-Test-Suite checkout -q 9fc880bfb6d8ccd093bc82431f17d13681ffae8e; \
    fi \
    && test -f JSON-Schema-Test-Suite/tests/draft2019-09/unevaluatedProperties.json

RUN pip install --no-cache-dir \
    py-cpuinfo==9.0.0 \
    pytest==9.2.0 \
    pytest-benchmark==5.3.1

RUN pip install --no-cache-dir --no-deps -e .

CMD ["/bin/bash"]
