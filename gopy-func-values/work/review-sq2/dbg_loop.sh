#!/bin/bash
be=$1; d=/tmp/out-p-fvdbg-$be; cd $d
for i in $(seq 15); do
  PYTHONPATH=$d timeout 60 python3 /rv2/probe_dbg.py > /tmp/dbg.out 2>&1; rc=$?
  if [ $rc -eq 3 ]; then echo "run $i: watchdog fired (hang)"; cat /tmp/dbg.out; exit 0; fi
  echo "run $i: rc=$rc $(grep -E '^done|SIGSEGV|Assert' /tmp/dbg.out | head -1)"
done
