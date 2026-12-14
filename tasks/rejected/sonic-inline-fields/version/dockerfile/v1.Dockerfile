FROM public.ecr.aws/d3j8x8q7/olympus-base-go:latest

WORKDIR /app
COPY . .

# Sonic supports Go 1.26 (internal/rt/gotype_go126.go, loader/funcdata_go126.go);
# the base image's Go 1.26 is used as is. The workspace (go.work) holds the root
# module plus compatibility/, external_jsonlib_test/, fuzz/, generic_test/,
# issue_test/ and loader/: their dependencies are downloaded now so builds and
# tests run offline.
RUN go mod download \
    && for m in loader compatibility external_jsonlib_test fuzz generic_test issue_test; do \
         (cd "$m" && go mod download) || exit 1; \
       done

# Compile every package and test binary once (no test is run), which checks the
# toolchain and warms the build cache for the default, optdec and VM paths.
RUN go build ./... \
    && go test -count=1 -run "^$" ./... > /dev/null

# encoding/json in Go 1.26 accepts `json:",inline"` when built with
# GOEXPERIMENT=jsonv2; nothing to install for it, this only checks it builds.
RUN printf 'package main\nimport "encoding/json"\nfunc main() { _, _ = json.Marshal(struct{ M map[string]int `json:",inline"` }{}) }\n' > /tmp/v2.go \
    && GOEXPERIMENT=jsonv2 go run /tmp/v2.go && rm /tmp/v2.go

# The tests may run as a non-root user.
RUN git config --system --add safe.directory /app \
    && chmod -R a+rwX /app "$(go env GOPATH)" "$(go env GOCACHE)"

CMD ["/bin/bash"]
