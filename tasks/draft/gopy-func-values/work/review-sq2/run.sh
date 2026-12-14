#!/bin/bash
# usage: run.sh <tag> <pkg> <script> <backend...>
tag=$1; pkg=$2; script=$3; shift 3
for be in "$@"; do
  d=/tmp/out-$tag-$pkg-$be
  echo "=== $be"
  (cd $d && BE=$be PYTHONPATH=$d timeout 300 python3 /rv2/$script 2>&1; echo "exit=$?")
done
