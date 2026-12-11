import os, sys, threading, time
import fvr2 as m, go
BE = os.environ.get("BE")
sys.setswitchinterval(1e-6)
errs = []
def reg_worker(tid, n):
    for i in range(n):
        tag = tid * 1000000 + i
        f = (lambda t: (lambda x: t))(tag)
        try:
            if m.Identity(f) is not f:
                errs.append(("identity", tid, i))
            r = m.Apply(f, 0)
            if r != tag:
                errs.append(("apply", tid, i, r))
        except Exception as e:
            errs.append(("exc", tid, i, repr(e)))
ths = [threading.Thread(target=reg_worker, args=(t, 3000)) for t in range(8)]
t0 = time.time()
for t in ths: t.start()
for t in ths: t.join()
print("REG-RACE %s errors=%d %s (%.1fs)" % (BE, len(errs), errs[:3], time.time() - t0), flush=True)

# goroutines calling a kept callable while python threads call Go
sys.setswitchinterval(0.005)
m.Keep(lambda x: x + 1)
tot = []
def go_worker():
    tot.append(m.CallKeptMany(8, 250))
def py_worker():
    s = 0
    for i in range(2000):
        s += m.Apply(lambda x: x * 2, i) + m.Plain(i)
    tot.append(("py", s))
ths = [threading.Thread(target=go_worker) for _ in range(4)] + [threading.Thread(target=py_worker) for _ in range(4)]
for t in ths: t.start()
for t in ths: t.join()
gos = [x for x in tot if not isinstance(x, tuple)]
pys = [x for x in tot if isinstance(x, tuple)]
exp_py = sum(3 * i + 1 for i in range(2000))
print("CONC %s go=%s (want 4x4000) py_ok=%s" % (BE, gos, all(p[1] == exp_py for p in pys) and len(pys) == 4), flush=True)
