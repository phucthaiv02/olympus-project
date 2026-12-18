FROM public.ecr.aws/d3j8x8q7/olympus-base-go:latest

WORKDIR /app
COPY . .

ENV GOTOOLCHAIN=local
ENV GOFLAGS=-buildvcs=false
ENV CGO_ENABLED=1

# The generated bindings are cgo packages, so building and running them needs
# a C compiler. The base image ships gcc (Debian 12); the build fails early if
# it is ever missing.
RUN gcc --version | head -1

# Module dependencies of c-for-go (modernc.org/cc/v4 and friends), downloaded
# here so the tool and its tests build offline.
RUN go mod download && go build ./... && go vet ./translator >/dev/null

# Install the c-for-go command from the checkout (what `go install` does in
# the README), so `c-for-go` is on PATH.
RUN go install . && command -v c-for-go

# Warm the build cache for cgo (runtime/cgo and the C toolchain probes), so the
# first generated package builds as fast as later ones.
RUN mkdir -p /tmp/cgowarm && cd /tmp/cgowarm \
    && printf 'module cgowarm\n\ngo 1.17\n' > go.mod \
    && printf 'package main\n\n// #include <stdlib.h>\nimport "C"\n\nfunc main() { C.free(nil) }\n' > main.go \
    && go build -o /dev/null . && cd / && rm -rf /tmp/cgowarm

RUN GOBIN=/usr/local/bin go install github.com/jstemmer/go-junit-report/v2@v2.1.0

CMD ["/bin/bash"]
