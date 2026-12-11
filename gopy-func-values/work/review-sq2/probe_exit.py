import os, sys, time
import fvr2 as m, go
mode = sys.argv[1]
if mode == "idle":
    m.Keep(lambda x: x + 1); m.CallKept(1)
elif mode == "bg":
    m.Keep(lambda x: x + 1)
    m.StartBackground(4)
    time.sleep(0.2)
elif mode == "fin":
    for i in range(5000):
        m.Discard(lambda x: x)
    m.StartChurn()
elif mode == "gofn":
    fs = [m.Mk(i) for i in range(1000)]
    m.Keep(m.Mk(1))
elif mode == "thr":
    import threading
    def w():
        for i in range(3000): m.Discard(lambda x: x)
    ts = [threading.Thread(target=w) for _ in range(8)]
    for t in ts: t.start()
    for t in ts: t.join()
print("done", mode, flush=True)
