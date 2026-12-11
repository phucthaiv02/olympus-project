# 8 python threads x 3000 synchronous callbacks (fvbase.Apply), faulthandler dump if > 20 s. Runs on base and patched.
import faulthandler, threading, os
faulthandler.dump_traceback_later(20, exit=True)
import fvbase as m
def w():
    for i in range(3000): m.Apply(lambda x: x, i)
ts = [threading.Thread(target=w) for _ in range(8)]
for t in ts: t.start()
for t in ts: t.join()
print("done thr", os.environ.get("BE"), flush=True)
