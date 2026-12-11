# Container constructors / struct kwargs with func values, compared with the same for *Holder (pointer handles)
import os
import fvprobe as m
import go
def tryit(name, fn):
    try:
        print("%-45s %r" % (name, fn()))
    except Exception as e:
        print("%-45s EXC %s: %s" % (name, type(e).__name__, e))
f = lambda x: x + 1
tryit("Slice ctor from list of py callables", lambda: m.SumSlice(m.Slice_fvprobe_IntFn([f, m.Adder(2)]), 0))
tryit("Map ctor from dict py callable", lambda: m.CallMapArg(m.Map_string_fvprobe_IntFn({"a": f}), "a", 1))
tryit("Map ctor from dict Go func", lambda: m.CallMapArg(m.Map_string_fvprobe_IntFn({"a": m.Adder(5)}), "a", 1))
tryit("Struct kwargs F=py callable", lambda: m.Holder(F=f).Call(1))
tryit("Struct kwargs F=Go func", lambda: m.Holder(F=m.Adder(9)).Call(1))
tryit("Struct kwargs G=Go closure", lambda: m.Holder(G=m.Counter()).CallG())
tryit("Struct positional (F, G, Name)", lambda: m.Holder(f, None, "n").Call(1))
tryit("python list for []IntFn param", lambda: m.SumSlice([f, f], 1))
tryit("python dict for map param", lambda: m.CallMapArg({"a": f}, "a", 1))
tryit("Set_Slice from python list", lambda: (m.Set_Slice(m.Slice_fvprobe_IntFn([f])), m.CallSlice(0, 1))[1])
tryit("slice iteration yields wrappers/callables", lambda: [g is f for g in m.Slice_fvprobe_IntFn([f])])
tryit("map keys/items", lambda: [(k, mp_v is f) for k, mp_v in m.Map_string_fvprobe_IntFn({}).items()])
tryit("repr Go func", lambda: repr(m.Adder(1)))
tryit("str slice of funcs", lambda: str(m.MakeSlice())[:80])
tryit("GoFunc equality same handle twice", lambda: m.Ident(m.Adder(1)) == m.Ident(m.Adder(1)))
tryit("IntFn(py callable)", lambda: m.IntFn(f))
