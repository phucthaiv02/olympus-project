import os, fvbase as m
BE = os.environ.get("BE")
def t(name, fn):
    try: r = fn()
    except BaseException as e: r = "EXC %s: %s" % (type(e).__name__, e)
    print("%-30s %r" % (name, r))
t("Sum", lambda: m.Sum(lambda i: i * 2, 4))
t("ApplyPt arg type", lambda: m.ApplyPt(lambda p: 1 if isinstance(p, int) else 2) if hasattr(m, "ApplyPt") else "no ApplyPt")
t("ApplyPt", lambda: m.ApplyPt(lambda p: p.X + 1) if hasattr(m, "ApplyPt") else "no ApplyPt")
t("ApplyStr", lambda: m.ApplyStr(lambda s, b, f, u: "%s%s%s%s" % (s, b, f, u)) if hasattr(m, "ApplyStr") else "no ApplyStr")
