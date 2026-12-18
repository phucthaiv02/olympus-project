/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.Objects;

public class P04Switch {
    static String s1(String string) {
        switch (string) {
            case "Aa": {
                return "1";
            }
            case "BB": {
                return "2";
            }
            case "": {
                return "empty";
            }
        }
        return "d";
    }

    static int s2(Color color) {
        return switch (color) {
            default -> throw new MatchException(null, null);
            case RED -> 1;
            case GREEN -> {
                int var1_1 = 5;
                yield var1_1 * 2;
            }
            case BLUE -> 3;
        };
    }

    static int s3(int n) {
        int n2 = 0;
        switch (n) {
            case 1: {
                ++n2;
            }
            case 2: {
                n2 += 2;
                break;
            }
            case 10: 
            case 11: {
                n2 = 11;
                break;
            }
            default: {
                n2 = -1;
            }
        }
        return n2;
    }

    static String s4(Object object) {
        Object object2 = object;
        Objects.requireNonNull(object2);
        Object object3 = object2;
        int n = 0;
        return switch (object3) {
            case Integer var3_3 when var3_3 > 10 -> "big" + var3_3;
            case Integer var4_4 -> "int" + var4_4;
            case String var5_5 -> "str" + var5_5.length();
            case null, default -> "other";
        };
    }

    static int s5(char c) {
        switch (c) {
            case 'a': 
            case 'e': {
                return 1;
            }
            case '\n': {
                return 2;
            }
        }
        return c;
    }

    static String s6(String string) {
        return switch (string) {
            case "x", "y" -> "xy";
            case "Aa", "BB" -> "coll";
            default -> string.isEmpty() ? "E" : string.toUpperCase();
        };
    }

    static int s7(long l) {
        int n = 0;
        block4: for (int i = 0; i < 10; ++i) {
            switch ((int)l + i) {
                case 3: {
                    continue block4;
                }
                case 7: {
                    break block4;
                }
                default: {
                    n += i;
                }
            }
        }
        return n;
    }

    /*
     * WARNING - void declaration
     */
    public static void main(String[] stringArray) {
        void var1_4;
        for (String string : new String[]{"Aa", "BB", "", "zz"}) {
            System.out.print(P04Switch.s1(string) + P04Switch.s6(string) + " ");
        }
        for (Color color : Color.values()) {
            System.out.print(P04Switch.s2(color));
        }
        boolean bl = false;
        while (var1_4 < 12) {
            System.out.print(P04Switch.s3((int)var1_4) + ",");
            ++var1_4;
        }
        System.out.println();
        for (Object object : new Object[]{5, 50, "abc", 1.0}) {
            System.out.print(P04Switch.s4(object) + " ");
        }
        System.out.println(P04Switch.s5('a') + " " + P04Switch.s5('\n') + " " + P04Switch.s5('z') + " " + P04Switch.s7(1L) + P04Switch.s7(0L));
    }

    static enum Color {
        RED,
        GREEN,
        BLUE;

    }
}
