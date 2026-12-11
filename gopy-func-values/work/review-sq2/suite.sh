#!/bin/bash
export GOFLAGS=-mod=mod
cd /app
for be in pybindgen capi cffi pybind11 nanobind; do
  echo "=== $be"
  GOPY_BACKEND=$be go test -count=1 -run 'TestBindCallbacks|TestBindFuncs|TestCallbackRvalGIL' . 2>&1 | tail -15
done
echo "=== bind"
go test -count=1 ./bind/ 2>&1 | tail -15
