FROM public.ecr.aws/d3j8x8q7/olympus-base-go:latest

WORKDIR /app
COPY . .

# gopy generates Python extension modules from Go packages. Each backend
# (GOPY_BACKEND = pybindgen (default), capi, cffi, pybind11, nanobind) needs
# its own Python package, as listed in README.md and .github/requirements-*.txt;
# all of them are installed so every backend can be built and tested offline.
# setuptools/wheel are what `gopy build` uses to compile the extension;
# psutil is used by the memory checks in the tests.
RUN python3 -m pip install --no-cache-dir \
        pybindgen cffi pybind11 nanobind psutil setuptools wheel \
    && python3 -c "import pybindgen, cffi, pybind11, nanobind, psutil, setuptools"

# gopy runs goimports on the code it generates (same version as upstream CI),
# and the tests build a throwaway module that replaces gopy with this checkout,
# so all module dependencies are downloaded now.
RUN go install golang.org/x/tools/cmd/goimports@v0.29.0 \
    && go mod download \
    && go build ./... \
    && cp "$(go env GOPATH)/bin/goimports" /usr/local/bin/goimports

# Smoke test: build and import one example with the default backend and with
# cffi (also warms the Go build cache). Runs as root here; the cache is opened
# to every user afterwards.
RUN go test -count=1 -run 'TestBindSimple$' . \
    && GOPY_BACKEND=cffi go test -count=1 -run 'TestBindSimple$' .

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app \
    && chmod -R a+rwX /app "$(go env GOPATH)" "$(go env GOCACHE)"

CMD ["/bin/bash"]
