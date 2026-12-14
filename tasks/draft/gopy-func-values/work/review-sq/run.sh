#!/bin/bash
# usage: run.sh <pkg> <script> <backend...>
pkg=$1; script=$2; shift 2
for be in "$@"; do
  d=/tmp/out-$pkg-$be
  echo "=== $be"
  (cd $d && BE=$be PYTHONPATH=$d timeout 300 python3 /rv/$script 2>&1; echo "exit=$?")
done
