#!/bin/sh
# Print compiler panics with their stacks (dev container only, not in the patches).
docker exec cunion-dev bash -c 'cd /src && for f in internal/build/package_build.go internal/build/test_dag.go; do sed -i "s|if value := recover(); value != nil {|if value := recover(); value != nil { os.Stderr.Write(debug.Stack())|" $f; grep -q "runtime/debug" $f || sed -i "0,/^import (/s//import (\n\t\"runtime\/debug\"/" $f; grep -q "\"os\"" $f || sed -i "0,/^import (/s//import (\n\t\"os\"/" $f; done'
