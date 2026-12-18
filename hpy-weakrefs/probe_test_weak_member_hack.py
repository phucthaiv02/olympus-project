import gc, weakref, pytest, sys
from .support import HPyTest

SRC = """
    typedef struct { long x; void *wl; } WObject;
    HPyType_HELPERS(WObject)
    HPyDef_MEMBER(W_wl, "__weaklistoffset__", HPyMember_HPYSSIZET, offsetof(WObject, wl), .readonly=1)
    HPyDef_MEMBER(W_x, "x", HPyMember_LONG, offsetof(WObject, x))
    %(extra)s
    static HPyDef *W_defines[] = { &W_wl, &W_x, %(defs)s NULL };
    static HPyType_Spec W_spec = {
        .name = "mytest.W", .basicsize = sizeof(WObject),
        .flags = HPy_TPFLAGS_DEFAULT | HPy_TPFLAGS_BASETYPE,
        .defines = W_defines,
    };
    typedef struct { long a; } PObject;
    static HPyType_Spec P_spec = { .name = "mytest.P", .basicsize = sizeof(PObject),
        .flags = HPy_TPFLAGS_DEFAULT };
    @EXPORT_TYPE("W", W_spec)
    @EXPORT_TYPE("P", P_spec)
    @INIT
"""
DESTROY = """
    HPyDef_SLOT(W_destroy, HPy_tp_destroy)
    static void W_destroy_impl(void *obj) { }
"""

class TestProbe(HPyTest):
    def test_plain_no_flag(self):
        mod = self.make_module(SRC % dict(extra="", defs=""))
        with pytest.raises(TypeError):
            weakref.ref(mod.P())

    def test_member_hack(self):
        mod = self.make_module(SRC % dict(extra="", defs=""))
        calls = []
        o = mod.W(); o.x = 7
        r = weakref.ref(o, lambda r: calls.append(1))
        assert r() is o
        del o; gc.collect()
        assert r() is None and calls == [1]

    def test_member_hack_destroy(self):
        mod = self.make_module(SRC % dict(extra=DESTROY, defs="&W_destroy,"))
        calls = []
        o = mod.W(); o.x = 7
        r = weakref.ref(o, lambda r: calls.append(1))
        del o; gc.collect()
        assert calls == [1]
        assert r() is None

    def test_step1_create(self):
        mod = self.make_module(SRC % dict(extra="", defs=""))
        o = mod.W(); o.x = 7
        assert o.x == 7
        print("offset", mod.W.__weakrefoffset__, mod.W.__basicsize__, mod.W.__flags__ & 8)

    def test_step2_ref(self):
        mod = self.make_module(SRC % dict(extra="", defs=""))
        o = mod.W()
        print("offset", mod.W.__weakrefoffset__, mod.W.__basicsize__, mod.W.__flags__ & 8, flush=True)
        r = weakref.ref(o)
        print("made ref", flush=True)
        assert r() is o
        print("ok deref", flush=True)

    def test_step3_del(self):
        mod = self.make_module(SRC % dict(extra="", defs=""))
        o = mod.W()
        r = weakref.ref(o)
        print("before del", sys.getrefcount(o), flush=True)
        del o
        print("after del", r, flush=True)
        gc.collect()
        print("after gc", r(), flush=True)
