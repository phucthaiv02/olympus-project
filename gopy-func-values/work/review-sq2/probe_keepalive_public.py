# A kept Python callable that Go drops while a call of it is already under way.
# Go: g := kept2; kept2 = nil; go func(){ sleep 50ms; res <- g(5) }().
# The generated closure does runtime.KeepAlive(ref) *before* calling the callable, so
# while that call waits for the GIL nothing keeps ref alive: its finalizer may run and
# python may drop the callable before the call reaches it.
# Expected (as in Go): FireResult() == 6, every round.
import os, sys, gc, time
import fvr2 as m, go
BE = os.environ.get("BE")
rounds = int(sys.argv[1]) if len(sys.argv) > 1 else 20
sys.setswitchinterval(30)   # the main thread keeps the GIL while it runs pure python
m.StartChurn()              # Go GC every ms, independent of python
bad = 0
for r in range(rounds):
    m.Keep2(lambda x: x + 1)    # only go._py_funcs refers to this lambda
    m.Fire(5)                   # goroutine: sleep 50ms, then call it (blocks on the GIL)
    t0 = time.time()
    while time.time() - t0 < 0.3:   # hold the GIL: Go GC runs, finalizer reports the id
        pass
    m.Discard(lambda x: x)          # public API: registering any callable drains released ids
    junk = [object() for _ in range(10000)]; gc.collect()
    v = m.FireResult()              # releases the GIL: the goroutine's call proceeds
    if v != 6:
        bad += 1
        print("round", r, "FireResult =", v, flush=True)
print("KEEPALIVE %s bad=%d/%d" % (BE, bad, rounds), flush=True)
