# A Go func value built with reflect.MakeFunc, returned to python right after
# Go dropped a func value made from a python callable, must come back as a Go
# func value (x+k), never as that stale python callable.
import os, sys
import fvprobe as m
be = os.environ.get("BE")
N = int(sys.argv[1]) if len(sys.argv) > 1 else 3000
bad = 0; examples = []
for i in range(N):
    m.Discard(lambda x: -999)
    g = m.GCThenReflect(5)
    try:
        r = g(1)
    except Exception as e:
        r = "EXC %s" % e
    if r != 6:
        bad += 1
        if len(examples) < 3:
            examples.append((type(g).__name__, r))
print("ADDR-REUSE %s: %d/%d wrong; examples=%r" % (be, bad, N, examples), flush=True)
