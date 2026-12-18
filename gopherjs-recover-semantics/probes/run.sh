#!/bin/bash
cd /probes
for d in "$@"; do
  echo "===== $d"
  (cd $d && go run main.go > /tmp/$d.gc 2>&1; echo "exit $?" >> /tmp/$d.gc)
  (cd $d && timeout 300 gopherjs run main.go > /tmp/$d.js 2>&1; echo "exit $?" >> /tmp/$d.js)
  diff /tmp/$d.gc /tmp/$d.js && echo SAME
done
