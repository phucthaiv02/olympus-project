/*
 * Decompiled with CFR 0.153-SNAPSHOT (c414525).
 */
import java.util.ArrayList;
import java.util.List;

public class P01Finally {
    static List<String> log = new ArrayList<String>();

    static int f1(int n) {
        try {
            if (n > 2) {
                int n2 = n * 2;
                return n2;
            }
            log.add("t" + n);
        } finally {
            log.add("f" + n);
        }
        return -1;
    }

    static int f2(int n) {
        int n2 = 0;
        for (int i = 0; i < n; ++i) {
            try {
                if (i == 1) continue;
                if (i == 3) break;
                n2 += i;
                continue;
            } finally {
                n2 += 100;
            }
        }
        return n2;
    }

    static int f3(int n) {
        try {
            int n2;
            try {
                if (n == 0) {
                    throw new IllegalStateException("a");
                }
                n2 = 1;
                log.add("in" + n);
            } catch (Throwable throwable) {
                try {
                    log.add("in" + n);
                    if (n == 1) {
                        throw new RuntimeException("b");
                    }
                    throw throwable;
                } catch (RuntimeException runtimeException) {
                    log.add(runtimeException.getMessage());
                    int n3 = 2;
                    return n3;
                }
            }
            if (n == 1) {
                throw new RuntimeException("b");
            }
            return n2;
        } finally {
            log.add("out" + n);
        }
    }

    static int f4(int n) {
        try {
            int n2 = n;
            return n2;
        } finally {
            if (n > 5) {
                return 99;
            }
        }
    }

    static int f5(int n) {
        int n2 = n;
        try {
            int n3 = ++n2;
            return n3;
        } finally {
            log.add("y" + (n2 += 10));
        }
    }

    /*
     * WARNING - Removed try catching itself - possible behaviour change.
     */
    static String f6(Object object, int n) {
        StringBuilder stringBuilder = new StringBuilder();
        Object object2 = object;
        synchronized (object2) {
            for (int i = 0; i < n; ++i) {
                if (i == 2) continue;
                stringBuilder.append(i);
                if (i != 4) continue;
                return stringBuilder.toString();
            }
        }
        return stringBuilder.append("!").toString();
    }

    public static void main(String[] stringArray) {
        for (int i = 0; i < 5; ++i) {
            System.out.println(P01Finally.f1(i) + " " + P01Finally.f2(i) + " " + P01Finally.f3(i) + " " + P01Finally.f4(i * 3) + " " + P01Finally.f5(i) + " " + P01Finally.f6(log, i * 2));
        }
        System.out.println(log);
    }
}
