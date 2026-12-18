import java.util.*;
public class Probe {
    public static String kind(Object o) { return o == null ? "null" : o.getClass().getName() + ":" + o; }
    public static String takeLong(Long v) { return kind(v); }
    public static String takeShort(Short v) { return kind(v); }
    public static String takeByte(Byte v) { return kind(v); }
    public static String takeDouble(Double v) { return kind(v); }
    public static String takeFloat(Float v) { return kind(v); }
    public static String takeBoolean(Boolean v) { return kind(v); }
    public static String takeCharacter(Character v) { return kind(v); }
    public static String takeInteger(Integer v) { return kind(v); }
    public static String takeNumber(Number v) { return kind(v); }
    public static String takeObject(Object v) { return kind(v); }
    public static String over(Long v) { return "Long:" + v; }
    public static String over(String v) { return "String:" + v; }
    public static String longs(Long... v) { return Arrays.toString(v) + v.getClass().getComponentType().getName(); }
    public static String objs(Object... v) { StringBuilder b = new StringBuilder(); for (Object o : v) b.append(kind(o)).append(","); return b.toString(); }
    public static Long[] longArr;
    public static Object[] objArr;
    public static Long longField;
    public Double dField;
    public static char retChar() { return 'x'; }
    public static Character retCharacter() { return 'y'; }
    public static Object retObjCharacter() { return 'z'; }
    public static Character[] retCharacters() { return new Character[]{'a', null}; }
    public interface LongSupplier2 { Long get(); }
    public interface ObjSupplier { Object get(); }
    public interface CharFn { char apply(char c); }
    public interface DoubleFn { Double apply(Double d); }
    public static String callLong(LongSupplier2 s) { return kind(s.get()); }
    public static String callObj(ObjSupplier s) { return kind(s.get()); }
    public static String callChar(CharFn f) { return "" + f.apply('q'); }
    public static String callDouble(DoubleFn f) { return kind(f.apply(1.5)); }
}
