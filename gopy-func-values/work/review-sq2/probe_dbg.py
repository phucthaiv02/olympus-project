import threading, os, sys
import fvdbg as m
m.Watchdog(15)
def w():
    for i in range(3000): m.Apply(lambda x: x, i) if os.environ.get("MODE") != "disc" else None
ts = [threading.Thread(target=w) for _ in range(8)]
for t in ts: t.start()
for t in ts: t.join()
print("done", os.environ.get("BE"), flush=True)
os._exit(0)
