import fvid
o = fvid.make_op()
print("rename: same:", fvid.same_op(o), "call:", o(0), "method:", [n for n in dir(o) if "ouble" in n], o.double_it(0) if hasattr(o, "double_it") else None)
f = lambda x: x
print("rename: py identity:", fvid.same_op(f))
