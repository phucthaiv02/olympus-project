# Single python thread: a Go function returns the Python callable it was given, while the Go GC runs.
# Go: func Identity(f IntFn) IntFn { return f }.  Expected: Identity(f) is f, always.
import os, collections
import fvr2 as m, go
BE = os.environ.get("BE")
m.StartChurn()   # runtime.GC() every ms in a goroutine
k = collections.Counter()
for i in range(20000):
    f = (lambda t: (lambda x: t))(i)
    g = m.Identity(f)
    k["same" if g is f else ("None" if g is None else "other")] += 1
print("IDENTITY-GC %s %s" % (BE, dict(k)), flush=True)
