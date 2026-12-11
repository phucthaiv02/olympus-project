# Python threads registering callables at the same time (go.func_handle's id counter).
import os, sys, threading, collections
import fvr2 as m, go
BE = os.environ.get("BE")
sys.setswitchinterval(1e-6)
kinds = collections.Counter(); ex = []
def worker(tid, n):
    for i in range(n):
        tag = tid * 1000000 + i
        f = (lambda t: (lambda x: t))(tag)
        g = m.Identity(f)
        if g is f:
            kinds["same"] += 1
        elif g is None:
            kinds["None"] += 1
        elif callable(g):
            try:
                kinds["other callable (tag %s)" % ("other thread" if g(0) // 1000000 != tid else "same thread")] += 1
            except Exception as e:
                kinds["callable raising"] += 1
        else:
            kinds[type(g).__name__] += 1
ths = [threading.Thread(target=worker, args=(t, 2000)) for t in range(8)]
for t in ths: t.start()
for t in ths: t.join()
print("IDRACE %s %s" % (BE, dict(kinds)), flush=True)
