FROM public.ecr.aws/d3j8x8q7/olympus-base-go:latest

WORKDIR /app
COPY . .

# The base image's Go satisfies go.mod (go 1.22.0); never download another
# toolchain, and keep VCS stamping off since the image may lack .git metadata.
ENV GOTOOLCHAIN=local
ENV GOFLAGS=-buildvcs=false

# Download every module the code and its tests need, then compile the
# packages and their tests once (go vet type-checks test files too) so the
# caches are warm and the tests run offline.
RUN go mod download \
    && go build ./... \
    && go vet . ./internal/... ./grammars ./roottest/... \
    && chmod -R a+rwX "$(go env GOMODCACHE)" "$(go env GOCACHE)" /app

CMD ["/bin/bash"]
