# Only synchronous callbacks: 4 python threads each call Apply(lambda, i) (Go calls the lambda before returning).
# Nothing is kept by Go.  Equivalent Go program: always fine.
import os, sys, threading, faulthandler
faulthandler.dump_traceback_later(20, exit=True)
import fvr2 as m
BE = os.environ.get("BE")
out = []
def w():
    s = 0
    for i in range(20000):
        s += m.Apply(lambda x: x * 2, i)
    out.append(s)
ts = [threading.Thread(target=w) for _ in range(4)]
for t in ts: t.start()
for t in ts: t.join()
print("THREADS-APPLY %s ok=%s" % (BE, out == [sum(2 * i for i in range(20000))] * 4), flush=True)
