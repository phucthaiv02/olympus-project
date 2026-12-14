import os, sys, gc, weakref, threading, time, traceback
import fvr2 as m, go, sub
BE = os.environ.get("BE", "?")
res = []
def check(name, fn, expected):
    try:
        got = fn()
    except BaseException as e:
        got = "EXC %s: %s" % (type(e).__name__, e)
    ok = got == expected if not callable(expected) else expected(got)
    res.append(ok)
    print("%-4s %-45s got=%r%s" % ("OK" if ok else "FAIL", name, got, "" if ok else "  expected=%r" % (expected,)))

# --- Go func values into Python
c = m.Counter()
check("Counter closure state", lambda: (c(), c(), c()), (1, 2, 3))
check("Counter repr callable", lambda: callable(c), True)
check("(func,error) ok", lambda: m.CounterErr(False)(), 1)
check("(func,error) err", lambda: m.CounterErr(True), lambda g: isinstance(g, str) and "boom" in g)
s = m.NewS()
check("method result", lambda: s.Get()(1), 101)
check("struct field get", lambda: s.F(2), 102)
check("struct field G nil", lambda: s.G, None)
check("package var get", lambda: m.V()(4) if callable(m.V()) else m.V(4), 12)
check("package var U nil", lambda: m.U(), None)
sl = m.Slice()
check("slice elems", lambda: (len(sl), sl[0](0), sl[1], sl[2](0)), (3, 1, None, 3))
check("slice iter", lambda: [f(0) if f is not None else None for f in sl], [1, None, 3])
ar = m.Arr()
check("array elems", lambda: (ar[0](0), ar[1](0)), (10, 20))
mp = m.Map()
check("map value", lambda: (mp["a"](0), mp["b"](0)), (1, 2))
check("Go passes func to Py callback", lambda: m.GiveFunc(lambda f, x: f(x) + 1, 3), 31)
check("GiveFunc arg type", lambda: m.GiveFunc(lambda f, x: int(isinstance(f, m.IntFn)), 3), 1)
check("named method Twice", lambda: m.Mk(5).Twice(1), 11)
check("nil -> None", lambda: m.NilFn(), None)
check("None -> nil", lambda: m.IsNil(None), True)
check("non-nil not nil", lambda: m.IsNil(m.Mk(1)), False)
check("str/bool/float/uint params", lambda: m.GetStr()("a", True, 1.5, 7), "a!1.5s7")
check("variadic call", lambda: m.GetVar()(1, 2, 3), 6)
check("variadic call 0", lambda: m.GetVar()(), 0)
check("(int,error) call ok", lambda: m.GetErr()(3), 6)
check("(int,error) call err", lambda: m.GetErr()(-1), lambda g: "neg" in str(g))
check("PtFn call w/ struct ptr", lambda: m.GetPt()(m.NewPt(7)), 7)
check("func returning func", lambda: m.GetMk()(3)(1), 4)
check("func returning func type", lambda: type(m.GetMk()(3)).__name__, "IntFn")
check("other pkg type call", lambda: m.GetOp()(2, 5), 7)
check("other pkg method", lambda: m.GetOp().Name(), "op")
check("other pkg as arg (Go value)", lambda: m.ApplyOp(m.GetOp()), 7)
check("other pkg as arg (callable)", lambda: m.ApplyOp(lambda a, b: a * b), 12)

# --- Go func value back to Go
f = m.Mk(7)
check("GoFunc back as arg", lambda: m.Apply(f, 1), 8)
check("GoFunc identity (Go returns orig closure)", lambda: m.Identity(f)(1), 8)
def counter_through_go():
    cc = m.Counter()
    cc()
    # Go keeps it and calls it
    return None
check("named->unnamed arg", lambda: m.ApplyU(f, 1), 8)
check("unnamed->named arg", lambda: m.ToNamed(m.IdentityU(lambda x: x))(5), 5)
check("unnamed Go value->named arg", lambda: m.Apply(m.ToUnnamed(f), 2), 9)
def other_named():
    try:
        m.Apply(m.OtherFn(f), 0); return "noexc"
    except TypeError as e:
        return "TypeError"
check("OtherFn value as IntFn refused (Go: not assignable)", other_named, "TypeError")
def wrong_sig():
    try:
        m.ApplyOp(f); return "noexc"
    except TypeError as e:
        return "TypeError"
check("IntFn as sub.Op refused", wrong_sig, "TypeError")
def named_to_named():
    try:
        m.Keep(type("X", (), {})()); return "noexc"
    except TypeError as e:
        return "TypeError"
check("non-callable refused", named_to_named, "TypeError")
check("explicit conversion OtherFn(f)", lambda: m.OtherFn(f)(1), 8)
check("struct field set GoFunc", lambda: (setattr(s, "F", m.Mk(1)), s.CallF(1))[1], 2)
check("struct field set None", lambda: (setattr(s, "F", None), s.CallF(1), s.F)[1:], (-1, None))
check("struct field set unnamed<-named", lambda: (setattr(s, "G", m.Mk(2)), s.CallG(1))[1], 3)
check("var set GoFunc", lambda: (m.Set_V(m.Mk(1)), m.CallV(1))[1], 2)
check("var set None", lambda: (m.Set_V(None), m.CallV(1))[1], -1)
check("var set unnamed", lambda: (m.Set_U(m.Mk(3)), m.CallU(1))[1], 4)

# --- Python callables where Go needs a func
check("callable arg", lambda: m.Apply(lambda x: x * 2, 4), 8)
check("callable arg unnamed", lambda: m.ApplyU(lambda x: x * 3, 4), 12)
check("callable str/bool/float/uint -> str", lambda: m.ApplyStr(lambda s, b, f, u: "%s%s%s%s" % (s, b, f, u)), "aTrue1.57")
check("callable str/bool/float/uint -> float", lambda: m.ApplyFloat(lambda s, b, f, u: len(s) + f + u + b), 12.5)
check("callable gets struct ptr", lambda: m.ApplyPt(lambda p: p.X + 1), 43)
check("callable for HigherFn gets IntFn", lambda: m.ApplyHigher(lambda g, x: g(x) * 2, 5), 12)
check("GoFunc call with callable arg", lambda: m.GetHigher()(lambda x: x * 2, 3), 7)
check("two func args", lambda: m.Two(lambda x: x, lambda x: x * 10, 2), 22)
check("two func args mixed", lambda: m.Two(m.Mk(1), lambda x: x * 10, 2), 23)
check("three-arg mixed", lambda: m.Three(lambda x: x + 1, 2, lambda x: x * 2), 12)
pf = lambda x: x + 1000
check("callable identity Identity", lambda: m.Identity(pf) is pf, True)
check("callable identity IdentityU", lambda: m.IdentityU(pf) is pf, True)
check("callable identity named->unnamed", lambda: m.ToUnnamed(pf) is pf, True)
check("callable identity unnamed->named", lambda: m.ToNamed(pf) is pf, True)
check("callable identity several hops", lambda: m.Identity(m.ToNamed(m.ToUnnamed(m.Identity(pf)))) is pf, True)
check("Wrap(callable) is GoFunc", lambda: (lambda w: (isinstance(w, m.IntFn), w(1)))(m.Wrap(pf)), (True, 1001))
check("struct field set callable", lambda: (setattr(s, "F", pf), s.CallF(1), s.F is pf)[1:], (1001, True))
check("struct field G set callable", lambda: (setattr(s, "G", pf), s.CallG(1), s.G is pf)[1:], (1001, True))
check("struct ctor kw callable", lambda: (lambda ss: (ss.CallF(1), ss.F is pf))(m.S(F=pf)), (1001, True))
check("var set callable", lambda: (m.Set_V(pf), m.CallV(1), m.V() is pf)[1:], (1001, True))
check("var U set callable", lambda: (m.Set_U(pf), m.CallU(1), m.U() is pf)[1:], (1001, True))
def slice_cb():
    x = m.Slice_fvr2_IntFn()
    x.append(pf); x.append(m.Mk(1)); x.append(None)
    r = (m.CallAll(x, 1), x[0] is pf)
    x[1] = lambda y: y * 100
    return r + (m.CallAll(x, 1),)
check("slice append/set callable", slice_cb, (1001 + 2, True, 1001 + 100))
check("slice from list", lambda: m.CallAll(m.Slice_fvr2_IntFn([pf, m.Mk(1)]), 1), 1003)
def map_cb():
    x = m.Map_string_fvr2_IntFn()
    x["p"] = pf; x["g"] = m.Mk(1)
    return (m.CallMap(x, "p", 1), m.CallMap(x, "g", 1), x["p"] is pf)
check("map set callable", map_cb, (1001, 2, True))
check("map from dict", lambda: (lambda x: (m.CallMap(x, "p", 1), x["p"] is pf))(m.Map_string_fvr2_IntFn({"p": pf, "g": m.Mk(1)})), (1001, True))
check("callable for sub.Op", lambda: m.ApplyOp(lambda a, b: a - b), -1)

# keep and call later, other goroutine
m.Keep(lambda x: x * 7)
check("kept call later", lambda: m.CallKept(2), 14)
check("kept call goroutine", lambda: m.CallKeptGoroutine(3), 21)
check("kept many goroutines", lambda: m.CallKeptMany(8, 100), 7 * 800)
m.Keep(pf)
check("Kept() is same callable", lambda: m.Kept() is pf, True)
gofn = m.Mk(9)
m.Keep(gofn)
check("Kept GoFunc call goroutine", lambda: m.CallKeptGoroutine(1), 10)
del gofn; gc.collect()
check("Kept GoFunc after py drop", lambda: m.CallKeptMany(4, 10), 40 * 10)

# closures alive as long as Python holds them
cc = m.Counter(); cc(); cc()
gc.collect(); m.GC()
check("closure alive after Go GC", lambda: cc(), 3)

# python callables released once Go drops them
class Tgt:
    def __call__(self, x): return x
t = Tgt(); wr = weakref.ref(t)
m.Keep(t); del t
m.DropKept(); 
released = False
for i in range(50):
    m.GC(); gc.collect()
    if wr() is None: released = True; break
check("py callable released w/o further registration", lambda: released, True)
for i in range(50):
    m.Apply(lambda x: x, 1)
    m.GC(); gc.collect()
    if wr() is None: released = True; break
check("py callable released after next registration", lambda: released, True)

print("SUMMARY %s %d/%d" % (BE, sum(res), len(res)))
