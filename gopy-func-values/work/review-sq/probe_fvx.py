# Cross-package func types, other param kinds, multi-hop identity, map ctor vs pointer map
import os, gc, weakref
import fvx, sub, go
def tryit(name, fn, exp):
    try:
        got = fn()
    except Exception as e:
        got = "EXC %s: %s" % (type(e).__name__, e)
    print("%-4s %-45s got=%r exp=%r" % ("OK" if got == exp else "FAIL", name, got, exp), flush=True)
f = lambda x: x * 2
tryit("ext type: Go sub.Cb into fvx", lambda: fvx.UseCb(sub.Make(1), 1), 2)
tryit("ext type: py callable for sub.Cb in fvx", lambda: fvx.UseCb(f, 3), 6)
tryit("ext type: result sub.Cb from fvx call+method", lambda: (fvx.MakeCb(2)(1), fvx.MakeCb(2).Scale(3, 1)), (3, 9))
tryit("ext type: result class", lambda: type(fvx.MakeCb(2)).__name__, "Cb")
tryit("ext type: identity py", lambda: fvx.IdentCb(f) is f, True)
tryit("ext type: sub.Run py", lambda: sub.Run(f, 4), 8)
tryit("ext type: sub keep/get identity", lambda: (sub.KeepCb(f), sub.GetCb() is f)[1], True)
tryit("unnamed->sub.Cb via Go", lambda: fvx.ToSub(f) is f, True)
tryit("unnamed Go value -> sub.Cb param", lambda: fvx.UseCb(fvx.Hops(lambda x: x + 1), 1), 2)
tryit("multi-hop identity", lambda: fvx.Hops(f) is f, True)
tryit("Pred string->bool py", lambda: list(fvx.Filter(lambda s: s.startswith("a"), go.Slice_string(["ab", "b", "ac"]))), ["ab", "ac"])
tryit("FloatFn py", lambda: fvx.ApplyF(lambda a, b: a * b), 3.75)
tryit("UFn py", lambda: fvx.ApplyU(lambda a, b: a + b), 205)
def mapptr():
    it = fvx.Item(N=3)
    mp = fvx.Map_string_Ptr_fvx_Item({"a": it})
    return mp["a"].N
tryit("map ctor from dict, pointer values (baseline)", mapptr, 3)
def mapfn():
    mp = fvx.Map_string_Func_int__int_X({"a": f})
    return mp["a"] is f
names = [n for n in dir(fvx) if n.startswith("Map_string_Func")]
print("map func class:", names)
if names:
    cls = getattr(fvx, names[0])
    tryit("map ctor from dict, func values", lambda: cls({"a": f})["a"] is f, True)
