# go.func_handle: "_py_func_ids[0] += 1; i = _py_func_ids[0]" is not atomic across python threads.
# Log every id passed to <id>_FromCallable while 8 threads register callables; duplicates = two callables under one id.
import os, sys, threading, collections
import fvr2 as m, go
BE = os.environ.get("BE")
log = []
orig = m.IntFn._from_callable
def logged(fn, i):
    log.append(i)
    return orig(fn, i)
m.IntFn._from_callable = staticmethod(logged)
sys.setswitchinterval(1e-6)
def worker(n):
    for i in range(n):
        m.Discard(lambda x: x)
ths = [threading.Thread(target=worker, args=(3000,)) for _ in range(8)]
for t in ths: t.start()
for t in ths: t.join()
c = collections.Counter(log)
print("IDCOUNTER %s registrations=%d duplicate ids=%d" % (BE, len(log), sum(1 for v in c.values() if v > 1)), flush=True)
