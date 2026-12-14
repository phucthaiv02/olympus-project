import os, gc, weakref
import fvr2 as m, go, _fvr2
BE = os.environ.get("BE")
def settle():
    for _ in range(3):
        m.GC(); gc.collect()
    go._func_take_released()
def state(tag):
    settle()
    print("%-40s py_funcs=%d handles=%d" % (tag, len(go._py_funcs), _fvr2.NumHandles()), flush=True)
state("start")
# 1. many callables passed and dropped by Go
for i in range(5000):
    m.Apply(lambda x: x, i)
state("after 5000 Apply(lambda)")
# 2. kept then cleared
for i in range(5000):
    m.KeepAppend(lambda x: x)
state("5000 kept")
m.ClearMany()
state("kept cleared")
# 3. GoFunc wrappers
for i in range(5000):
    m.Mk(i)(1)
state("5000 GoFunc made+dropped")
# 4. call fails before Go: bad non-func arg (inside try)
for i in range(1000):
    try: m.Apply(lambda x: x, "notint")
    except TypeError: pass
state("1000 Apply(lambda, 'notint')")
# 5. second func arg not callable (first already registered, outside try)
class C: 
    def __call__(self, x): return x
c = C(); wr = weakref.ref(c)
for i in range(1000):
    try: m.Two(c if i == 0 else (lambda x: x), 5, 1)
    except TypeError: pass
del c
state("1000 Two(lambda, 5)")
print("  first callable of Two still alive:", wr() is not None)
# 6. map set with wrong key type
mp = m.Map_string_fvr2_IntFn()
for i in range(1000):
    try: mp[i] = (lambda x: x)
    except TypeError: pass
state("1000 map[int] = lambda (TypeError)")
# 7. struct ctor with bad other kwarg
for i in range(1000):
    try: m.S(F=(lambda x: x), N="bad")
    except Exception: pass
state("1000 S(F=lambda, N='bad')")
