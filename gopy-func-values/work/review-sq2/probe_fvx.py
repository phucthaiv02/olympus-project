import os
import fvx as m
BE = os.environ.get("BE")
def t(name, fn):
    try: r = fn()
    except BaseException as e: r = "EXC %s: %s" % (type(e).__name__, e)
    print("%-28s %r" % (name, r))
t("GetErr()(3)", lambda: m.GetErr()(3))
t("ApplyErr(GetErr(), 3)", lambda: m.ApplyErr(m.GetErr(), 3))
t("ApplyStr(GetStr())", lambda: m.ApplyStr(m.GetStr()))
t("ApplyVar(GetVar())", lambda: m.ApplyVar(m.GetVar()))
t("ApplyPtRet(GetPtRet())", lambda: m.ApplyPtRet(m.GetPtRet()))
t("GetMeta()(GetStr())", lambda: m.GetMeta()(m.GetStr()))
t("GetStr().Shout('x')", lambda: m.GetStr().Shout("x"))
t("Holder.Set(GetStr())", lambda: (lambda h: (h.Set(m.GetStr()), h.Call())[1])(m.NewHolder()))
t("Holder.S = GetStr()", lambda: (lambda h: (setattr(h, "S", m.GetStr()), h.Call())[1])(m.NewHolder()))
t("Set_VS(GetStr())", lambda: (m.Set_VS(m.GetStr()), m.CallVS())[1])
t("ApplyStr(py callable)", lambda: m.ApplyStr(lambda s: s + "?"))
