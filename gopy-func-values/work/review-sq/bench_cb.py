# Per-call cost of passing a callable (Sum(1, f)) and per-invocation cost (Sum(N, f)).
import os, time, callbacks as cb
tag = os.environ.get("TAG")
f = lambda i: i
def t(fn, n):
    best = 1e9
    for _ in range(5):
        s = time.perf_counter(); fn(); best = min(best, time.perf_counter() - s)
    return best / n * 1e6
reg = t(lambda: [cb.Sum(1, f) for _ in range(5000)], 5000)
inv = t(lambda: cb.Sum(50000, f), 50000)
plain = t(lambda: [cb.Apply(1.0, f) for _ in range(5000)], 5000)
print("%-22s pass-callable+1call=%.2fus  per-invocation=%.3fus" % (tag, reg, inv), flush=True)
