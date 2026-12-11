# Many goroutines call a kept python callable; no python threads.
import os, sys
import fvprobe as m
be = os.environ.get("BE")
m.DropKept()
cnt = [0]
def f(x):
    cnt[0] += 1
    return x
m.Keep(f)
for rep in range(int(sys.argv[1]) if len(sys.argv) > 1 else 20):
    tot = m.CallKeptConcurrent(16, 200)
    assert tot == 16 * 200, tot
print("CONC OK", be, cnt[0], flush=True)
