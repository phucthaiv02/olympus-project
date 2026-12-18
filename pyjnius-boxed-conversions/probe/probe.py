import time, traceback
t0 = time.time()
from jnius import autoclass, PythonJavaClass, java_method
P = autoclass('Probe')
def t(label, f):
    try:
        print(label, '=>', repr(f()))
    except BaseException as e:
        print(label, '=> EXC', type(e).__name__, str(e).splitlines()[0][:150])
t('Long(5)', lambda: P.takeLong(5))
t('Short(5)', lambda: P.takeShort(5))
t('Byte(5)', lambda: P.takeByte(5))
t('Double(1.5)', lambda: P.takeDouble(1.5))
t('Float(1.5)', lambda: P.takeFloat(1.5))
t('Boolean(True)', lambda: P.takeBoolean(True))
t('Character(a)', lambda: P.takeCharacter('a'))
t('Integer(5)', lambda: P.takeInteger(5))
t('Number(5)', lambda: P.takeNumber(5))
t('Object(True)', lambda: P.takeObject(True))
t('Object(1.5)', lambda: P.takeObject(1.5))
t('Object(2**40)', lambda: P.takeObject(2**40))
t('over(5)', lambda: P.over(5))
t('longs(1,2)', lambda: P.longs(1, 2))
t('objs(1,True,1.5)', lambda: P.objs(1, True, 1.5))
def setf(): P.longField = 7; return P.longField
t('static Long field', setf)
def seta(): P.longArr = [1, 2]; return P.longArr
t('static Long[] field', seta)
def seto(): P.objArr = [1, True, 1.5]; return P.objs(*[]) if False else P.objArr
t('static Object[] field', seto)
def inst(): p = P(); p.dField = 2.5; return p.dField
t('instance Double field', inst)
t('retChar', lambda: P.retChar())
t('retCharacter', lambda: P.retCharacter())
t('retObjCharacter', lambda: P.retObjCharacter())
t('retCharacters', lambda: P.retCharacters())
class LS(PythonJavaClass):
    __javainterfaces__ = ['Probe$LongSupplier2']
    @java_method('()Ljava/lang/Long;')
    def get(self): return 5
class OS(PythonJavaClass):
    __javainterfaces__ = ['Probe$ObjSupplier']
    @java_method('()Ljava/lang/Object;')
    def get(self): return 5
class CF(PythonJavaClass):
    __javainterfaces__ = ['Probe$CharFn']
    @java_method('(C)C')
    def apply(self, c): return c.upper()
t('proxy Long return', lambda: P.callLong(LS()))
t('proxy Object return', lambda: P.callObj(OS()))
t('proxy char param/return', lambda: P.callChar(CF()))
t('lambda Double', lambda: P.callDouble(lambda d: d * 2))
AL = autoclass('java.util.ArrayList')
def al():
    a = AL(); a.add(True); a.add(1.5); a.add(5); return [P.kind(a.get(i)) for i in range(3)] if False else P.kind(a)
t('ArrayList add', al)
HM = autoclass('java.util.HashMap')
def hm():
    m = HM(); m['k'] = True; return P.kind(m)
t('HashMap put bool', hm)
print('elapsed', round(time.time() - t0, 2))
