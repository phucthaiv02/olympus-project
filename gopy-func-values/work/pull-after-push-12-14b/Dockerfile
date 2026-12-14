FROM public.ecr.aws/d3j8x8q7/olympus-base-go:latest

WORKDIR /app
COPY . .

# gopy generates Python extension modules from Go packages. Each backend
# (GOPY_BACKEND = pybindgen (default), capi, cffi, pybind11, nanobind) needs
# its own Python package, as listed in README.md and the .github/requirements files;
# all of them are installed so every backend can be built and tested offline.
# setuptools/wheel are what `gopy build` uses to compile the extension;
# psutil is used by the memory checks in the tests.
RUN python3 -m pip install --no-cache-dir \
        pybindgen==0.22.1 cffi==2.1.1 pybind11==3.1.0 nanobind==3.1.0 \
        psutil==7.2.2 setuptools==84.2.1 wheel==0.48.0 \
    && python3 -c "import pybindgen, cffi, pybind11, nanobind, psutil, setuptools"

# gopy runs goimports on the code it generates (same version as upstream CI),
# and the tests build a throwaway module that replaces gopy with this checkout,
# so all module dependencies are downloaded now.
RUN go install golang.org/x/tools/cmd/goimports@v0.29.0 \
    && go mod download \
    && go build ./... \
    && cp "$(go env GOPATH)/bin/goimports" /usr/local/bin/goimports

# Each example is built as a throwaway module that replaces gopy with this
# checkout (see writeGoMod in main_test.go).  Building one with gopy, for a
# backend of each kind, records the checksums of its dependencies, so such
# builds also work offline, and warms the build cache.
RUN go build -o /tmp/gopy . \
    && mkdir -p /tmp/warm \
    && printf 'module dummy\n\nrequire github.com/go-python/gopy v0.0.0\nreplace github.com/go-python/gopy => /app\n' > /tmp/warm/go.mod \
    && for be in pybindgen cffi pybind11; do \
           GOFLAGS=-mod=mod GOPY_BACKEND=$be /tmp/gopy build -vm=python3 -output=/tmp/warm ./_examples/simple || exit 1; \
       done \
    && rm -rf /tmp/warm /tmp/gopy

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app \
    && chmod -R a+rwX /app "$(go env GOPATH)" "$(go env GOCACHE)"

CMD ["/bin/bash"]
