#!/usr/bin/env bash
# Usage: ./test.sh [--output_path <junit.xml>] <base|new>
#
#   base  the existing tests of the packages that parse and highlight injected
#         languages (root package, engine, query, roottest suites).
#   new   the injection range tests in roottest/injection.
set -uo pipefail

OUTPUT_PATH="results.xml"
if [ "${1:-}" = "--output_path" ]; then
  OUTPUT_PATH="$2"
  shift 2
fi
case "$OUTPUT_PATH" in
  /*) ;;
  *) OUTPUT_PATH="$PWD/$OUTPUT_PATH" ;;
esac
MODE="${1:-new}"

cd "$(dirname "${BASH_SOURCE[0]}")"

export GOFLAGS=-buildvcs=false
export GOTOOLCHAIN=local
export GOPROXY=off
# Use the build cache warmed in the image when it is writable, otherwise a
# private one.
if [ ! -w "$(go env GOCACHE 2>/dev/null)" ]; then
  export GOCACHE="$(mktemp -d)"
fi

TEST_LOG="$(mktemp)"

case "$MODE" in
  base)
    # Two reuse-statistics tests in roottest/parse fail on the clean checkout,
    # and the corpus-wide incremental invariant gates of the engine need more
    # memory than a small container has; leave them out.
    go test -v -count=1 -p 1 -timeout 40m \
      -skip '^(TestRustLineCommentTextEditUsesInvariantReuse|TestReleaseTokenInvariantFallbackLongestMatch|TestIncrementalInvariantGate[A-Za-z]+)$' \
      . ./internal/engine ./internal/query \
      ./roottest/highlight ./roottest/parse ./roottest/query \
      > "$TEST_LOG" 2>&1
    STATUS=$?
    ;;
  new)
    go test -v -count=1 -p 1 -timeout 20m ./roottest/injection > "$TEST_LOG" 2>&1
    STATUS=$?
    ;;
  *)
    echo "unknown mode: $MODE (expected base or new)" >&2
    exit 2
    ;;
esac

cat "$TEST_LOG"
go-junit-report -set-exit-code < "$TEST_LOG" > "$OUTPUT_PATH"
REPORT_STATUS=$?
if [ "$STATUS" -eq 0 ] && [ "$REPORT_STATUS" -ne 0 ]; then
  STATUS=$REPORT_STATUS
fi
exit "$STATUS"
