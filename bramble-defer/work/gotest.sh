#!/usr/bin/env bash
# usage: gotest.sh <go args...>   runs go in docker on the task clone
R=$(cygpath -w /c/Users/Tes/Desktop/ADK/olympus/bramble-defer/bramble)
MSYS_NO_PATHCONV=1 docker run --rm -v "$R":/src -v bramble-gomod:/go/pkg/mod -v bramble-gocache:/root/.cache -w /src golang:1.25 sh -c "GOTOOLCHAIN=auto GOFLAGS=-buildvcs=false go $* 2>&1 | grep -v 'go: downloading'"
