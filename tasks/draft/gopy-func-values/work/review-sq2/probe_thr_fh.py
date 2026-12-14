# 8 python threads x 3000 registrations (m.Discard(lambda)), with a faulthandler dump if it takes > 20 s.
import faulthandler, threading, os
faulthandler.dump_traceback_later(20, exit=True)
import fvr2 as m
def w():
    for i in range(3000): m.Discard(lambda x: x)
ts = [threading.Thread(target=w) for _ in range(8)]
for t in ts: t.start()
for t in ts: t.join()
print("done thr", os.environ.get("BE"), flush=True)
