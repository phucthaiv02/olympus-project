# Contract-table probe: run with PYTHONPATH=<out dir>; prints one line per cell.
import gc, sys, threading, weakref, os
import fvprobe as m
import go

be = os.environ.get("BE", "?")
results = []
def check(name, fn, expected):
    try:
        got = fn()
    except Exception as e:
        got = "EXC %s: %s" % (type(e).__name__, e)
    ok = got == expected
    results.append((name, ok))
    print("%-4s %-40s got=%r exp=%r" % ("OK" if ok else "FAIL", name, got, expected), flush=True)

# --- Go func value -> Python
def t_counter():
    c = m.Counter(); c(); return c()
check("result:Counter", t_counter, 2)
check("result:(func,error) ok", lambda: m.CounterErr(False)(), 1)
check("result:(func,error) err", lambda: m.CounterErr(True), "EXC Exception: no counter")
check("result:nil unnamed", lambda: m.NilFn(), None)
check("result:nil named", lambda: m.NilNamed(), None)
check("result:named call", lambda: m.Adder(3)(4), 7)
check("result:named method", lambda: m.Adder(3).Twice(4), 10)
check("result:unnamed call", lambda: m.AdderU(5)(1), 6)
# method result
def t_meth():
    h = m.NewHolder("h"); h.F = m.Adder(2); return h.Get()(1)
check("method result", t_meth, 3)
# struct field get/set with Go func
def t_field():
    h = m.NewHolder("h"); h.F = m.Adder(7); return (h.F(1), h.Call(1), h.F.Twice(0))
check("field Go func", t_field, (8, 8, 14))
def t_field_g():
    h = m.NewHolder("h"); h.G = m.Counter(); h.CallG(); return h.G()
check("field unnamed Go func closure state", t_field_g, 2)
check("field nil", lambda: m.NewHolder("x").F, None)
# package var
def t_var():
    m.Set_V(m.Adder(1)); r = (m.V()(1), m.CallV(1)); m.Set_V(None); return r + (m.VIsNil(), m.V())
check("var Go func + None", t_var, (2, 2, True, None))
# slice / array / map elements
def t_slice():
    s = m.MakeSlice(); return (s[0](0), s[1](0), [f(0) for f in s], m.SumSlice(s, 0))
check("slice elems", t_slice, (1, 2, [1, 2], 3))
def t_map():
    mp = m.MakeMap(); return (mp["a"](1), m.CallMapArg(mp, "a", 1))
check("map value", t_map, (101, 101))
def t_arr():
    a = m.Arr(); return (a[0], a[1])
check("array elems nil", t_arr, (None, None))
# arg Go passes to python callback
check("callback arg func value", lambda: m.Visit(lambda f, x: f(x) + f.Twice(0)), 15 + 20)
# named<->unnamed assignment
check("named->unnamed arg", lambda: m.ApplyU(m.Adder(1), 1), 2)
check("unnamed->named arg", lambda: m.Apply(m.AdderU(1), 1), 2)
check("named->other named arg (Go rejects)", lambda: m.ApplyOther(m.Adder(1), 1),
      "EXC TypeError: cannot use Go func value of type fvprobe.IntFn as type fvprobe.OtherFn")
check("explicit conversion OtherFn(IntFn)", lambda: m.ApplyOther(m.OtherFn(m.Adder(1)), 1), 2)
check("unnamed Go func into unnamed var", lambda: (m.Set_VU(m.AdderU(4)), m.CallVU(1))[1], 5)
check("named Go func into unnamed var", lambda: (m.Set_VU(m.Adder(4)), m.CallVU(1))[1], 5)
check("wrong sig rejected", lambda: m.Apply(m.Counter(), 1), "EXC TypeError: cannot use Go func value of type func() int as type fvprobe.IntFn")
# identity of Go func value round trip: call state preserved
def t_ident_go():
    c = m.Counter(); h = m.NewHolder("x"); h.G = c; c(); h.G(); return (c(), h.CallG())
check("Go closure state via field", t_ident_go, (3, 4))
# str / variadic / hof / err / mk
check("StrFn Go value", lambda: m.MakeStr()("q", False, 0.5, 3), "q-no")
check("VarFn Go value", lambda: (m.MakeVar()(1, 2, 3), m.MakeVar()()), (6, 0))
check("Hof Go value with Go func arg", lambda: m.MakeHof()(m.Adder(1)), 4)
check("Hof Go value with py callable arg", lambda: m.MakeHof()(lambda x: x * 10), 30)
check("ErrFn ok", lambda: m.MakeErrFn()(2), 4)
check("ErrFn err", lambda: m.MakeErrFn()(-1), "EXC Exception: negative")
def t_mk():
    h = m.MakeMk()("zz"); return (type(h).__name__, h.Name)
check("MkFn returns struct wrapper", t_mk, ("Holder", "zz"))
check("reflect.MakeFunc Go value", lambda: m.MakeReflect(5)(1), 6)

# --- Python callable -> Go
check("py arg", lambda: m.Apply(lambda x: x * 3, 2), 6)
check("py arg unnamed", lambda: m.ApplyU(lambda x: x * 3, 2), 6)
def t_py_ident():
    f = lambda x: x
    return (m.Ident(f) is f, m.IdentU(f) is f, m.ToOther(f) is f)
check("py identity back", t_py_ident, (True, True, True))
check("py None arg", lambda: m.IsNil(None), True)
def t_py_field():
    h = m.NewHolder("x"); f = lambda x: x + 1; h.F = f; return (h.Call(1), h.F is f, h.Get() is f)
check("py field", t_py_field, (2, True, True))
def t_py_var():
    f = lambda x: x - 1; m.Set_V(f); r = (m.CallV(5), m.V() is f); m.Set_V(None); return r
check("py var", t_py_var, (4, True))
def t_py_slice():
    s = m.MakeSlice(); f = lambda x: 1000; s[0] = f; s.append(lambda x: 7)
    return (m.SumSlice(s, 0), s[0] is f, len(s))
check("py slice elem", t_py_slice, (1009, True, 3))
def t_py_map():
    mp = m.MakeMap(); f = lambda x: -x; mp["b"] = f; return (m.CallMapArg(mp, "b", 3), mp["b"] is f)
check("py map value", t_py_map, (-3, True))
def t_py_hof():
    # py callable passed into a Go func value's call
    return m.MakeHof()(lambda x: x + 100)
check("py callable into func value call", t_py_hof, 103)
def t_py_visitor_identity():
    seen = []
    def v(f, x):
        seen.append(f); return f(x)
    r = m.Visit(v)
    return (r, type(seen[0]).__name__)
check("visitor receives IntFn wrapper", t_py_visitor_identity, (15, "IntFn"))

# kept and called later, other goroutine
def t_keep_later():
    m.DropKept()
    def mk(k):
        return lambda x: x + k
    m.Keep(mk(5))
    gc.collect()
    return m.CallKeptLater(1)
check("py kept, called later from goroutine", t_keep_later, 6)
def t_keep_drop_py_refs():
    m.DropKept()
    class C:
        def __call__(self, x): return x * 2
    c = C(); w = weakref.ref(c); m.Keep(c); del c; gc.collect()
    return (w() is not None, m.CallKeptLater(4), m.KeptLast() is w())
check("py kept while python drops refs", t_keep_drop_py_refs, (True, 8, True))
def t_concurrent():
    m.DropKept()
    cnt = [0]; lock = threading.Lock()
    def f(x):
        with lock: cnt[0] += 1
        return x
    for _ in range(4): m.Keep(f)
    out = []
    def pyside():
        for i in range(200): out.append(m.Apply(lambda x: x, i))
    ts = [threading.Thread(target=pyside) for _ in range(4)]
    for t in ts: t.start()
    tot = m.CallKeptConcurrent(8, 50)
    for t in ts: t.join()
    return (tot, cnt[0], len(out))
if not os.environ.get("SKIP_CONC"): check("concurrent goroutines + py threads", t_concurrent, (1600, 1600, 800))

# release: after Go drops, python callable eventually released
def t_release():
    m.DropKept()
    class C:
        def __call__(self, x): return x
    c = C(); w = weakref.ref(c); m.Keep(c); del c
    m.DropKept()
    for i in range(20):
        m.GC(); gc.collect()
        m.Apply(lambda x: x, 1)  # registration drains released ids
        if w() is None:
            return True
    return False
check("py callable released after Go drops it", t_release, True)
def t_release_no_new_reg():
    m.DropKept()
    class C:
        def __call__(self, x): return x
    c = C(); w = weakref.ref(c); m.Keep(c); del c
    m.DropKept()
    for i in range(20):
        m.GC(); gc.collect()
        if w() is None:
            return True
    return False
check("py callable released w/o further registration", t_release_no_new_reg, True)
# Go closure kept alive while python holds ref, released after
def t_go_alive():
    c = m.Counter(); m.GC(); gc.collect(); c(); m.GC(); return c()
check("Go closure alive while python holds", t_go_alive, 2)

print("SUMMARY %s: %d/%d ok" % (be, sum(1 for _, ok in results if ok), len(results)), flush=True)
