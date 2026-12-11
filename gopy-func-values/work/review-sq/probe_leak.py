# Leak checks: handles, python registry, Go heap objects, RSS, across loops.
import os, gc, sys, resource
import fvprobe as m
import go
import importlib
low = importlib.import_module("_fvprobe")
be = os.environ.get("BE")
def rss():
    return resource.getrusage(resource.RUSAGE_SELF).ru_maxrss // 1024
def snap(tag):
    m.GC(); gc.collect(); m.GC()
    # drain released ids the way a registration would
    go._func_take_released()
    print("%s %-28s handles=%d py_funcs=%d heapobj=%d maxrssMB=%d" % (be, tag, low.NumHandles(), len(go._py_funcs), m.HeapObjects(), rss()), flush=True)
N = int(sys.argv[1]) if len(sys.argv) > 1 else 20000
snap("start")
for i in range(N):
    m.Adder(i)(1)
snap("after %d Go->py funcs" % N)
for i in range(N):
    m.Apply(lambda x: x, i)
snap("after %d py->Go args" % N)
h = m.NewHolder("x")
for i in range(N):
    h.F = lambda x: x
    h.F
snap("after %d field sets" % N)
del h
snap("holder dropped")
# failed calls: callable registered, Go never takes it
fails = 0
for i in range(2000):
    try:
        m.Apply(lambda x: x, "notint")
    except TypeError:
        fails += 1
snap("after %d failed calls" % fails)
