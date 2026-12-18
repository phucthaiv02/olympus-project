/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
public class P08Instanceof {
    static String f(Object object) {
        if (!(object instanceof String)) {
            return "no";
        }
        String string = (String)object;
        return string.trim();
    }

    static int g(Object object) {
        Object object2;
        if (object instanceof Integer && (Integer)(object2 = (Integer)object) > 3) {
            return (Integer)object2 * 2;
        }
        if (object instanceof CharSequence && (object2 = (CharSequence)object).length() > 2 || object == null) {
            return 1;
        }
        return 0;
    }

    static double area(Sh sh) {
        Sh sh2 = sh;
        Sh sh3 = sh2;
        int n = 0;
        return switch (sh) {
            default -> throw new MatchException(null, null);
            case Ci var3_3 -> Math.PI * var3_3.r() * var3_3.r();
            case Sq var4_4 -> var4_4.s() * var4_4.s();
        };
    }

    static String h(Object object) {
        while (true) {
            if (object instanceof String) break;
            object = String.valueOf(object);
        }
        String string = (String)object;
        return string + "!";
    }

    public static void main(String[] stringArray) {
        System.out.println(P08Instanceof.f(" x ") + P08Instanceof.f(3) + P08Instanceof.g(5) + P08Instanceof.g(1) + P08Instanceof.g("abc") + P08Instanceof.g(null) + " " + P08Instanceof.area(new Ci(1.0)) + " " + P08Instanceof.area(new Sq(2.0)) + P08Instanceof.h(5));
    }

    static sealed interface Sh
    permits Ci, Sq {
    }

    record Ci(double r) implements Sh
    {
    }

    record Sq(double s) implements Sh
    {
    }
}
