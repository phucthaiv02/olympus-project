# Interpreter exit with live kept callables. mode: kept | background | finalizer
import sys, os
import fvprobe as m
mode = sys.argv[1]
class C:
    def __call__(self, x): return x
if mode == "kept":
    for i in range(50): m.Keep(C())
    m.Apply(lambda x: x, 1)
elif mode == "background":
    m.Keep(C())
    m.StartBackground()
    import time; time.sleep(0.05)
elif mode == "finalizer":
    for i in range(500): m.Keep(C())
    m.DropKept()
    m.GC()  # finalizers queued; they race with interpreter shutdown
print("end", mode, flush=True)
