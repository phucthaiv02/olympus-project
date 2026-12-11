#!/bin/bash
# run the cffi threads probe until it hangs, then SIGSEGV it to get Go's goroutine dump
d=/tmp/out-p-fvr2-cffi; cd $d
for i in $(seq 8); do
  GOTRACEBACK=all PYTHONPATH=$d python3 /rv2/probe_threads_apply.py > /tmp/hang.out 2>&1 &
  pid=$!
  for s in $(seq 15); do sleep 1; kill -0 $pid 2>/dev/null || break; done
  if kill -0 $pid 2>/dev/null; then
    echo "run $i: hung after 15s, sending SIGSEGV"; kill -SEGV $pid; sleep 2; kill -9 $pid 2>/dev/null; cat /tmp/hang.out; exit 0
  fi
  echo "run $i: exited: $(grep -E 'THREADS|SIGSEGV|Assert' /tmp/hang.out | head -2 | tr '\n' ' ')"
done
