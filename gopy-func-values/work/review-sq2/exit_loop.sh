#!/bin/bash
# usage: exit_loop.sh <backend> <n>
be=$1; n=$2; d=/tmp/out-p-fvr2-$be
cd $d
for mode in ${MODES:-idle bg fin gofn thr}; do
  bad=0; codes=""
  for i in $(seq $n); do
    out=$(PYTHONPATH=$d timeout 60 python3 /rv2/probe_exit.py $mode 2>&1); rc=$?
    if [ $rc -ne 0 ] || ! echo "$out" | grep -q "^done"; then bad=$((bad+1)); codes="$codes $rc"; last="$out"; fi
  done
  echo "EXIT $be $mode bad=$bad/$n codes:$codes"
  [ $bad -gt 0 ] && echo "$last" | grep -v "^\s" | head -4
done
