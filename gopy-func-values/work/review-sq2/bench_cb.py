import os, time
import fvbase as m
BE = os.environ.get("BE")
f = lambda i: i
def best(fn, n, reps=5):
    b = 1e9
    for _ in range(reps):
        t0 = time.perf_counter(); fn(n); b = min(b, (time.perf_counter() - t0) / n)
    return b * 1e6
def pass_cb(n):
    for i in range(n): m.Apply(f, i)
def invoke(n):
    m.Sum(f, n)
def plain(n):
    for i in range(n): m.Plain(i)
print("BENCH %-10s pass+1call=%.2fus  per-invocation=%.3fus  plain=%.3fus" % (BE, best(pass_cb, 20000), best(invoke, 200000), best(plain, 200000)), flush=True)
