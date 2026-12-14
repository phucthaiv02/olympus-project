import fvid
o = fvid.MakeOp()
print("Go func back to Go is original (same type):", fvid.SameOp(o))
print("Go func back to Go is original (named->unnamed):", fvid.SameAsU(o))
print("Go func back to Go is original (unnamed->named):", fvid.SameU(fvid.MakeU()))
print("state shared:", o(0), fvid.MakeOp and o(0))
print("rename-case method:", [n for n in dir(o) if "ouble" in n])
