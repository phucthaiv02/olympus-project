# One kept callable, Go drops it and GCs just before the script ends.
import sys
import fvprobe as m
m.Keep(lambda x: x)
m.CallKeptLater(1)
m.DropKept()
m.GC()
print("end", flush=True)
